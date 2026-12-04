package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Order struct {
	ID           int64   `json:"id"`
	CustomerName string  `json:"customer_name"`
	ProductName  string  `json:"product_name"`
	Quantity     int     `json:"quantity"`
	TotalPrice   float64 `json:"total_price"`
	Status       string  `json:"status"`
	OrderDate    string  `json:"order_date"`
	Notes        string  `json:"notes"`
}

type OrderCreateRequest struct {
	CustomerName string  `json:"customer_name"`
	ProductName  string  `json:"product_name"`
	Quantity     int     `json:"quantity"`
	TotalPrice   float64 `json:"total_price"`
	Status       string  `json:"status"`
	Notes        string  `json:"notes"`
}

type OrderUpdateRequest struct {
	CustomerName *string  `json:"customer_name"`
	ProductName  *string  `json:"product_name"`
	Quantity     *int     `json:"quantity"`
	TotalPrice   *float64 `json:"total_price"`
	Status       *string  `json:"status"`
	Notes        *string  `json:"notes"`
}

var db *sql.DB
var dbPath string
var port string

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func initDB() error {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		customer_name TEXT NOT NULL,
		product_name TEXT NOT NULL,
		quantity INTEGER NOT NULL DEFAULT 1,
		total_price REAL NOT NULL,
		status TEXT NOT NULL DEFAULT 'pendiente',
		order_date TEXT NOT NULL,
		notes TEXT DEFAULT ''
	);`
	_, err = db.Exec(schema)
	return err
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service":  "Orders API",
		"language": "Go (Golang)",
		"port":     8002,
		"database": dbPath,
		"status":   "running",
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	var total int
	_ = db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&total)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"service":      "Orders API",
		"database":     dbPath,
		"orders_count": total,
	})
}

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	var req OrderCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Cuerpo JSON inválido"})
		return
	}

	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.ProductName = strings.TrimSpace(req.ProductName)
	req.Status = strings.TrimSpace(req.Status)

	if req.CustomerName == "" || req.ProductName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "Los campos 'customer_name' y 'product_name' son obligatorios",
		})
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	if req.TotalPrice < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "El campo 'total_price' no puede ser negativo",
		})
		return
	}
	if req.Status == "" {
		req.Status = "pendiente"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := db.Exec(
		`INSERT INTO orders (customer_name, product_name, quantity, total_price, status, order_date, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		req.CustomerName, req.ProductName, req.Quantity, req.TotalPrice, req.Status, now, req.Notes,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	id, _ := res.LastInsertId()
	order, err := fetchOrderByID(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Pedido creado exitosamente",
		"order":   order,
	})
}

func listOrdersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(
		`SELECT id, customer_name, product_name, quantity, total_price, status, order_date, notes
		 FROM orders ORDER BY id ASC`,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer rows.Close()

	orders := make([]Order, 0)
	for rows.Next() {
		var o Order
		if err := rows.Scan(
			&o.ID, &o.CustomerName, &o.ProductName, &o.Quantity,
			&o.TotalPrice, &o.Status, &o.OrderDate, &o.Notes,
		); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		orders = append(orders, o)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"count":  len(orders),
		"orders": orders,
	})
}

func fetchOrderByID(id int64) (*Order, error) {
	var o Order
	err := db.QueryRow(
		`SELECT id, customer_name, product_name, quantity, total_price, status, order_date, notes
		 FROM orders WHERE id = ?`, id,
	).Scan(&o.ID, &o.CustomerName, &o.ProductName, &o.Quantity, &o.TotalPrice, &o.Status, &o.OrderDate, &o.Notes)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func getOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "ID de pedido inválido"})
		return
	}

	order, err := fetchOrderByID(id)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"error": fmt.Sprintf("Pedido con ID %d no encontrado", id),
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}

func updateOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "ID de pedido inválido"})
		return
	}

	existing, err := fetchOrderByID(id)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"error": fmt.Sprintf("Pedido con ID %d no encontrado", id),
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	var req OrderUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Cuerpo JSON inválido"})
		return
	}

	if req.CustomerName != nil && strings.TrimSpace(*req.CustomerName) != "" {
		existing.CustomerName = strings.TrimSpace(*req.CustomerName)
	}
	if req.ProductName != nil && strings.TrimSpace(*req.ProductName) != "" {
		existing.ProductName = strings.TrimSpace(*req.ProductName)
	}
	if req.Quantity != nil && *req.Quantity > 0 {
		existing.Quantity = *req.Quantity
	}
	if req.TotalPrice != nil && *req.TotalPrice >= 0 {
		existing.TotalPrice = *req.TotalPrice
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		existing.Status = strings.TrimSpace(*req.Status)
	}
	if req.Notes != nil {
		existing.Notes = *req.Notes
	}

	_, err = db.Exec(
		`UPDATE orders
		 SET customer_name = ?, product_name = ?, quantity = ?, total_price = ?, status = ?, notes = ?
		 WHERE id = ?`,
		existing.CustomerName, existing.ProductName, existing.Quantity,
		existing.TotalPrice, existing.Status, existing.Notes, id,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	updated, _ := fetchOrderByID(id)
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Pedido actualizado exitosamente",
		"order":   updated,
	})
}

func deleteOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "ID de pedido inválido"})
		return
	}

	_, err = fetchOrderByID(id)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"error": fmt.Sprintf("Pedido con ID %d no encontrado", id),
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	if _, err := db.Exec("DELETE FROM orders WHERE id = ?", id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":    fmt.Sprintf("Pedido con ID %d eliminado exitosamente", id),
		"deleted_id": id,
	})
}

func main() {
	dbPath = os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "/data/orders.db"
	}
	port = os.Getenv("PORT")
	if port == "" {
		port = "8002"
	}

	if err := initDB(); err != nil {
		log.Fatalf("Error inicializando SQLite: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", rootHandler)
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /orders", createOrderHandler)
	mux.HandleFunc("GET /orders", listOrdersHandler)
	mux.HandleFunc("GET /orders/{id}", getOrderHandler)
	mux.HandleFunc("PUT /orders/{id}", updateOrderHandler)
	mux.HandleFunc("PATCH /orders/{id}", updateOrderHandler)
	mux.HandleFunc("PUT /orders/{id}/status", updateOrderHandler)
	mux.HandleFunc("PATCH /orders/{id}/status", updateOrderHandler)
	mux.HandleFunc("DELETE /orders/{id}", deleteOrderHandler)

	log.Printf("Orders API ejecutándose en el puerto %s (SQLite: %s)", port, dbPath)
	if err := http.ListenAndServe("0.0.0.0:"+port, mux); err != nil {
		log.Fatal(err)
	}
}
