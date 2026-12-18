package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

func refundSetup(t *testing.T) (*application.RefundService, *application.SaleService, *memProducts, *memRefunds, domain.Sale) {
	t.Helper()
	sales, pr, sr := setup()
	rr := &memRefunds{}
	sales = application.NewSaleService(pr, sr, rr, snapshotTx{pr}, fixedClock{})
	sale, err := sales.Checkout(context.Background(), application.CheckoutCommand{
		Items: []application.CheckoutItem{{ProductID: 1, Quantity: 3}}, Payment: domain.PaymentCard,
		Cashier: domain.User{ID: 9, DisplayName: "Cathy"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return application.NewRefundService(pr, sr, rr, snapshotTx{pr}, fixedClock{}), sales, pr, rr, sale
}

var refundUser = domain.User{ID: 1, DisplayName: "Admin", Role: domain.RoleAdmin}

func TestRefundRestocksAndUpdatesStatus(t *testing.T) {
	svc, sales, pr, _, sale := refundSetup(t)
	ctx := context.Background()
	if sale.CashierName != "Cathy" || pr.m[1].Stock != 2 {
		t.Fatalf("setup: %+v stock %d", sale, pr.m[1].Stock)
	}
	rf, err := svc.Refund(ctx, application.RefundCommand{SaleID: sale.ID, Reason: "damaged", Restock: true, User: refundUser,
		Lines: []domain.RefundLine{{SaleItemID: sale.Items[0].ID, Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	if rf.Total == 0 || pr.m[1].Stock != 3 {
		t.Fatalf("restock: refund %+v stock %d", rf, pr.m[1].Stock)
	}
	got, _ := sales.Get(ctx, sale.ID)
	if got.Status() != domain.SalePartiallyRefunded || len(got.Refunds) != 1 {
		t.Fatalf("status %s", got.Status())
	}
	if _, err := svc.Refund(ctx, application.RefundCommand{SaleID: sale.ID, Reason: "rest", Restock: false, User: refundUser,
		Lines: []domain.RefundLine{{SaleItemID: sale.Items[0].ID, Quantity: 2}}}); err != nil {
		t.Fatal(err)
	}
	if pr.m[1].Stock != 3 {
		t.Fatal("restock=false must not touch stock")
	}
	got, _ = sales.Get(ctx, sale.ID)
	if got.Status() != domain.SaleRefunded {
		t.Fatalf("status %s", got.Status())
	}
	// everything refunded: total refunded equals the sale total
	var sum domain.Money
	for _, r := range got.Refunds {
		sum += r.Total
	}
	if sum != got.Total {
		t.Fatalf("refunds %d != sale %d", sum, got.Total)
	}
}

func TestRefundErrorsLeaveNoTrace(t *testing.T) {
	svc, _, pr, rr, sale := refundSetup(t)
	ctx := context.Background()
	_, err := svc.Refund(ctx, application.RefundCommand{SaleID: sale.ID, Reason: "x", Restock: true, User: refundUser,
		Lines: []domain.RefundLine{{SaleItemID: sale.Items[0].ID, Quantity: 99}}})
	if !errors.Is(err, domain.ErrValidation) || len(rr.list) != 0 || pr.m[1].Stock != 2 {
		t.Fatalf("over-refund: %v refunds=%d stock=%d", err, len(rr.list), pr.m[1].Stock)
	}
	if _, err := svc.Refund(ctx, application.RefundCommand{SaleID: 999, Reason: "x", User: refundUser,
		Lines: []domain.RefundLine{{SaleItemID: 1, Quantity: 1}}}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown sale: %v", err)
	}
}
