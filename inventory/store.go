package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
)

var (
	ErrInvalid           = errors.New("invalid argument")
	ErrNotFound          = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type Store struct {
	db *sql.DB
}

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS stock(
		sku TEXT PRIMARY KEY,
		available INTEGER NOT NULL CHECK(available>=0)
	)`); err != nil {
		return nil, fmt.Errorf("create stock table: %w", err)
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO stock (sku,available) VALUES (?,?)`, "MOUSE-01", 10); err != nil {
		return nil, fmt.Errorf("seed stock table: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// check the stock
func (s *Store) CheckStock(ctx context.Context, sku string) (int32, error) {
	if sku == "" {
		return 0, fmt.Errorf("%w: sku is required", ErrInvalid)
	}
	var n int32
	err := s.db.QueryRowContext(ctx, "SELECT available FROM stock WHERE sku = ?", sku).Scan(&n)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("%w:%q", ErrNotFound, sku)
	}
	return n, err
}

func (s *Store) Reserve(ctx context.Context, sku string, qty int32) (int32, error) {
	if sku == "" || qty <= 0 {
		return 0, fmt.Errorf("%w: sku and qty are required", ErrInvalid)
	}
	res, err := s.db.ExecContext(ctx, "UPDATE stock SET available=available-? WHERE sku=? AND available>=?", qty, sku, qty)

	if err != nil {
		return 0, err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	//if the sku did not match / the product did not exist
	if changed == 0 {
		avail, err := s.CheckStock(ctx, sku)
		if err != nil {
			return 0, err
		}
		//if there is insufficient stock
		return avail, fmt.Errorf("%w: %d available", ErrInsufficientStock, avail)
	}
	return s.CheckStock(ctx, sku)
}
