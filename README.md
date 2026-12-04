# Arquitectura de Microservicios con APIs Multilenguaje, SQLite y Docker

Implementación de una arquitectura de **cuatro microservicios independientes** desarrollados en **Python, Java, Go y JavaScript**, cada uno con su propia base de datos **SQLite**, su propio `Dockerfile` y persistencia aislada mediante volúmenes en **Docker Compose**.

> **Enlace del Repositorio en GitHub:** https://github.com/mateovivas453-dot/microservicios-multilenguaje-sqlite

---

## Arquitectura General

```mermaid
flowchart TB
    subgraph DC["Docker Compose - Orquestación"]
        direction LR
        subgraph S1["Contenedor 1 (:8000)"]
            U["Users API<br/>Python · FastAPI"] --> V1[("Volumen: users_sqlite_data<br/>/data/users.db")]
        end
        subgraph S2["Contenedor 2 (:8001)"]
            A["Auth API<br/>Java · Javalin + Maven"] --> V2[("Volumen: auth_sqlite_data<br/>/data/auth.db")]
        end
        subgraph S3["Contenedor 3 (:8002)"]
            O["Orders API<br/>Go · net/http"] --> V3[("Volumen: orders_sqlite_data<br/>/data/orders.db")]
        end
        subgraph S4["Contenedor 4 (:8003)"]
            P["Products API<br/>JavaScript · Express"] --> V4[("Volumen: products_sqlite_data<br/>/data/products.db")]
        end
    end
```

### Resumen de Servicios

| Servicio | Lenguaje / Stack | Puerto | Base de Datos SQLite | Volumen Docker | Archivo de Dependencias | Responsabilidad |
| :--- | :--- | :---: | :--- | :--- | :--- | :--- |
| **Users API** | Python 3.12 (FastAPI) | `8000` | `/data/users.db` | `users_sqlite_data` | `requirements.txt` | CRUD completo de usuarios |
| **Auth API** | Java 17 (Maven + Javalin) | `8001` | `/data/auth.db` | `auth_sqlite_data` | `pom.xml` | Login, validación y auditoría de accesos |
| **Orders API** | Go 1.22 (`net/http`) | `8002` | `/data/orders.db` | `orders_sqlite_data` | `go.mod` | CRUD y estados de pedidos |
| **Products API** | JavaScript (Node 20 + Express) | `8003` | `/data/products.db` | `products_sqlite_data` | `package.json` | CRUD e inventario de productos |

---

## Estructura del Repositorio

```text
microservicios-multilenguaje-sqlite/
├── docker-compose.yml          # Orquestación de los 4 servicios y 4 volúmenes persistentes
├── demo-validacion.ps1         # Script automatizado de demostración y prueba de persistencia
├── README.md                   # Documentación e instrucciones de ejecución y pruebas
├── users-api/                  # Microservicio 1: Python (:8000)
│   ├── app.py
│   ├── init.sql
│   ├── requirements.txt
│   └── Dockerfile
├── auth-api/                   # Microservicio 2: Java (:8001)
│   ├── pom.xml
│   ├── init.sql
│   ├── Dockerfile
│   └── src/main/java/com/microservices/auth/AuthServer.java
├── orders-api/                 # Microservicio 3: Go (:8002)
│   ├── main.go
│   ├── go.mod
│   ├── init.sql
│   └── Dockerfile
└── products-api/               # Microservicio 4: JavaScript (:8003)
    ├── index.js
    ├── package.json
    ├── init.sql
    └── Dockerfile
```

---

## Requisitos Previos

- **Docker Desktop** (con soporte para `docker compose`).

---

## Ejecución con Docker Compose

### 1. Construir y levantar los cuatro contenedores
```bash
docker compose up -d --build
```

### 2. Verificar el estado de los contenedores y volúmenes
```bash
docker compose ps
docker volume ls | findstr sqlite
```

### 3. Visualizar logs en tiempo real
```bash
docker compose logs -f
```

### 4. Detener los contenedores (conservando los datos en los volúmenes)
```bash
docker compose down
```

> **Nota:** Los datos almacenados en `users.db`, `auth.db`, `orders.db` y `products.db` se mantienen intactos al ejecutar `docker compose down` y volver a levantar con `docker compose up -d`. Únicamente se eliminarían si se usara explícitamente `docker compose down -v`.

---

## Prueba de Endpoints (cURL)

### 1. Users API — Python (`http://localhost:8000`)

- **Estado del servicio:**
  ```bash
  curl http://localhost:8000/health
  ```
- **Registrar usuario (`POST /users`):**
  ```bash
  curl -X POST http://localhost:8000/users \
    -H "Content-Type: application/json" \
    -d '{"name":"Mateo Vivas","email":"mateo@ejemplo.com","password":"miPassword123"}'
  ```
- **Consultar lista de usuarios (`GET /users`):**
  ```bash
  curl http://localhost:8000/users
  ```
- **Consultar usuario por ID (`GET /users/1`):**
  ```bash
  curl http://localhost:8000/users/1
  ```
