// Package sqlite is the outbound adapter that persists the domain in SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // pure Go driver, no CGO required
)

const schema = `
CREATE TABLE IF NOT EXISTS products (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	sku         TEXT NOT NULL UNIQUE,
	name        TEXT NOT NULL,
	category    TEXT NOT NULL,
	price       INTEGER NOT NULL CHECK (price >= 0),
	tax_rate_bp INTEGER NOT NULL CHECK (tax_rate_bp BETWEEN 0 AND 10000),
	stock       INTEGER NOT NULL CHECK (stock >= 0),
	active      INTEGER NOT NULL DEFAULT 1,
	created_at  TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sales (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	number     TEXT NOT NULL UNIQUE,
	subtotal   INTEGER NOT NULL,
	discount   INTEGER NOT NULL,
	tax        INTEGER NOT NULL,
	total      INTEGER NOT NULL,
	payment    TEXT NOT NULL,
	tendered   INTEGER NOT NULL,
	change_due INTEGER NOT NULL,
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sale_items (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	sale_id     INTEGER NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
	product_id  INTEGER NOT NULL REFERENCES products(id),
	sku         TEXT NOT NULL,
	name        TEXT NOT NULL,
	unit_price  INTEGER NOT NULL,
	quantity    INTEGER NOT NULL,
	tax_rate_bp INTEGER NOT NULL,
	discount    INTEGER NOT NULL,
	subtotal    INTEGER NOT NULL,
	tax         INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sale_items_sale ON sale_items(sale_id);
CREATE INDEX IF NOT EXISTS idx_sales_created ON sales(created_at);
`

// Open opens (and migrates) the database at dsn, e.g. "file:pukio.db" or ":memory:".
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// A single connection serializes writers, which is plenty for a POS and
	// keeps in-memory databases consistent.
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{"PRAGMA foreign_keys = ON", "PRAGMA busy_timeout = 5000", "PRAGMA journal_mode = WAL"} {
		if _, err := db.Exec(pragma); err != nil {
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

// executor is satisfied by both *sql.DB and *sql.Tx.
type executor interface {
	ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

type txKey struct{}

// TxManager implements application.TxManager.
type TxManager struct{ db *sql.DB }

func NewTxManager(db *sql.DB) *TxManager { return &TxManager{db: db} }

func (m *TxManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, nested := ctx.Value(txKey{}).(*sql.Tx); nested {
		return fn(ctx)
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func exec(ctx context.Context, db *sql.DB) executor {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return db
}
