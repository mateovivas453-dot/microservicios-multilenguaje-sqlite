import hashlib
import os
import sqlite3
from contextlib import asynccontextmanager
from datetime import datetime, timezone
from typing import Optional

from fastapi import FastAPI, HTTPException, status
from pydantic import BaseModel, EmailStr, Field

DB_PATH = os.getenv("DB_PATH", "/data/users.db")


def get_connection() -> sqlite3.Connection:
    db_dir = os.path.dirname(DB_PATH)
    if db_dir:
        os.makedirs(db_dir, exist_ok=True)
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    return conn


def hash_password(raw_password: str) -> str:
    return hashlib.sha256(raw_password.encode("utf-8")).hexdigest()


def init_db() -> None:
    conn = get_connection()
    try:
        conn.execute(
            """
            CREATE TABLE IF NOT EXISTS users (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                name TEXT NOT NULL,
                email TEXT NOT NULL UNIQUE,
                password TEXT NOT NULL,
                created_at TEXT NOT NULL
            )
            """
        )
        conn.commit()
    finally:
        conn.close()


@asynccontextmanager
async def lifespan(_: FastAPI):
    init_db()
    yield


app = FastAPI(
    title="Users API",
    description="Microservicio de gestión de usuarios con Python, FastAPI y SQLite",
    version="1.0.0",
    lifespan=lifespan,
)


class UserCreate(BaseModel):
    name: str = Field(..., min_length=2, max_length=100, examples=["Mateo Vivas"])
    email: EmailStr = Field(..., examples=["mateo@ejemplo.com"])
    password: str = Field(..., min_length=4, max_length=128, examples=["secreto123"])


class UserUpdate(BaseModel):
    name: Optional[str] = Field(None, min_length=2, max_length=100, examples=["Mateo Vivas Actualizado"])
    email: Optional[EmailStr] = Field(None, examples=["mateo.nuevo@ejemplo.com"])
    password: Optional[str] = Field(None, min_length=4, max_length=128, examples=["nuevaClave123"])


def row_to_dict(row: sqlite3.Row) -> dict:
    return {
        "id": row["id"],
        "name": row["name"],
        "email": row["email"],
        "password_hash": row["password"],
        "created_at": row["created_at"],
    }


@app.get("/")
def root():
    return {
        "service": "Users API",
        "language": "Python",
        "port": 8000,
        "database": DB_PATH,
        "status": "running",
    }


@app.get("/health")
def health():
    conn = get_connection()
    try:
        count = conn.execute("SELECT COUNT(*) AS total FROM users").fetchone()["total"]
    finally:
        conn.close()
    return {
        "status": "ok",
        "service": "Users API",
        "database": DB_PATH,
        "users_count": count,
    }


@app.post("/users", status_code=status.HTTP_201_CREATED)
def create_user(payload: UserCreate):
    conn = get_connection()
    now = datetime.now(timezone.utc).isoformat()
    try:
        cursor = conn.execute(
            "INSERT INTO users (name, email, password, created_at) VALUES (?, ?, ?, ?)",
            (payload.name.strip(), payload.email.lower(), hash_password(payload.password), now),
        )
        conn.commit()
        user_id = cursor.lastrowid
        row = conn.execute("SELECT * FROM users WHERE id = ?", (user_id,)).fetchone()
        return {
            "message": "Usuario registrado exitosamente",
            "user": row_to_dict(row),
        }
    except sqlite3.IntegrityError:
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail="Ya existe un usuario registrado con ese correo electrónico",
        )
    finally:
        conn.close()


@app.get("/users")
def list_users():
    conn = get_connection()
    try:
        rows = conn.execute("SELECT * FROM users ORDER BY id ASC").fetchall()
        users = [row_to_dict(r) for r in rows]
        return {
            "count": len(users),
            "users": users,
        }
    finally:
        conn.close()


@app.get("/users/{user_id}")
def get_user(user_id: int):
    conn = get_connection()
    try:
        row = conn.execute("SELECT * FROM users WHERE id = ?", (user_id,)).fetchone()
        if not row:
            raise HTTPException(
                status_code=status.HTTP_404_NOT_FOUND,
                detail=f"Usuario con ID {user_id} no encontrado",
            )
        return {"user": row_to_dict(row)}
    finally:
        conn.close()


@app.put("/users/{user_id}")
def update_user(user_id: int, payload: UserUpdate):
    conn = get_connection()
    try:
        existing = conn.execute("SELECT * FROM users WHERE id = ?", (user_id,)).fetchone()
        if not existing:
            raise HTTPException(
                status_code=status.HTTP_404_NOT_FOUND,
                detail=f"Usuario con ID {user_id} no encontrado",
            )

        new_name = payload.name.strip() if payload.name is not None else existing["name"]
        new_email = payload.email.lower() if payload.email is not None else existing["email"]
        new_password = (
            hash_password(payload.password) if payload.password is not None else existing["password"]
        )

        try:
            conn.execute(
                "UPDATE users SET name = ?, email = ?, password = ? WHERE id = ?",
                (new_name, new_email, new_password, user_id),
            )
            conn.commit()
        except sqlite3.IntegrityError:
            raise HTTPException(
                status_code=status.HTTP_409_CONFLICT,
                detail="El correo electrónico ya está en uso por otro usuario",
            )

        updated = conn.execute("SELECT * FROM users WHERE id = ?", (user_id,)).fetchone()
        return {
            "message": "Usuario actualizado exitosamente",
            "user": row_to_dict(updated),
        }
    finally:
        conn.close()


@app.delete("/users/{user_id}")
def delete_user(user_id: int):
    conn = get_connection()
    try:
        existing = conn.execute("SELECT * FROM users WHERE id = ?", (user_id,)).fetchone()
        if not existing:
            raise HTTPException(
                status_code=status.HTTP_404_NOT_FOUND,
                detail=f"Usuario con ID {user_id} no encontrado",
            )
        conn.execute("DELETE FROM users WHERE id = ?", (user_id,))
        conn.commit()
        return {
            "message": f"Usuario con ID {user_id} eliminado exitosamente",
            "deleted_id": user_id,
        }
    finally:
        conn.close()
