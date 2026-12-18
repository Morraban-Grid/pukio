package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type seedProduct struct {
	sku, name, category string
	price               int64
	taxBP, stock        int
}

var demoProducts = []seedProduct{
	{"BEV-001", "Espresso", "Beverages", 250, 1800, 120},
	{"BEV-002", "Cappuccino", "Beverages", 320, 1800, 90},
	{"BEV-003", "Iced Latte", "Beverages", 380, 1800, 60},
	{"BEV-004", "Orange Juice 300ml", "Beverages", 290, 1800, 8},
	{"BEV-005", "Sparkling Water", "Beverages", 180, 0, 150},
	{"BKY-001", "Butter Croissant", "Bakery", 275, 1800, 40},
	{"BKY-002", "Blueberry Muffin", "Bakery", 310, 1800, 35},
	{"BKY-003", "Sourdough Loaf", "Bakery", 650, 0, 6},
	{"BKY-004", "Cinnamon Roll", "Bakery", 340, 1800, 28},
	{"SNK-001", "Ham & Cheese Sandwich", "Snacks", 590, 1800, 25},
	{"SNK-002", "Avocado Toast", "Snacks", 720, 1800, 18},
	{"SNK-003", "Granola Bar", "Snacks", 190, 1800, 5},
	{"GRO-001", "Ground Coffee 250g", "Grocery", 1250, 0, 45},
	{"GRO-002", "Organic Honey 350g", "Grocery", 1480, 0, 22},
	{"GRO-003", "Reusable Cup", "Grocery", 1650, 1800, 30},
}

// SeedDemo inserts sample products and a week of sales when the database is empty.
func SeedDemo(ctx context.Context, db *sql.DB) error {
	var n int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM products").Scan(&n); err != nil || n > 0 {
		return err
	}
	now := time.Now().Format(time.RFC3339)
	for i, p := range demoProducts {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO products (sku,barcode,name,category,price,tax_rate_bp,stock,active,created_at) VALUES (?,?,?,?,?,?,?,1,?)`,
			p.sku, domain.InternalEAN13(int64(i+1)), p.name, p.category, p.price, p.taxBP, p.stock, now); err != nil {
			return err
		}
	}
	if _, err := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO store_settings (id, name, address, phone, tax_id, footer) VALUES (1, ?, ?, ?, ?, ?)`,
		"Pukio Demo Store", "123 Market Street\nSpringfield", "Tel 555-0100", "Tax ID TAX-0000000", "Thank you for your purchase!"); err != nil {
		return err
	}
	return seedSales(ctx, db)
}

