package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/sqlite"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

func TestMigrationsAreVersionedAndIdempotent(t *testing.T) {
	path := "file:" + filepath.Join(t.TempDir(), "m.db")
	for i := 0; i < 2; i++ { // opening twice must not re-apply migrations
		db, err := sqlite.Open(path)
		if err != nil {
			t.Fatalf("open #%d: %v", i, err)
		}
		var v int
		_ = db.QueryRow("PRAGMA user_version").Scan(&v)
		if v != 2 {
			t.Fatalf("user_version = %d", v)
		}
		db.Close()
	}
}

func TestUpgradeFromVersion1KeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	// a database as created by v1.0 (no users, no cashier columns, user_version 0)
	_, err = raw.Exec(`CREATE TABLE products (id INTEGER PRIMARY KEY AUTOINCREMENT, sku TEXT NOT NULL UNIQUE, name TEXT NOT NULL, category TEXT NOT NULL,
		price INTEGER NOT NULL, tax_rate_bp INTEGER NOT NULL, stock INTEGER NOT NULL, active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
		CREATE TABLE sales (id INTEGER PRIMARY KEY AUTOINCREMENT, number TEXT NOT NULL UNIQUE, subtotal INTEGER NOT NULL, discount INTEGER NOT NULL,
		tax INTEGER NOT NULL, total INTEGER NOT NULL, payment TEXT NOT NULL, tendered INTEGER NOT NULL, change_due INTEGER NOT NULL, created_at TEXT NOT NULL);
		CREATE TABLE sale_items (id INTEGER PRIMARY KEY AUTOINCREMENT, sale_id INTEGER NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
		product_id INTEGER NOT NULL REFERENCES products(id), sku TEXT NOT NULL, name TEXT NOT NULL, unit_price INTEGER NOT NULL, quantity INTEGER NOT NULL,
		tax_rate_bp INTEGER NOT NULL, discount INTEGER NOT NULL, subtotal INTEGER NOT NULL, tax INTEGER NOT NULL);
		INSERT INTO products (sku,name,category,price,tax_rate_bp,stock,created_at) VALUES ('OLD','Old product','General',100,0,3,'2026-01-01T00:00:00Z');
		INSERT INTO sales (number,subtotal,discount,tax,total,payment,tendered,change_due,created_at) VALUES ('S-OLD',100,0,0,100,'card',100,0,'2026-01-01T10:00:00Z');`)
	if err != nil {
		t.Fatal(err)
	}
	raw.Close()

	db, err := sqlite.Open("file:" + path)
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	defer db.Close()
	sale, err := sqlite.NewSaleRepository(db).GetByID(context.Background(), 1)
	if err != nil || sale.Number != "S-OLD" || sale.CashierName != "" {
		t.Fatalf("old sale must survive: %+v %v", sale, err)
	}
}

