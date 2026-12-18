package sqlite

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type ReportRepository struct{ db *sql.DB }

func NewReportRepository(db *sql.DB) *ReportRepository { return &ReportRepository{db: db} }

var _ application.ReportRepository = (*ReportRepository)(nil)

const lowStockThreshold = 10

// Summary reports the period net of refunds. Sales count by sale date and
// refunds by refund date. created_at is RFC3339, so its first 10 characters
// are the local date.
func (r *ReportRepository) Summary(ctx context.Context, from, to time.Time) (domain.Report, error) {
	var rep domain.Report
	f, t := from.Format("2006-01-02"), to.Format("2006-01-02")

	var gross, grossSub, grossTax, refTotal, refSub, refTax int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(total),0), COALESCE(SUM(subtotal),0), COALESCE(SUM(tax),0), COALESCE(SUM(discount),0), COUNT(*)
		 FROM sales WHERE substr(created_at,1,10) BETWEEN ? AND ?`, f, t).
		Scan(&gross, &grossSub, &grossTax, &rep.Discount, &rep.SalesCount)
	if err != nil {
		return rep, err
	}
	err = r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(total),0), COALESCE(SUM(subtotal),0), COALESCE(SUM(tax),0), COUNT(*)
		 FROM refunds WHERE substr(created_at,1,10) BETWEEN ? AND ?`, f, t).
		Scan(&refTotal, &refSub, &refTax, &rep.RefundCount)
	if err != nil {
		return rep, err
	}
	rep.Revenue = domain.Money(gross - refTotal)
	rep.Subtotal = domain.Money(grossSub - refSub)
	rep.Tax = domain.Money(grossTax - refTax)
	rep.Refunded = domain.Money(refTotal)
	if rep.SalesCount > 0 {
		rep.AvgTicket = domain.Money(int64(rep.Revenue) / int64(rep.SalesCount))
	}

	// Daily series, zero-filled so charts have no gaps.
	byDay := map[string]*domain.DailyTotal{}
	day := func(d string) *domain.DailyTotal {
		if byDay[d] == nil {
			byDay[d] = &domain.DailyTotal{Date: d}
		}
		return byDay[d]
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT substr(created_at,1,10) d, SUM(total), SUM(tax), COUNT(*)
		 FROM sales WHERE d BETWEEN ? AND ? GROUP BY d`, f, t)
	if err != nil {
		return rep, err
	}
	for rows.Next() {
		var d string
		var rev, tax int64
		var n int
		if err := rows.Scan(&d, &rev, &tax, &n); err != nil {
			rows.Close()
			return rep, err
		}
		x := day(d)
		x.Revenue += domain.Money(rev)
		x.Tax += domain.Money(tax)
		x.Sales += n
	}
	rows.Close()
	rows, err = r.db.QueryContext(ctx,
		`SELECT substr(created_at,1,10) d, SUM(total), SUM(tax)
		 FROM refunds WHERE d BETWEEN ? AND ? GROUP BY d`, f, t)
	if err != nil {
		return rep, err
	}
	for rows.Next() {
		var d string
		var rev, tax int64
		if err := rows.Scan(&d, &rev, &tax); err != nil {
			rows.Close()
			return rep, err
		}
		x := day(d)
		x.Revenue -= domain.Money(rev)
		x.Tax -= domain.Money(tax)
	}
	rows.Close()
	for d := from; d.Format("2006-01-02") <= t; d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		if x, ok := byDay[key]; ok {
			rep.Daily = append(rep.Daily, *x)
		} else {
			rep.Daily = append(rep.Daily, domain.DailyTotal{Date: key})
		}
	}

	// Top products: units and revenue net of refunded units.
	top := map[string]*domain.TopProduct{}
	collect := func(query string, sign int) error {
		rows, err := r.db.QueryContext(ctx, query, f, t)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sku, name string
			var units int
			var rev int64
			if err := rows.Scan(&sku, &name, &units, &rev); err != nil {
				return err
			}
			p := top[sku]
			if p == nil {
				p = &domain.TopProduct{SKU: sku, Name: name}
				top[sku] = p
			}
			p.Units += sign * units
			p.Revenue += domain.Money(int64(sign) * rev)
		}
		return rows.Err()
	}
	if err := collect(`SELECT i.sku, i.name, SUM(i.quantity), SUM(i.subtotal + i.tax)
		FROM sale_items i JOIN sales s ON s.id = i.sale_id
		WHERE substr(s.created_at,1,10) BETWEEN ? AND ? GROUP BY i.sku, i.name`, 1); err != nil {
		return rep, err
	}
	if err := collect(`SELECT i.sku, i.name, SUM(i.quantity), SUM(i.subtotal + i.tax)
		FROM refund_items i JOIN refunds s ON s.id = i.refund_id
		WHERE substr(s.created_at,1,10) BETWEEN ? AND ? GROUP BY i.sku, i.name`, -1); err != nil {
		return rep, err
	}
	for _, p := range top {
		if p.Units > 0 {
			rep.TopProducts = append(rep.TopProducts, *p)
		}
	}
	sort.Slice(rep.TopProducts, func(i, j int) bool {
		a, b := rep.TopProducts[i], rep.TopProducts[j]
		if a.Units != b.Units {
			return a.Units > b.Units
		}
		return a.Name < b.Name
	})
	if len(rep.TopProducts) > 5 {
		rep.TopProducts = rep.TopProducts[:5]
	}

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
