package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type ProductRepository struct{ db *sql.DB }

func NewProductRepository(db *sql.DB) *ProductRepository { return &ProductRepository{db: db} }

var _ application.ProductRepository = (*ProductRepository)(nil)

const productCols = "id, sku, barcode, name, category, price, tax_rate_bp, stock, active, created_at"

func scanProduct(sc interface{ Scan(...any) error }) (domain.Product, error) {
	var p domain.Product
	var created string
	var active int
	err := sc.Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Category, &p.Price, &p.TaxRateBP, &p.Stock, &active, &created)
	p.Active = active == 1
	p.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return p, err
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func (r *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	res, err := exec(ctx, r.db).ExecContext(ctx,
		`INSERT INTO products (sku, barcode, name, category, price, tax_rate_bp, stock, active, created_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		p.SKU, p.Barcode, p.Name, p.Category, p.Price, p.TaxRateBP, p.Stock, boolInt(p.Active), p.CreatedAt.Format(time.RFC3339))
	if isUnique(err) {
		return domain.ErrConflict
	}
	if err != nil {
		return err
	}
	p.ID, err = res.LastInsertId()
	return err
}

func (r *ProductRepository) Update(ctx context.Context, p *domain.Product) error {
	res, err := exec(ctx, r.db).ExecContext(ctx,
		`UPDATE products SET sku=?, barcode=?, name=?, category=?, price=?, tax_rate_bp=?, stock=?, active=? WHERE id=?`,
		p.SKU, p.Barcode, p.Name, p.Category, p.Price, p.TaxRateBP, p.Stock, boolInt(p.Active), p.ID)
	if isUnique(err) {
		return domain.ErrConflict
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id int64) (domain.Product, error) {
	p, err := scanProduct(exec(ctx, r.db).QueryRowContext(ctx, "SELECT "+productCols+" FROM products WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	return p, err
}

// GetByBarcodes returns the product whose barcode is any of the given
// equivalent forms (active products first).
func (r *ProductRepository) GetByBarcodes(ctx context.Context, codes []string) (domain.Product, error) {
	if len(codes) == 0 {
		return domain.Product{}, domain.ErrNotFound
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(codes)), ",")
	args := make([]any, len(codes))
	for i, c := range codes {
		args[i] = c
	}
	p, err := scanProduct(exec(ctx, r.db).QueryRowContext(ctx,
		"SELECT "+productCols+" FROM products WHERE barcode <> '' AND barcode IN ("+marks+") ORDER BY active DESC, id LIMIT 1", args...))
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	return p, err
}

func (r *ProductRepository) List(ctx context.Context, f application.ProductFilter) ([]domain.Product, error) {
	q := "SELECT " + productCols + " FROM products WHERE 1=1"
	var args []any
	if !f.IncludeInactive {
		q += " AND active = 1"
	}
	if f.Category != "" {
		q += " AND category = ?"
		args = append(args, f.Category)
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		q += " AND (name LIKE ? OR sku LIKE ? OR barcode LIKE ?)"
		like := "%" + s + "%"
		args = append(args, like, like, like)
	}
	q += " ORDER BY name COLLATE NOCASE"
	rows, err := exec(ctx, r.db).QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
