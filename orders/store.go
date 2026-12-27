package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
	"time"
)

const (
	StatusPending   = "PENDING"
	StatusConfirmed = "CONFIRMED"
	StatusRejected  = "REJECTED"
)

var ErrOrderNotFound = errors.New("order not found")
var ErrInvalidStatus = errors.New("invalid order status")

type Order struct {
	ID        string
	SKU       string
	Quantity  int32
	Status    string
	CreatedAt int64
}
type OrderStore struct {
	db *sql.DB
}

func OpenOrderStore(path string) (*OrderStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS orders(
		id TEXT PRIMARY KEY,
		sku TEXT NOT NULL,
		quantity INTEGER NOT NULL CHECK(quantity>0),
		status TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`); err != nil {
		return nil, fmt.Errorf("create orders table: %w", err)
	}
	return &OrderStore{db: db}, nil
}
func (s *OrderStore) Close() error {
	return s.db.Close()
}
func (s *OrderStore) Create(ctx context.Context, order *Order) error {
	createdAt := time.Now().Unix()
	_, err := s.db.ExecContext(ctx, "INSERT INTO orders(id,sku,quantity,status,created_at) VALUES(?,?,?,?,?)",
		order.ID, order.SKU, order.Quantity, order.Status, createdAt)
	if err == nil {
		order.CreatedAt = createdAt
	}
	return err
}
func (s *OrderStore) Get(ctx context.Context, id string) (*Order, error) {
	o := Order{ID: id}
	err := s.db.QueryRowContext(ctx, "SELECT sku,quantity,status,created_at FROM orders WHERE id=?", id).Scan(&o.SKU, &o.Quantity, &o.Status, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOrderNotFound
	}
	return &o, err
}
func (s *OrderStore) SetStatus(ctx context.Context, id string, status string) error {
	switch status {
	case StatusPending, StatusConfirmed, StatusRejected:
	default:
		return fmt.Errorf("%w: %s", ErrInvalidStatus, status)
	}
	result, err := s.db.ExecContext(ctx, "UPDATE orders SET status=? WHERE id=?", status, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrOrderNotFound
	}
	return nil
}
