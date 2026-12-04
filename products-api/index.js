const fs = require("fs");
const path = require("path");
const express = require("express");
const sqlite3 = require("sqlite3").verbose();

const PORT = Number(process.env.PORT || 8003);
const DB_PATH = process.env.DB_PATH || "/data/products.db";

const dbDir = path.dirname(DB_PATH);
if (dbDir && !fs.existsSync(dbDir)) {
  fs.mkdirSync(dbDir, { recursive: true });
}

const db = new sqlite3.Database(DB_PATH, (err) => {
  if (err) {
    console.error("Error conectando a SQLite:", err.message);
    process.exit(1);
  }
});

function runQuery(sql, params = []) {
  return new Promise((resolve, reject) => {
    db.run(sql, params, function onResult(err) {
      if (err) return reject(err);
      resolve({ lastID: this.lastID, changes: this.changes });
    });
  });
}

function getQuery(sql, params = []) {
  return new Promise((resolve, reject) => {
    db.get(sql, params, (err, row) => {
      if (err) return reject(err);
      resolve(row);
    });
  });
}

function allQuery(sql, params = []) {
  return new Promise((resolve, reject) => {
    db.all(sql, params, (err, rows) => {
      if (err) return reject(err);
      resolve(rows);
    });
  });
}

async function initDb() {
  await runQuery(`
    CREATE TABLE IF NOT EXISTS products (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      name TEXT NOT NULL,
      description TEXT DEFAULT '',
      price REAL NOT NULL,
      stock INTEGER NOT NULL DEFAULT 0,
      created_at TEXT NOT NULL
    )
  `);
}

const app = express();
app.use(express.json());

app.get("/", (_req, res) => {
  res.json({
    service: "Products API",
    language: "JavaScript (Node.js)",
    port: PORT,
    database: DB_PATH,
    status: "running",
  });
});

app.get("/health", async (_req, res) => {
  try {
    const row = await getQuery("SELECT COUNT(*) AS total FROM products");
    res.json({
      status: "ok",
      service: "Products API",
      database: DB_PATH,
      products_count: row ? row.total : 0,
    });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.post("/products", async (req, res) => {
  try {
    const { name, description = "", price, stock = 0 } = req.body || {};

    if (!name || typeof name !== "string" || !name.trim()) {
      return res.status(400).json({ error: "El campo 'name' es obligatorio" });
    }
    const parsedPrice = Number(price);
    if (price === undefined || Number.isNaN(parsedPrice) || parsedPrice < 0) {
      return res.status(400).json({ error: "El campo 'price' debe ser un número válido mayor o igual a 0" });
    }
    const parsedStock = Number(stock);
    if (Number.isNaN(parsedStock) || !Number.isInteger(parsedStock) || parsedStock < 0) {
      return res.status(400).json({ error: "El campo 'stock' debe ser un entero mayor o igual a 0" });
    }

    const now = new Date().toISOString();
    const result = await runQuery(
      "INSERT INTO products (name, description, price, stock, created_at) VALUES (?, ?, ?, ?, ?)",
      [name.trim(), String(description), parsedPrice, parsedStock, now]
    );

    const created = await getQuery("SELECT * FROM products WHERE id = ?", [result.lastID]);
    return res.status(201).json({
      message: "Producto registrado exitosamente",
      product: created,
    });
  } catch (err) {
    return res.status(500).json({ error: err.message });
  }
});

app.get("/products", async (_req, res) => {
  try {
    const products = await allQuery("SELECT * FROM products ORDER BY id ASC");
    return res.json({
      count: products.length,
      products,
    });
  } catch (err) {
    return res.status(500).json({ error: err.message });
  }
});

app.get("/products/:id", async (req, res) => {
  try {
    const id = Number(req.params.id);
    if (!Number.isInteger(id) || id <= 0) {
      return res.status(400).json({ error: "ID de producto inválido" });
    }

    const product = await getQuery("SELECT * FROM products WHERE id = ?", [id]);
    if (!product) {
      return res.status(404).json({ error: `Producto con ID ${id} no encontrado` });
    }

    return res.json({ product });
  } catch (err) {
    return res.status(500).json({ error: err.message });
  }
});

async function updateProductHandler(req, res) {
  try {
    const id = Number(req.params.id);
    if (!Number.isInteger(id) || id <= 0) {
      return res.status(400).json({ error: "ID de producto inválido" });
    }

    const existing = await getQuery("SELECT * FROM products WHERE id = ?", [id]);
    if (!existing) {
      return res.status(404).json({ error: `Producto con ID ${id} no encontrado` });
    }

    const { name, description, price, stock } = req.body || {};

    const newName = name !== undefined ? String(name).trim() : existing.name;
    if (!newName) {
      return res.status(400).json({ error: "El campo 'name' no puede estar vacío" });
    }

    const newDescription = description !== undefined ? String(description) : existing.description;
    const newPrice = price !== undefined ? Number(price) : existing.price;
    if (Number.isNaN(newPrice) || newPrice < 0) {
      return res.status(400).json({ error: "El campo 'price' debe ser mayor o igual a 0" });
    }

    const newStock = stock !== undefined ? Number(stock) : existing.stock;
    if (Number.isNaN(newStock) || !Number.isInteger(newStock) || newStock < 0) {
      return res.status(400).json({ error: "El campo 'stock' debe ser un entero mayor o igual a 0" });
    }

    await runQuery(
      "UPDATE products SET name = ?, description = ?, price = ?, stock = ? WHERE id = ?",
      [newName, newDescription, newPrice, newStock, id]
    );

    const updated = await getQuery("SELECT * FROM products WHERE id = ?", [id]);
    return res.json({
      message: "Producto actualizado exitosamente",
      product: updated,
    });
  } catch (err) {
    return res.status(500).json({ error: err.message });
  }
}

app.put("/products/:id", updateProductHandler);
app.patch("/products/:id", updateProductHandler);

app.delete("/products/:id", async (req, res) => {
  try {
    const id = Number(req.params.id);
    if (!Number.isInteger(id) || id <= 0) {
      return res.status(400).json({ error: "ID de producto inválido" });
    }

    const existing = await getQuery("SELECT * FROM products WHERE id = ?", [id]);
    if (!existing) {
      return res.status(404).json({ error: `Producto con ID ${id} no encontrado` });
    }

    await runQuery("DELETE FROM products WHERE id = ?", [id]);
    return res.json({
      message: `Producto con ID ${id} eliminado exitosamente`,
      deleted_id: id,
    });
  } catch (err) {
    return res.status(500).json({ error: err.message });
  }
});

initDb()
  .then(() => {
    app.listen(PORT, "0.0.0.0", () => {
      console.log(`Products API ejecutándose en el puerto ${PORT} (SQLite: ${DB_PATH})`);
    });
  })
  .catch((err) => {
    console.error("Error inicializando la base de datos:", err);
    process.exit(1);
  });
