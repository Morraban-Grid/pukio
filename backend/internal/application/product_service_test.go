package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

func productSvc() (*application.ProductService, *memProducts) {
	pr := &memProducts{m: map[int64]domain.Product{}}
	return application.NewProductService(&autoIDProducts{memProducts: pr}, fixedClock{}), pr
}

// autoIDProducts assigns ids on Create, like the database does.
type autoIDProducts struct{ *memProducts }

func (r *autoIDProducts) Create(ctx context.Context, p *domain.Product) error {
	p.ID = int64(len(r.m) + 1)
	return r.memProducts.Create(ctx, p)
}

func TestBarcodeUniquenessAcrossEquivalentForms(t *testing.T) {
	svc, _ := productSvc()
	ctx := context.Background()
	mk := func(sku, barcode string) domain.Product {
		return domain.Product{SKU: sku, Name: sku, Barcode: barcode, Price: 100, Stock: 1}
	}
	first, err := svc.Create(ctx, mk("A", "036000291452")) // UPC-A
	if err != nil {
		t.Fatal(err)
	}
	// the same GTIN as EAN-13 (leading zero) is a conflict
	if _, err := svc.Create(ctx, mk("B", "0036000291452")); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("equivalent form must conflict: %v", err)
	}
	if _, err := svc.Create(ctx, mk("B", "036000291452")); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("exact duplicate must conflict: %v", err)
	}
	// products without barcode never conflict, a different code is fine
	for i, bc := range []string{"", "", "5901234123457"} {
		if _, err := svc.Create(ctx, mk("C"+string(rune('0'+i)), bc)); err != nil {
			t.Fatalf("%q: %v", bc, err)
		}
	}
	// editing a product with its own barcode is fine; stealing another's is not
	first.Name = "Renamed"
	if _, err := svc.Update(ctx, first); err != nil {
		t.Fatalf("own barcode: %v", err)
	}
	first.Barcode = "5901234123457"
	if _, err := svc.Update(ctx, first); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stealing a barcode: %v", err)
	}
	if _, err := svc.Create(ctx, mk("D", "5901234123458")); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("invalid check digit: %v", err)
	}
}

func TestGetByBarcode(t *testing.T) {
	svc, _ := productSvc()
	ctx := context.Background()
	p, _ := svc.Create(ctx, domain.Product{SKU: "A", Name: "Apple", Barcode: "5901234123457", Price: 100, Stock: 3})
	for _, code := range []string{"5901234123457", " 5901234123457\n"} {
		got, err := svc.GetByBarcode(ctx, code)
		if err != nil || got.ID != p.ID {
			t.Fatalf("%q: %v", code, err)
		}
	}
	upc, _ := svc.Create(ctx, domain.Product{SKU: "U", Name: "Upc", Barcode: "036000291452", Price: 100, Stock: 3})
	if got, err := svc.GetByBarcode(ctx, "0036000291452"); err != nil || got.ID != upc.ID {
		t.Fatalf("UPC-A product must be found by its EAN-13 form: %v", err)
	}
	for _, code := range []string{"", "   ", "0000000000000", "x", "THIS-CODE-IS-WAY-TOO-LONG-TO-BE-A-REAL-BARCODE"} {
		if _, err := svc.GetByBarcode(ctx, code); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%q should be not found, got %v", code, err)
		}
	}
	if err := svc.Deactivate(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetByBarcode(ctx, "5901234123457"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("inactive products must not be found by scanning")
	}
}
