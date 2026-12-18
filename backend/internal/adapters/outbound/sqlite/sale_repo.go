package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type SaleRepository struct{ db *sql.DB }

func NewSaleRepository(db *sql.DB) *SaleRepository { return &SaleRepository{db: db} }

var _ application.SaleRepository = (*SaleRepository)(nil)

const saleCols = "id, number, subtotal, discount, tax, total, payment, tendered, change_due, created_at, cashier_id, cashier_name"

func scanSale(sc interface{ Scan(...any) error }) (domain.Sale, error) {
	var s domain.Sale
	var created, payment string
	err := sc.Scan(&s.ID, &s.Number, &s.Subtotal, &s.Discount, &s.Tax, &s.Total, &payment, &s.Tendered, &s.Change, &created, &s.CashierID, &s.CashierName)
	s.Payment = domain.PaymentMethod(payment)
	s.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return s, err
}

func (r *SaleRepository) Save(ctx context.Context, s *domain.Sale) error {
	e := exec(ctx, r.db)
	// Temporary unique number, replaced once the row id is known.
	res, err := e.ExecContext(ctx,
		`INSERT INTO sales (number, subtotal, discount, tax, total, payment, tendered, change_due, created_at, cashier_id, cashier_name)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		fmt.Sprintf("tmp-%d", time.Now().UnixNano()), s.Subtotal, s.Discount, s.Tax, s.Total,
		string(s.Payment), s.Tendered, s.Change, s.CreatedAt.Format(time.RFC3339), s.CashierID, s.CashierName)
	if err != nil {
		return err
	}
	if s.ID, err = res.LastInsertId(); err != nil {
		return err
	}
	s.Number = fmt.Sprintf("S-%s-%05d", s.CreatedAt.Format("20060102"), s.ID)
	if _, err := e.ExecContext(ctx, "UPDATE sales SET number=? WHERE id=?", s.Number, s.ID); err != nil {
		return err
	}
	for i, it := range s.Items {
		res, err := e.ExecContext(ctx,
			`INSERT INTO sale_items (sale_id, product_id, sku, name, unit_price, quantity, tax_rate_bp, discount, subtotal, tax)
			 VALUES (?,?,?,?,?,?,?,?,?,?)`,
			s.ID, it.ProductID, it.SKU, it.Name, it.UnitPrice, it.Quantity, it.TaxRateBP, it.Discount, it.Subtotal, it.Tax)
		if err != nil {
			return err
		}
		if s.Items[i].ID, err = res.LastInsertId(); err != nil {
			return err
		}
	}
	return nil
}

func (r *SaleRepository) items(ctx context.Context, saleID int64) ([]domain.SaleItem, error) {
	rows, err := exec(ctx, r.db).QueryContext(ctx,
		`SELECT id, product_id, sku, name, unit_price, quantity, tax_rate_bp, discount, subtotal, tax
		 FROM sale_items WHERE sale_id=? ORDER BY id`, saleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.SaleItem
	for rows.Next() {
		var it domain.SaleItem
		if err := rows.Scan(&it.ID, &it.ProductID, &it.SKU, &it.Name, &it.UnitPrice, &it.Quantity, &it.TaxRateBP, &it.Discount, &it.Subtotal, &it.Tax); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *SaleRepository) GetByID(ctx context.Context, id int64) (domain.Sale, error) {
	s, err := scanSale(exec(ctx, r.db).QueryRowContext(ctx, "SELECT "+saleCols+" FROM sales WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return s, domain.ErrNotFound
	}
	if err != nil {
		return s, err
	}
	s.Items, err = r.items(ctx, s.ID)
	return s, err
}

func (r *SaleRepository) List(ctx context.Context, limit int) ([]domain.Sale, error) {
	rows, err := exec(ctx, r.db).QueryContext(ctx, "SELECT "+saleCols+" FROM sales ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	var out []domain.Sale
	for rows.Next() {
		s, err := scanSale(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, s)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if out == nil {
		out = []domain.Sale{}
	}
	for i := range out {
		if out[i].Items, err = r.items(ctx, out[i].ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}