- **Actualizar usuario (`PUT /users/1`):**
  ```bash
  curl -X PUT http://localhost:8000/users/1 \
    -H "Content-Type: application/json" \
    -d '{"name":"Mateo Vivas Actualizado","email":"mateo@ejemplo.com"}'
  ```
- **Eliminar usuario (`DELETE /users/1`):**
  ```bash
  curl -X DELETE http://localhost:8000/users/1
  ```

---

### 2. Auth API — Java (`http://localhost:8001`)

> Al iniciar por primera vez, `auth.db` crea las credenciales de prueba `admin@ejemplo.com` / `admin123` y `usuario@ejemplo.com` / `clave123`. También permite registrar nuevas credenciales.

- **Verificar estado de la API (`GET /auth/status`):**
  ```bash
  curl http://localhost:8001/auth/status
  ```
- **Registrar nuevas credenciales (`POST /auth/register`):**
  ```bash
  curl -X POST http://localhost:8001/auth/register \
    -H "Content-Type: application/json" \
    -d '{"username":"mateo@ejemplo.com","password":"miPassword123"}'
  ```
- **Login con credenciales válidas (`POST /auth/login`):**
  ```bash
  curl -X POST http://localhost:8001/auth/login \
    -H "Content-Type: application/json" \
    -d '{"username":"admin@ejemplo.com","password":"admin123"}'
  ```
- **Login con credenciales inválidas (`POST /auth/login`):**
  ```bash
  curl -X POST http://localhost:8001/auth/login \
    -H "Content-Type: application/json" \
    -d '{"username":"admin@ejemplo.com","password":"claveIncorrecta"}'
  ```
- **Consultar historial de sesiones/intentos en SQLite (`GET /auth/logs`):**
  ```bash
  curl http://localhost:8001/auth/logs
  ```

---

### 3. Orders API — Go (`http://localhost:8002`)

- **Estado del servicio:**
  ```bash
  curl http://localhost:8002/health
  ```
- **Crear pedido (`POST /orders`):**
  ```bash
  curl -X POST http://localhost:8002/orders \
    -H "Content-Type: application/json" \
    -d '{"customer_name":"Mateo Vivas","product_name":"Laptop Gamer","quantity":1,"total_price":1299.99,"status":"pendiente","notes":"Entrega urgente"}'
  ```
- **Consultar todos los pedidos (`GET /orders`):**
  ```bash
  curl http://localhost:8002/orders
  ```
- **Consultar pedido por ID (`GET /orders/1`):**
  ```bash
  curl http://localhost:8002/orders/1
  ```
- **Actualizar estado del pedido (`PATCH /orders/1/status` o `PUT /orders/1`):**
  ```bash
  curl -X PATCH http://localhost:8002/orders/1/status \
    -H "Content-Type: application/json" \
    -d '{"status":"enviado"}'
  ```
- **Eliminar pedido (`DELETE /orders/1`):**
  ```bash
  curl -X DELETE http://localhost:8002/orders/1
  ```

---

### 4. Products API — JavaScript (`http://localhost:8003`)

- **Estado del servicio:**
  ```bash
  curl http://localhost:8003/health
  ```
- **Registrar producto (`POST /products`):**
  ```bash
  curl -X POST http://localhost:8003/products \
    -H "Content-Type: application/json" \
    -d '{"name":"Laptop Gamer","description":"RTX 4060, 16GB RAM, 1TB SSD","price":1299.99,"stock":15}'
  ```
- **Consultar lista de productos (`GET /products`):**
  ```bash
  curl http://localhost:8003/products
  ```
- **Consultar producto por ID (`GET /products/1`):**
  ```bash
  curl http://localhost:8003/products/1
  ```
- **Actualizar producto (`PUT /products/1`):**
  ```bash
  curl -X PUT http://localhost:8003/products/1 \
    -H "Content-Type: application/json" \
    -d '{"name":"Laptop Gamer Pro","description":"RTX 4070, 32GB RAM, 1TB SSD","price":1499.99,"stock":10}'
  ```
- **Eliminar producto (`DELETE /products/1`):**
  ```bash
  curl -X DELETE http://localhost:8003/products/1
  ```

---

## Demostración de Persistencia ante Recreación de Contenedores

Puedes ejecutar el script incluido en PowerShell para validar extremo a extremo los 4 servicios, sus operaciones CRUD y la persistencia tras destruir y recrear los contenedores:

```powershell
.\demo-validacion.ps1
```

O manualmente paso a paso:

1. Crea registros en las 4 APIs (`POST /users`, `POST /auth/login`, `POST /orders`, `POST /products`).
2. Detén y elimina los contenedores:
   ```bash
   docker compose down
   ```
3. Vuelve a crear e iniciar los contenedores:
   ```bash
   docker compose up -d
   ```
4. Consulta nuevamente `GET /users`, `GET /auth/logs`, `GET /orders` y `GET /products` y comprueba que todos los registros permanecen almacenados en sus respectivos volúmenes SQLite.