func TestUsersAndSessions(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:users_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ur, sr := sqlite.NewUserRepository(db), sqlite.NewSessionRepository(db)
	now := time.Now()

	u := &domain.User{Username: "ann", DisplayName: "Ann", Role: domain.RoleCashier, Active: true, PasswordHash: "h", CreatedAt: now}
	if err := ur.Create(ctx, u); err != nil || u.ID == 0 {
		t.Fatalf("create: %v", err)
	}
	if err := ur.Create(ctx, &domain.User{Username: "ann", DisplayName: "Dup", Role: domain.RoleCashier, CreatedAt: now}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}
	got, err := ur.GetByUsername(ctx, "ann")
	if err != nil || got.PasswordHash != "h" || got.Role != domain.RoleCashier || !got.Active {
		t.Fatalf("get: %+v %v", got, err)
	}
	if _, err := ur.GetByID(ctx, 99); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("not found")
	}
	if n, _ := ur.CountActiveAdmins(ctx); n != 0 {
		t.Fatal("no admins yet")
	}
	got.Role = domain.RoleAdmin
	_ = ur.Update(ctx, &got)
	if n, _ := ur.CountActiveAdmins(ctx); n != 1 {
		t.Fatal("one admin")
	}

	mk := func(hash string, exp time.Duration) domain.Session {
		return domain.Session{TokenHash: hash, UserID: u.ID, CreatedAt: now, ExpiresAt: now.Add(exp)}
	}
	for _, s := range []domain.Session{mk("a", time.Hour), mk("b", time.Hour), mk("old", -time.Hour)} {
		if err := sr.Create(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	if s, err := sr.GetByTokenHash(ctx, "a"); err != nil || s.UserID != u.ID || s.Expired(now) {
		t.Fatalf("get session: %+v %v", s, err)
	}
	_ = sr.DeleteExpired(ctx, now)
	if _, err := sr.GetByTokenHash(ctx, "old"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("expired sessions must be purged")
	}
	_ = sr.DeleteByUser(ctx, u.ID, "a") // keep "a"
	if _, err := sr.GetByTokenHash(ctx, "b"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("b must be deleted")
	}
	if _, err := sr.GetByTokenHash(ctx, "a"); err != nil {
		t.Fatal("a must be kept")
	}
	_ = sr.DeleteByTokenHash(ctx, "a")
	if _, err := sr.GetByTokenHash(ctx, "a"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("a must be deleted")
	}
}

func TestRefundsAndNetReport(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:refunds_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pr, sr, rr, rep := sqlite.NewProductRepository(db), sqlite.NewSaleRepository(db), sqlite.NewRefundRepository(db), sqlite.NewReportRepository(db)
	now := time.Now()

	a := &domain.Product{SKU: "A", Name: "Apple", Category: "Fruit", Price: 1000, TaxRateBP: 1800, Stock: 10, Active: true, CreatedAt: now}
	b := &domain.Product{SKU: "B", Name: "Bread", Category: "Bakery", Price: 500, Stock: 10, Active: true, CreatedAt: now}
	_ = pr.Create(ctx, a)
	_ = pr.Create(ctx, b)
	sale, err := domain.NewSale([]domain.Line{{Product: a, Quantity: 3}, {Product: b, Quantity: 2}}, domain.PaymentCash, 0, 10000, now)
	if err != nil {
		t.Fatal(err)
	}
	sale.CashierID, sale.CashierName = 5, "Cathy"
	if err := sr.Save(ctx, sale); err != nil {
		t.Fatal(err)
	}
	if sale.Items[0].ID == 0 || sale.Items[1].ID == 0 || sale.Items[0].ID == sale.Items[1].ID {
		t.Fatalf("item ids must be assigned: %+v", sale.Items)
	}
	got, _ := sr.GetByID(ctx, sale.ID)
	if got.CashierID != 5 || got.CashierName != "Cathy" || got.Items[0].ID != sale.Items[0].ID {
		t.Fatalf("cashier/items round trip: %+v", got)
	}

	admin := domain.User{ID: 1, DisplayName: "Admin"}
	r1, err := domain.NewRefund(got, nil, []domain.RefundLine{{SaleItemID: got.Items[0].ID, Quantity: 1}}, "damaged", true, admin, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := rr.Save(ctx, r1); err != nil {
		t.Fatal(err)
	}
	if want := "R-" + now.Format("20060102") + "-00001"; r1.Number != want {
		t.Fatalf("number %q != %q", r1.Number, want)
	}
	byID, err := rr.ListBySales(ctx, []int64{sale.ID, 999})
	if err != nil || len(byID[sale.ID]) != 1 || len(byID[999]) != 0 {
		t.Fatalf("list: %+v %v", byID, err)
	}
	loaded := byID[sale.ID][0]
	if loaded.Total != r1.Total || len(loaded.Items) != 1 || loaded.Items[0].Name != "Apple" || loaded.Method != domain.PaymentCash || !loaded.Restock || loaded.UserName != "Admin" {
		t.Fatalf("round trip: %+v", loaded)
	}
	if l, _ := rr.ListBySales(ctx, nil); len(l) != 0 {
		t.Fatal("empty ids")
	}

	got.Refunds = byID[sale.ID]
	if got.Status() != domain.SalePartiallyRefunded {
		t.Fatalf("status %s", got.Status())
	}

	report, err := rep.Summary(ctx, now.AddDate(0, 0, -1), now)
	if err != nil {
		t.Fatal(err)
	}
	// sale: Apple 3x1000 + 18% = 3540, Bread 2x500 = 1000 -> 4540; refund of 1 Apple = 1180
	if report.Refunded != 1180 || report.RefundCount != 1 || report.Revenue != 4540-1180 || report.SalesCount != 1 {
		t.Fatalf("totals: %+v", report)
	}
	if report.Tax != 540-180 || report.AvgTicket != report.Revenue {
		t.Fatalf("tax/avg: %+v", report)
	}
	today := report.Daily[len(report.Daily)-1]
	if today.Revenue != 4540-1180 || today.Sales != 1 {
		t.Fatalf("daily: %+v", today)
	}
	var apple int
	for _, p := range report.TopProducts {
		if p.SKU == "A" {
			apple = p.Units
		}
	}
	if apple != 2 { // 3 sold - 1 refunded
		t.Fatalf("top product units must be net: %+v", report.TopProducts)
	}
}
