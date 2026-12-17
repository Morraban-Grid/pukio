package sqlite_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/sqlite"
	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

func TestRepositories(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:repo_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pr, sr, rr := sqlite.NewProductRepository(db), sqlite.NewSaleRepository(db), sqlite.NewReportRepository(db)
	now := time.Now()

	a := &domain.Product{SKU: "A", Name: "Apple", Category: "Fruit", Price: 100, Stock: 5, Active: true, CreatedAt: now}
	b := &domain.Product{SKU: "B", Name: "Bread", Category: "Bakery", Price: 200, TaxRateBP: 1800, Stock: 3, Active: true, CreatedAt: now}
	for _, p := range []*domain.Product{a, b} {
		if err := pr.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := pr.Create(ctx, &domain.Product{SKU: "A", Name: "Dup", Active: true, CreatedAt: now}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}

	list, _ := pr.List(ctx, application.ProductFilter{Search: "brea"})
	if len(list) != 1 || list[0].SKU != "B" {
		t.Fatalf("search: %+v", list)
	}
	if list, _ = pr.List(ctx, application.ProductFilter{Category: "Fruit"}); len(list) != 1 {
		t.Fatal("category filter")
	}
	a.Active = false
	_ = pr.Update(ctx, a)
	if list, _ = pr.List(ctx, application.ProductFilter{}); len(list) != 1 {
		t.Fatal("inactive products must be hidden")
	}
	if _, err := pr.GetByID(ctx, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("expected not found")
	}

	sale, err := domain.NewSale([]domain.Line{{Product: b, Quantity: 2}}, domain.PaymentCard, 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := sr.Save(ctx, sale); err != nil {
		t.Fatal(err)
	}
	if want := "S-" + now.Format("20060102") + "-00001"; sale.Number != want {
		t.Fatalf("number %q != %q", sale.Number, want)
	}
	got, err := sr.GetByID(ctx, sale.ID)
	if err != nil || len(got.Items) != 1 || got.Total != sale.Total || got.Items[0].Name != "Bread" {
		t.Fatalf("round trip: %+v %v", got, err)
	}

	rep, err := rr.Summary(ctx, now.AddDate(0, 0, -2), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Daily) != 3 || rep.SalesCount != 1 || rep.Revenue != sale.Total || rep.Daily[2].Sales != 1 || rep.Daily[0].Sales != 0 {
		t.Fatalf("report: %+v", rep)
	}
	if len(rep.TopProducts) != 1 || rep.TopProducts[0].Units != 2 {
		t.Fatalf("top: %+v", rep.TopProducts)
	}
}
