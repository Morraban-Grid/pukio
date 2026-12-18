// Package sqlite is the outbound adapter that persists the domain in SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // pure Go driver, no CGO required
)

// migrations are applied in order; the applied count is kept in PRAGMA user_version.
var migrations = []string{`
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
`, `
CREATE TABLE users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT NOT NULL UNIQUE,
	display_name  TEXT NOT NULL,
	role          TEXT NOT NULL CHECK (role IN ('admin','cashier')),
	active        INTEGER NOT NULL DEFAULT 1,
	password_hash TEXT NOT NULL,
	created_at    TEXT NOT NULL
);
CREATE TABLE sessions (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	token_hash TEXT NOT NULL UNIQUE,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at TEXT NOT NULL,
	created_at TEXT NOT NULL
);
CREATE INDEX idx_sessions_user ON sessions(user_id);
ALTER TABLE sales ADD COLUMN cashier_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE sales ADD COLUMN cashier_name TEXT NOT NULL DEFAULT '';
CREATE TABLE refunds (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	number     TEXT NOT NULL UNIQUE,
	sale_id    INTEGER NOT NULL REFERENCES sales(id),
	subtotal   INTEGER NOT NULL,
	tax        INTEGER NOT NULL,
	total      INTEGER NOT NULL,
	reason     TEXT NOT NULL,
	restock    INTEGER NOT NULL,
	method     TEXT NOT NULL,
	user_id    INTEGER NOT NULL,
	user_name  TEXT NOT NULL,
	created_at TEXT NOT NULL
);
CREATE INDEX idx_refunds_sale ON refunds(sale_id);
CREATE INDEX idx_refunds_created ON refunds(created_at);
CREATE TABLE refund_items (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	refund_id    INTEGER NOT NULL REFERENCES refunds(id) ON DELETE CASCADE,
	sale_item_id INTEGER NOT NULL REFERENCES sale_items(id),
	product_id   INTEGER NOT NULL,
	sku          TEXT NOT NULL,
	name         TEXT NOT NULL,
	quantity     INTEGER NOT NULL,
	subtotal     INTEGER NOT NULL,
	tax          INTEGER NOT NULL
);
CREATE INDEX idx_refund_items_refund ON refund_items(refund_id);
`, `
ALTER TABLE products ADD COLUMN barcode TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX idx_products_barcode ON products(barcode) WHERE barcode <> '';
`, `
CREATE TABLE store_settings (
	id      INTEGER PRIMARY KEY CHECK (id = 1),
	name    TEXT NOT NULL,
	address TEXT NOT NULL,
	phone   TEXT NOT NULL,
	tax_id  TEXT NOT NULL,
	footer  TEXT NOT NULL
);
`, `
ALTER TABLE users ADD COLUMN must_change_password INTEGER NOT NULL DEFAULT 0;
`}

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
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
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