// seedSales creates deterministic historical sales for the dashboard.
func seedSales(ctx context.Context, db *sql.DB) error {
	type prod struct {
		id        int64
		sku, name string
		price     int64
		taxBP     int
	}
	rows, err := db.QueryContext(ctx, "SELECT id, sku, name, price, tax_rate_bp FROM products ORDER BY id")
	if err != nil {
		return err
	}
	var ps []prod
	for rows.Next() {
		var p prod
		if err := rows.Scan(&p.id, &p.sku, &p.name, &p.price, &p.taxBP); err != nil {
			rows.Close()
			return err
		}
		ps = append(ps, p)
	}
	rows.Close()

	seed := uint32(42)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>16) % n
	}
	salesPerDay := []int{6, 8, 5, 9, 7, 10, 8, 9, 12, 8, 14, 11, 16, 13} // two weeks, oldest -> today (the older week feeds the period comparison)
	for d, count := range salesPerDay {
		day := time.Now().AddDate(0, 0, -(len(salesPerDay) - 1 - d))
		for i := 0; i < count; i++ {
			ts := time.Date(day.Year(), day.Month(), day.Day(), 8+next(9), next(60), 0, 0, day.Location())
			var sub, tax int64
			type li struct {
				p       prod
				qty     int
				net, tx int64
			}
			var lis []li
			for k := 0; k < 1+next(3); k++ {
				p := ps[next(len(ps))]
				q := 1 + next(3)
				net := p.price * int64(q)
				tx := (net*int64(p.taxBP) + 5000) / 10000
				lis = append(lis, li{p, q, net, tx})
				sub += net
				tax += tx
			}
			method := []string{"cash", "card", "card", "transfer"}[next(4)]
			res, err := db.ExecContext(ctx,
				`INSERT INTO sales (number,subtotal,discount,tax,total,payment,tendered,change_due,created_at,cashier_id,cashier_name)
				 VALUES ('tmp',?,0,?,?,?,?,0,?,0,'Demo Cashier')`, sub, tax, sub+tax, method, sub+tax, ts.Format(time.RFC3339))
			if err != nil {
				return err
			}
			id, _ := res.LastInsertId()
			num := "S-" + ts.Format("20060102") + "-" + pad5(id)
			if _, err := db.ExecContext(ctx, "UPDATE sales SET number=? WHERE id=?", num, id); err != nil {
				return err
			}
			for _, l := range lis {
				if _, err := db.ExecContext(ctx,
					`INSERT INTO sale_items (sale_id,product_id,sku,name,unit_price,quantity,tax_rate_bp,discount,subtotal,tax)
					 VALUES (?,?,?,?,?,?,?,0,?,?)`,
					id, l.p.id, l.p.sku, l.p.name, l.p.price, l.qty, l.p.taxBP, l.net, l.tx); err != nil {
					return err
				}
			}
		}
	}
	return seedRefunds(ctx, db)
}

// seedRefunds refunds one unit of the first item of every 17th sale so the
// dashboard and the sales list show refunds. Stock is left untouched.
func seedRefunds(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx,
		`SELECT s.id, s.payment, s.created_at, i.id, i.product_id, i.sku, i.name, i.quantity, i.subtotal, i.tax
		 FROM sales s JOIN sale_items i ON i.id = (SELECT MIN(id) FROM sale_items WHERE sale_id = s.id)
		 WHERE s.id % 17 = 0 ORDER BY s.id`)
	if err != nil {
		return err
	}
	type row struct {
		saleID, itemID, productID, sub, tax int64
		qty                                 int
		method, created, sku, name          string
	}
	var list []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.saleID, &r.method, &r.created, &r.itemID, &r.productID, &r.sku, &r.name, &r.qty, &r.sub, &r.tax); err != nil {
			rows.Close()
			return err
		}
		list = append(list, r)
	}
	rows.Close()
	reasons := []string{"Customer changed their mind", "Wrong item", "Product arrived damaged"}
	for i, r := range list {
		// one unit: exact amounts when the item had a single unit, else proportional
		sub, tax := r.sub, r.tax
		if r.qty > 1 {
			sub, tax = (2*r.sub+int64(r.qty))/(2*int64(r.qty)), (2*r.tax+int64(r.qty))/(2*int64(r.qty))
		}
		ts, _ := time.Parse(time.RFC3339, r.created)
		ts = ts.Add(2 * time.Hour)
		if ts.After(time.Now()) {
			ts = time.Now()
		}
		res, err := db.ExecContext(ctx,
			`INSERT INTO refunds (number,sale_id,subtotal,tax,total,reason,restock,method,user_id,user_name,created_at)
			 VALUES ('tmp',?,?,?,?,?,0,?,0,'Demo Admin',?)`,
			r.saleID, sub, tax, sub+tax, reasons[i%len(reasons)], r.method, ts.Format(time.RFC3339))
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		if _, err := db.ExecContext(ctx, "UPDATE refunds SET number=? WHERE id=?", "R-"+ts.Format("20060102")+"-"+pad5(id), id); err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO refund_items (refund_id,sale_item_id,product_id,sku,name,quantity,subtotal,tax) VALUES (?,?,?,?,?,1,?,?)`,
			id, r.itemID, r.productID, r.sku, r.name, sub, tax); err != nil {
			return err
		}
	}
	return nil
}

func pad5(n int64) string {
	s := ""
	for i := 0; i < 5; i++ {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
