package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC) }

type memProducts struct{ m map[int64]domain.Product }

func (r *memProducts) Create(_ context.Context, p *domain.Product) error { r.m[p.ID] = *p; return nil }
func (r *memProducts) Update(_ context.Context, p *domain.Product) error { r.m[p.ID] = *p; return nil }
func (r *memProducts) GetByID(_ context.Context, id int64) (domain.Product, error) {
	p, ok := r.m[id]
	if !ok {
		return p, domain.ErrNotFound
	}
	return p, nil
}
func (r *memProducts) GetByBarcodes(_ context.Context, codes []string) (domain.Product, error) {
	for _, p := range r.m {
		for _, c := range codes {
			if p.Barcode != "" && p.Barcode == c {
				return p, nil
			}
		}
	}
	return domain.Product{}, domain.ErrNotFound
}
func (r *memProducts) List(context.Context, application.ProductFilter) ([]domain.Product, error) {
	return nil, nil
}

type memSales struct{ saved []domain.Sale }

func (r *memSales) Save(_ context.Context, s *domain.Sale) error {
	s.ID = int64(len(r.saved) + 1)
	for i := range s.Items {
		s.Items[i].ID = int64(i + 1)
	}
	r.saved = append(r.saved, *s)
	return nil
}
func (r *memSales) GetByID(_ context.Context, id int64) (domain.Sale, error) {
	for _, s := range r.saved {
		if s.ID == id {
			return s, nil
		}
	}
	return domain.Sale{}, domain.ErrNotFound
}
func (r *memSales) List(context.Context, int) ([]domain.Sale, error) { return nil, nil }

// snapshotTx emulates a transaction by restoring the product map on error.
type snapshotTx struct{ products *memProducts }

func (t snapshotTx) Do(ctx context.Context, fn func(context.Context) error) error {
	backup := map[int64]domain.Product{}
	for k, v := range t.products.m {
		backup[k] = v
	}
	if err := fn(ctx); err != nil {
		t.products.m = backup
		return err
	}
	return nil
}

func setup() (*application.SaleService, *memProducts, *memSales) {
	pr := &memProducts{m: map[int64]domain.Product{
		1: {ID: 1, SKU: "A", Name: "A", Price: 1000, TaxRateBP: 1800, Stock: 5, Active: true},
		2: {ID: 2, SKU: "B", Name: "B", Price: 500, Stock: 1, Active: true},
	}}
	sr := &memSales{}
	return application.NewSaleService(pr, sr, &memRefunds{}, snapshotTx{pr}, fixedClock{}), pr, sr
}

func TestCheckoutMergesDuplicateLinesBeforeCheckingStock(t *testing.T) {
	svc, pr, _ := setup()
	// 3 + 3 = 6 > 5 in stock: must fail even though each line alone would pass.
	_, err := svc.Checkout(context.Background(), application.CheckoutCommand{
		Items:   []application.CheckoutItem{{ProductID: 1, Quantity: 3}, {ProductID: 1, Quantity: 3}},
		Payment: domain.PaymentCard,
	})
	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("expected insufficient stock, got %v", err)
	}
	if pr.m[1].Stock != 5 {
		t.Fatal("stock must be unchanged")
	}
}

func TestCheckoutRollsBackWhenAnyLineFails(t *testing.T) {
	svc, pr, sr := setup()
	_, err := svc.Checkout(context.Background(), application.CheckoutCommand{
		Items:   []application.CheckoutItem{{ProductID: 1, Quantity: 2}, {ProductID: 2, Quantity: 2}},
		Payment: domain.PaymentCard,
	})
	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("got %v", err)
	}
	if pr.m[1].Stock != 5 || len(sr.saved) != 0 {
		t.Fatal("nothing must be persisted")
	}
}

func TestCheckoutSuccessUpdatesStockAndSavesSale(t *testing.T) {
	svc, pr, sr := setup()
	sale, err := svc.Checkout(context.Background(), application.CheckoutCommand{
		Items:   []application.CheckoutItem{{ProductID: 1, Quantity: 2}},
		Payment: domain.PaymentCash, Tendered: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sale.Total != 2360 || sale.Change != 2640 || pr.m[1].Stock != 3 || len(sr.saved) != 1 {
		t.Fatalf("unexpected: %+v stock=%d", sale, pr.m[1].Stock)
	}
}

func TestCheckoutUnknownProduct(t *testing.T) {
	svc, _, _ := setup()
	_, err := svc.Checkout(context.Background(), application.CheckoutCommand{
		Items: []application.CheckoutItem{{ProductID: 99, Quantity: 1}}, Payment: domain.PaymentCard,
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}
