package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/sqlite"
	"github.com/Morraban-Grid/pukio/backend/internal/application"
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
		if v != 5 {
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
	old, err := sqlite.NewProductRepository(db).GetByID(context.Background(), 1)
	if err != nil || old.SKU != "OLD" || old.Barcode != "" || old.Stock != 3 {
		t.Fatalf("old product must survive with an empty barcode: %+v %v", old, err)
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

func TestExportLinesMatchTheApplicationTotals(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:export_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pr, sr, rr := sqlite.NewProductRepository(db), sqlite.NewSaleRepository(db), sqlite.NewRefundRepository(db)
	ex := sqlite.NewExportRepository(db)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)

	a := &domain.Product{SKU: "A", Name: "Apple", Category: "Fruit", Price: 1000, TaxRateBP: 1800, Stock: 20, Active: true, CreatedAt: now}
	b := &domain.Product{SKU: "B", Name: "Bread", Category: "Bakery", Price: 333, Stock: 20, Active: true, CreatedAt: now}
	_ = pr.Create(ctx, a)
	_ = pr.Create(ctx, b)

	var sales []*domain.Sale
	for _, at := range []time.Time{yesterday, now} {
		s, err := domain.NewSale([]domain.Line{{Product: a, Quantity: 3}, {Product: b, Quantity: 2}}, domain.PaymentCard, 1000, 0, at)
		if err != nil {
			t.Fatal(err)
		}
		s.CashierName = "Cathy"
		if err := sr.Save(ctx, s); err != nil {
			t.Fatal(err)
		}
		sales = append(sales, s)
	}
	// refund 2 of the 3 apples of the first sale, today
	first, _ := sr.GetByID(ctx, sales[0].ID)
	rf, err := domain.NewRefund(first, nil, []domain.RefundLine{{SaleItemID: first.Items[0].ID, Quantity: 2}}, "damaged, \"cracked\"", false, domain.User{ID: 1, DisplayName: "Admin"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := rr.Save(ctx, rf); err != nil {
		t.Fatal(err)
	}

	all, err := ex.SaleLines(ctx, domain.DateRange{})
	if err != nil || len(all) != 4 {
		t.Fatalf("lines: %d %v", len(all), err)
	}
	// ordered by sale, then line; status and refunded quantity come from the refunds
	if all[0].SaleNumber != sales[0].Number || all[0].SKU != "A" || all[1].SKU != "B" || all[2].SaleNumber != sales[1].Number {
		t.Fatalf("order: %+v", all)
	}
	if all[0].RefundedQuantity != 2 || all[1].RefundedQuantity != 0 || all[0].Status != domain.SalePartiallyRefunded || all[2].Status != domain.SaleCompleted {
		t.Fatalf("status/refunded: %+v", all)
	}
	if all[0].Cashier != "Cathy" || all[0].Payment != domain.PaymentCard || all[0].SaleDate.IsZero() {
		t.Fatalf("fields: %+v", all[0])
	}
	// consistency: the sum of line totals equals the sum of sale totals
	var lines, totals domain.Money
	for _, l := range all {
		lines += l.LineTotal()
	}
	for _, s := range sales {
		totals += s.Total
	}
	if lines != totals {
		t.Fatalf("line totals %d != sale totals %d", lines, totals)
	}

	today := now.Format("2006-01-02")
	if l, _ := ex.SaleLines(ctx, domain.DateRange{From: today}); len(l) != 2 || l[0].SaleNumber != sales[1].Number {
		t.Fatalf("from filter: %d", len(l))
	}
	if l, _ := ex.SaleLines(ctx, domain.DateRange{To: yesterday.Format("2006-01-02")}); len(l) != 2 || l[0].SaleNumber != sales[0].Number {
		t.Fatalf("to filter: %d", len(l))
	}
	if l, _ := ex.SaleLines(ctx, domain.DateRange{From: "2000-01-01", To: "2000-01-02"}); len(l) != 0 {
		t.Fatal("empty range must return no rows")
	}

	refunds, err := ex.RefundLines(ctx, domain.DateRange{})
	if err != nil || len(refunds) != 1 {
		t.Fatalf("refund lines: %d %v", len(refunds), err)
	}
	r0 := refunds[0]
	if r0.Total() != rf.Total || r0.SaleNumber != first.Number || r0.Quantity != 2 || r0.Restocked || r0.Reason != `damaged, "cracked"` || r0.User != "Admin" || r0.Product != "Apple" {
		t.Fatalf("refund line: %+v", r0)
	}
	// refunds are filtered by refund date, not by sale date
	if l, _ := ex.RefundLines(ctx, domain.DateRange{To: yesterday.Format("2006-01-02")}); len(l) != 0 {
		t.Fatal("refund happened today")
	}
	if l, _ := ex.RefundLines(ctx, domain.DateRange{From: today, To: today}); len(l) != 1 {
		t.Fatal("refund must be found by its own date")
	}
}

func TestReportRangeIsConsistent(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:range_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pr, sr, rr, rep := sqlite.NewProductRepository(db), sqlite.NewSaleRepository(db), sqlite.NewRefundRepository(db), sqlite.NewReportRepository(db)
	now := time.Now()
	day := func(back int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location()).AddDate(0, 0, -back)
	}

	p := &domain.Product{SKU: "A", Name: "Apple", Category: "Fruit", Price: 1000, TaxRateBP: 1800, Stock: 100, Active: true, CreatedAt: now}
	_ = pr.Create(ctx, p)
	var saved []*domain.Sale
	for _, back := range []int{10, 10, 5, 3, 3, 3, 0} { // sales on days -10, -5, -3 and today
		s, err := domain.NewSale([]domain.Line{{Product: p, Quantity: 2}}, domain.PaymentCard, 0, 0, day(back))
		if err != nil {
			t.Fatal(err)
		}
		if err := sr.Save(ctx, s); err != nil {
			t.Fatal(err)
		}
		saved = append(saved, s)
	}
	// a refund today for a sale made 10 days ago: it counts on the refund date
	old, _ := sr.GetByID(ctx, saved[0].ID)
	rf, err := domain.NewRefund(old, nil, []domain.RefundLine{{SaleItemID: old.Items[0].ID, Quantity: 1}}, "x", true, domain.User{ID: 1, DisplayName: "A"}, day(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := rr.Save(ctx, rf); err != nil {
		t.Fatal(err)
	}

	midnight := func(back int) time.Time {
		d := day(back)
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
	}
	check := func(name string, fromBack, toBack, wantDays, wantSales int) domain.Report {
		t.Helper()
		r, err := rep.Summary(ctx, midnight(fromBack), midnight(toBack))
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Daily) != wantDays || r.SalesCount != wantSales {
			t.Fatalf("%s: %d days, %d sales (want %d, %d)", name, len(r.Daily), r.SalesCount, wantDays, wantSales)
		}
		// FR-74: the daily series adds up to the totals
		var rev, tax domain.Money
		var n int
		for _, d := range r.Daily {
			rev += d.Revenue
			tax += d.Tax
			n += d.Sales
		}
		if rev != r.Revenue || tax != r.Tax || n != r.SalesCount {
			t.Fatalf("%s: daily sums %d/%d/%d != totals %d/%d/%d", name, rev, tax, n, r.Revenue, r.Tax, r.SalesCount)
		}
		return r
	}

	all := check("whole range", 12, 0, 13, 7)
	if all.Refunded != rf.Total || all.RefundCount != 1 {
		t.Fatalf("refund: %+v", all)
	}
	check("last 4 days", 3, 0, 4, 4) // 3 sales at -3 and one today
	check("only today", 0, 0, 1, 1)
	check("empty past", 30, 20, 11, 0)
	check("future", -1, -3, 3, 0)
	one := check("single day with 3 sales", 3, 3, 1, 3)
	if one.Daily[0].Sales != 3 || one.Refunded != 0 {
		t.Fatalf("single day: %+v", one)
	}
	// the refund (today) is outside the -10..-5 window, so those sales are not reduced
	w := check("window before the refund", 10, 5, 6, 3)
	if w.Refunded != 0 || w.Revenue != 3*2360 {
		t.Fatalf("window: %+v", w)
	}
}

func TestBarcodeStorageSearchAndLookup(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:barcode_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pr := sqlite.NewProductRepository(db)
	now := time.Now()
	mk := func(sku, name, barcode string, active bool) *domain.Product {
		return &domain.Product{SKU: sku, Name: name, Barcode: barcode, Category: "G", Price: 100, Stock: 1, Active: active, CreatedAt: now}
	}
	a, b, none1, none2 := mk("A", "Apple", "5901234123457", true), mk("B", "Bread", "036000291452", true), mk("N1", "No code 1", "", true), mk("N2", "No code 2", "", true)
	for _, p := range []*domain.Product{a, b, none1, none2} {
		if err := pr.Create(ctx, p); err != nil {
			t.Fatalf("%s: %v", p.SKU, err)
		}
	}
	// two products without barcode are fine; the same barcode is not
	if err := pr.Create(ctx, mk("DUP", "Dup", "5901234123457", true)); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate barcode: %v", err)
	}
	got, err := pr.GetByBarcodes(ctx, domain.BarcodeVariants("0036000291452"))
	if err != nil || got.SKU != "B" || got.Barcode != "036000291452" {
		t.Fatalf("variant lookup: %+v %v", got, err)
	}
	if _, err := pr.GetByBarcodes(ctx, []string{"NOPE-1234"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("unknown")
	}
	if _, err := pr.GetByBarcodes(ctx, []string{""}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("the empty barcode must never match the products without one")
	}
	if _, err := pr.GetByBarcodes(ctx, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("no candidates")
	}
	if l, _ := pr.List(ctx, application.ProductFilter{Search: "590123"}); len(l) != 1 || l[0].SKU != "A" {
		t.Fatalf("search by barcode: %+v", l)
	}
	// updating keeps the barcode; clearing it frees the code
	a.Barcode = ""
	if err := pr.Update(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := pr.Create(ctx, mk("REUSE", "Reuse", "5901234123457", true)); err != nil {
		t.Fatalf("a cleared barcode can be reused: %v", err)
	}
}

func TestSettingsRepository(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:settings_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := sqlite.NewSettingsRepository(db)
	if _, err := r.Get(ctx); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("empty: %v", err)
	}
	svc := application.NewSettingsService(r)
	if st, _ := svc.Get(ctx); st.Name != "My Store" {
		t.Fatalf("defaults: %+v", st)
	}
	for _, name := range []string{"First", "Second"} { // insert, then update the same row
		if _, err := svc.Update(ctx, domain.StoreSettings{Name: name, Address: "A\nB", Footer: "f"}); err != nil {
			t.Fatal(err)
		}
	}
	if st, _ := svc.Get(ctx); st.Name != "Second" || st.Address != "A\nB" {
		t.Fatalf("saved: %+v", st)
	}
	if _, err := svc.Update(ctx, domain.StoreSettings{}); !errors.Is(err, domain.ErrValidation) {
		t.Fatal("invalid settings must not be saved")
	}
}

func TestMustChangePasswordIsPersisted(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:mustchange_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := sqlite.NewUserRepository(db)
	u := &domain.User{Username: "ana", DisplayName: "Ana", Role: domain.RoleCashier, Active: true, PasswordHash: "h", CreatedAt: time.Now(), MustChangePassword: true}
	if err := r.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetByID(ctx, u.ID); !got.MustChangePassword {
		t.Fatal("stored on create")
	}
	u.MustChangePassword = false
	if err := r.Update(ctx, u); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetByUsername(ctx, "ana"); got.MustChangePassword {
		t.Fatal("cleared on update")
	}
	all, _ := r.List(ctx)
	if len(all) != 1 || all[0].MustChangePassword {
		t.Fatalf("list: %+v", all)
	}
}
