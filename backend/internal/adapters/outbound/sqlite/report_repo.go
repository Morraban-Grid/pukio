package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type ReportRepository struct{ db *sql.DB }

func NewReportRepository(db *sql.DB) *ReportRepository { return &ReportRepository{db: db} }

var _ application.ReportRepository = (*ReportRepository)(nil)

const lowStockThreshold = 10

func (r *ReportRepository) Summary(ctx context.Context, from, to time.Time) (domain.Report, error) {
	var rep domain.Report
	// created_at is stored as RFC3339; its first 10 chars are the local date.
	f, t := from.Format("2006-01-02"), to.Format("2006-01-02")

	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(total),0), COALESCE(SUM(subtotal),0), COALESCE(SUM(tax),0), COALESCE(SUM(discount),0), COUNT(*)
		 FROM sales WHERE substr(created_at,1,10) BETWEEN ? AND ?`, f, t).
		Scan(&rep.Revenue, &rep.Subtotal, &rep.Tax, &rep.Discount, &rep.SalesCount)
	if err != nil {
		return rep, err
	}
	if rep.SalesCount > 0 {
		rep.AvgTicket = domain.Money(int64(rep.Revenue) / int64(rep.SalesCount))
	}

	// Daily series, zero-filled so charts have no gaps.
	byDay := map[string]domain.DailyTotal{}
	rows, err := r.db.QueryContext(ctx,
		`SELECT substr(created_at,1,10) d, SUM(total), SUM(tax), COUNT(*)
		 FROM sales WHERE d BETWEEN ? AND ? GROUP BY d`, f, t)
	if err != nil {
		return rep, err
	}
	for rows.Next() {
		var d domain.DailyTotal
		if err := rows.Scan(&d.Date, &d.Revenue, &d.Tax, &d.Sales); err != nil {
			rows.Close()
			return rep, err
		}
		byDay[d.Date] = d
	}
	rows.Close()
	for d := from; !d.After(to) && d.Format("2006-01-02") <= t; d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		day, ok := byDay[key]
		if !ok {
			day = domain.DailyTotal{Date: key}
		}
		rep.Daily = append(rep.Daily, day)
	}

	rows, err = r.db.QueryContext(ctx,
		`SELECT i.sku, i.name, SUM(i.quantity) units, SUM(i.subtotal + i.tax)
		 FROM sale_items i JOIN sales s ON s.id = i.sale_id
		 WHERE substr(s.created_at,1,10) BETWEEN ? AND ?
		 GROUP BY i.sku, i.name ORDER BY units DESC, i.name LIMIT 5`, f, t)
	if err != nil {
		return rep, err
	}
	for rows.Next() {
		var p domain.TopProduct
		if err := rows.Scan(&p.SKU, &p.Name, &p.Units, &p.Revenue); err != nil {
			rows.Close()
			return rep, err
		}
		rep.TopProducts = append(rep.TopProducts, p)
	}
	rows.Close()

	rows, err = r.db.QueryContext(ctx,
		"SELECT "+productCols+" FROM products WHERE active=1 AND stock <= ? ORDER BY stock, name LIMIT 8", lowStockThreshold)
	if err != nil {
		return rep, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return rep, err
		}
		rep.LowStock = append(rep.LowStock, p)
	}
	return rep, rows.Err()
}
