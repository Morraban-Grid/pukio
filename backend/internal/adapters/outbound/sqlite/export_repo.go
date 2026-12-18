package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type ExportRepository struct{ db *sql.DB }

func NewExportRepository(db *sql.DB) *ExportRepository { return &ExportRepository{db: db} }

var _ application.ExportRepository = (*ExportRepository)(nil)

// SaleLines returns one row per sale line, by sale date. created_at is
// RFC3339, so its first 10 characters are the local date.
func (r *ExportRepository) SaleLines(ctx context.Context, dr domain.DateRange) ([]domain.SaleExportLine, error) {
	from, to := dr.Bounds()
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.number, s.created_at, s.cashier_name, s.payment,
		       i.sku, i.name, i.quantity, i.unit_price, i.discount, i.subtotal, i.tax_rate_bp, i.tax,
		       (SELECT COALESCE(SUM(quantity),0) FROM sale_items WHERE sale_id = s.id),
		       (SELECT COALESCE(SUM(ri.quantity),0) FROM refund_items ri JOIN refunds rf ON rf.id = ri.refund_id WHERE rf.sale_id = s.id),
		       (SELECT COALESCE(SUM(quantity),0) FROM refund_items WHERE sale_item_id = i.id)
		FROM sales s JOIN sale_items i ON i.sale_id = s.id
		WHERE substr(s.created_at,1,10) BETWEEN ? AND ?
		ORDER BY s.id, i.id`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.SaleExportLine{}
	for rows.Next() {
		var l domain.SaleExportLine
		var created, payment string
		var sold, refunded int
		if err := rows.Scan(&l.SaleNumber, &created, &l.Cashier, &payment, &l.SKU, &l.Product, &l.Quantity,
			&l.UnitPrice, &l.Discount, &l.Net, &l.TaxRateBP, &l.Tax, &sold, &refunded, &l.RefundedQuantity); err != nil {
			return nil, err
		}
		l.Payment = domain.PaymentMethod(payment)
		l.SaleDate, _ = time.Parse(time.RFC3339, created)
		l.Status = domain.StatusFromCounts(sold, refunded)
		out = append(out, l)
	}
	return out, rows.Err()
}

// RefundLines returns one row per refunded line, by refund date.
func (r *ExportRepository) RefundLines(ctx context.Context, dr domain.DateRange) ([]domain.RefundExportLine, error) {
	from, to := dr.Bounds()
	rows, err := r.db.QueryContext(ctx, `
		SELECT rf.number, rf.created_at, s.number, rf.user_name, rf.method,
		       ri.sku, ri.name, ri.quantity, ri.subtotal, ri.tax, rf.reason, rf.restock
		FROM refund_items ri
		JOIN refunds rf ON rf.id = ri.refund_id
		JOIN sales s ON s.id = rf.sale_id
		WHERE substr(rf.created_at,1,10) BETWEEN ? AND ?
		ORDER BY rf.id, ri.id`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.RefundExportLine{}
	for rows.Next() {
		var l domain.RefundExportLine
		var created, method string
		var restock int
		if err := rows.Scan(&l.RefundNumber, &created, &l.SaleNumber, &l.User, &method,
			&l.SKU, &l.Product, &l.Quantity, &l.Net, &l.Tax, &l.Reason, &restock); err != nil {
			return nil, err
		}
		l.Method = domain.PaymentMethod(method)
		l.RefundDate, _ = time.Parse(time.RFC3339, created)
		l.Restocked = restock == 1
		out = append(out, l)
	}
	return out, rows.Err()
}
