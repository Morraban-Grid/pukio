package domain

import (
	"errors"
	"testing"
	"time"
)

func prod(price Money, taxBP, stock int) *Product {
	return &Product{ID: 1, SKU: "A", Name: "A", Price: price, TaxRateBP: taxBP, Stock: stock, Active: true}
}

func TestNewSaleComputesTaxDiscountAndChange(t *testing.T) {
	p1, p2 := prod(1000, 1800, 10), prod(333, 0, 10)
	s, err := NewSale([]Line{{p1, 2}, {p2, 3}}, PaymentCash, 1000, 5000, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// line1: gross 2000, disc 200, net 1800, tax 324 ; line2: gross 999, disc 100 (99.9), net 899, tax 0
	if s.Discount != 300 || s.Subtotal != 2699 || s.Tax != 324 || s.Total != 3023 {
		t.Fatalf("unexpected totals: %+v", s)
	}
	if s.Change != 1977 {
		t.Fatalf("change = %d", s.Change)
	}
	if p1.Stock != 8 || p2.Stock != 7 {
		t.Fatal("stock not decremented")
	}
}

func TestNewSaleRejections(t *testing.T) {
	now := time.Now()
	if _, err := NewSale(nil, PaymentCard, 0, 0, now); !errors.Is(err, ErrValidation) {
		t.Fatal("empty sale must be invalid")
	}
	if _, err := NewSale([]Line{{prod(100, 0, 1), 2}}, PaymentCard, 0, 0, now); !errors.Is(err, ErrInsufficientStock) {
		t.Fatal("expected insufficient stock")
	}
	if _, err := NewSale([]Line{{prod(100, 0, 5), 1}}, PaymentCash, 0, 50, now); !errors.Is(err, ErrValidation) {
		t.Fatal("expected cash validation error")
	}
	if _, err := NewSale([]Line{{prod(100, 0, 5), 1}}, "bitcoin", 0, 0, now); !errors.Is(err, ErrValidation) {
		t.Fatal("expected payment validation error")
	}
}

func TestMoneyPercentRoundsHalfUp(t *testing.T) {
	if got := Money(5).Percent(1000); got != 1 { // 0.5 -> 1
		t.Fatalf("got %d", got)
	}
	if got := Money(1050).Percent(1800); got != 189 {
		t.Fatalf("got %d", got)
	}
}

func TestProductValidate(t *testing.T) {
	p := Product{SKU: " abc ", Name: " X ", Price: 1}
	if err := p.Validate(); err != nil || p.SKU != "ABC" || p.Category != "General" {
		t.Fatalf("%v %+v", err, p)
	}
	bad := Product{SKU: "a", Name: "b", Price: -1}
	if !errors.Is(bad.Validate(), ErrValidation) {
		t.Fatal("negative price must fail")
	}
}
