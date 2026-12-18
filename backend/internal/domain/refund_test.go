package domain

import (
	"errors"
	"testing"
	"time"
)

var admin = User{ID: 1, Username: "admin", DisplayName: "Admin", Role: RoleAdmin, Active: true}

func saleWithItem(qty int, net, tax Money) Sale {
	return Sale{ID: 7, Payment: PaymentCard, Items: []SaleItem{{ID: 10, ProductID: 1, SKU: "A", Name: "A", Quantity: qty, Subtotal: net, Tax: tax}}}
}

func refund(t *testing.T, s Sale, prev []Refund, qty int) *Refund {
	t.Helper()
	r, err := NewRefund(s, prev, []RefundLine{{SaleItemID: 10, Quantity: qty}}, "damaged", true, admin, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Spec 6.2: 2 units, net 1800, tax 324.
func TestRefundWorkedExample(t *testing.T) {
	s := saleWithItem(2, 1800, 324)
	r1 := refund(t, s, nil, 1)
	if r1.Subtotal != 900 || r1.Tax != 162 || r1.Total != 1062 {
		t.Fatalf("first: %+v", r1)
	}
	r2 := refund(t, s, []Refund{*r1}, 1)
	if r2.Subtotal != 900 || r2.Tax != 162 {
		t.Fatalf("second: %+v", r2)
	}
}

// Spec 6.2: refunding 1+1+1 of a 3-unit item must add up exactly.
func TestRefundRemainderMakesPartsSumToOriginal(t *testing.T) {
	s := saleWithItem(3, 1000, 180)
	var prev []Refund
	var sub, tax Money
	for i := 0; i < 3; i++ {
		r := refund(t, s, prev, 1)
		prev = append(prev, *r)
		sub += r.Subtotal
		tax += r.Tax
	}
	if sub != 1000 || tax != 180 {
		t.Fatalf("sum = %d / %d", sub, tax)
	}
	if prev[2].Subtotal != 334 {
		t.Fatalf("last unit must absorb the rounding: %d", prev[2].Subtotal)
	}
}

func TestRefundNeverExceedsRemaining(t *testing.T) {
	s := saleWithItem(3, 1000, 0)
	r1 := refund(t, s, nil, 2) // round(2000/3) = 667
	r2 := refund(t, s, []Refund{*r1}, 1)
	if r1.Subtotal+r2.Subtotal != 1000 {
		t.Fatalf("%d + %d", r1.Subtotal, r2.Subtotal)
	}
}

func TestRefundLimitsAndValidation(t *testing.T) {
	s := saleWithItem(2, 1000, 0)
	now := time.Now()
	lines := func(q int) []RefundLine { return []RefundLine{{10, q}} }

	if _, err := NewRefund(s, nil, lines(3), "x", true, admin, now); !errors.Is(err, ErrValidation) {
		t.Fatalf("over limit: %v", err)
	}
	if _, err := NewRefund(s, nil, lines(0), "x", true, admin, now); !errors.Is(err, ErrValidation) {
		t.Fatal("zero quantity")
	}
	if _, err := NewRefund(s, nil, lines(1), "  ", true, admin, now); !errors.Is(err, ErrValidation) {
		t.Fatal("reason required")
	}
	if _, err := NewRefund(s, nil, []RefundLine{{99, 1}}, "x", true, admin, now); !errors.Is(err, ErrValidation) {
		t.Fatal("foreign item")
	}
	if _, err := NewRefund(s, nil, nil, "x", true, admin, now); !errors.Is(err, ErrValidation) {
		t.Fatal("no lines")
	}
	full := refund(t, s, nil, 2)
	if _, err := NewRefund(s, []Refund{*full}, lines(1), "x", true, admin, now); !errors.Is(err, ErrNothingToRefund) || !errors.Is(err, ErrConflict) {
		t.Fatalf("nothing to refund: %v", err)
	}
	// duplicated lines are merged before checking the limit
	if _, err := NewRefund(s, nil, []RefundLine{{10, 2}, {10, 1}}, "x", true, admin, now); !errors.Is(err, ErrValidation) {
		t.Fatal("merged duplicates must be checked together")
	}
}

func TestRefundRespectsDiscountedSnapshotAndMethod(t *testing.T) {
	s, err := NewSale([]Line{{Product: &Product{ID: 1, SKU: "A", Name: "A", Price: 1000, TaxRateBP: 1800, Stock: 5, Active: true}, Quantity: 2}},
		PaymentTransfer, 1000, 0, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	s.ID, s.Items[0].ID = 7, 10
	r := refund(t, *s, nil, 2)
	if r.Total != s.Total || r.Method != PaymentTransfer {
		t.Fatalf("full refund must equal sale total: %d vs %d (%s)", r.Total, s.Total, r.Method)
	}
}

func TestSaleStatus(t *testing.T) {
	s := saleWithItem(2, 1000, 0)
	if s.Status() != SaleCompleted {
		t.Fatal("completed")
	}
	r1 := refund(t, s, nil, 1)
	s.Refunds = []Refund{*r1}
	if s.Status() != SalePartiallyRefunded {
		t.Fatal("partial")
	}
	r2 := refund(t, s, s.Refunds, 1)
	s.Refunds = append(s.Refunds, *r2)
	if s.Status() != SaleRefunded {
		t.Fatal("refunded")
	}
}

func TestUserValidation(t *testing.T) {
	u := User{Username: "  Maria.L ", DisplayName: " Maria ", Role: RoleCashier}
	if err := u.Validate(); err != nil || u.Username != "maria.l" || u.DisplayName != "Maria" {
		t.Fatalf("%v %+v", err, u)
	}
	for _, bad := range []User{
		{Username: "ab", DisplayName: "x", Role: RoleAdmin},
		{Username: "has space", DisplayName: "x", Role: RoleAdmin},
		{Username: "okname", DisplayName: " ", Role: RoleAdmin},
		{Username: "okname", DisplayName: "x", Role: "root"},
	} {
		if !errors.Is(bad.Validate(), ErrValidation) {
			t.Fatalf("should be invalid: %+v", bad)
		}
	}
	if ValidatePassword("short") == nil || ValidatePassword("long-enough") != nil {
		t.Fatal("password policy")
	}
}
