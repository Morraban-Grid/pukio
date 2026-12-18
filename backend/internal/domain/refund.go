package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// RefundItem is a snapshot of what was returned for one sale item.
type RefundItem struct {
	SaleItemID int64
	ProductID  int64
	SKU        string
	Name       string
	Quantity   int
	Subtotal   Money // net amount returned, before tax
	Tax        Money
}

// Refund is an immutable record of money returned for a sale. It never
// modifies the original sale.
type Refund struct {
	ID        int64
	Number    string
	SaleID    int64
	Items     []RefundItem
	Subtotal  Money
	Tax       Money
	Total     Money
	Reason    string
	Restock   bool
	Method    PaymentMethod // money goes back through the original payment method
	UserID    int64
	UserName  string
	CreatedAt time.Time
}

// RefundLine asks to refund Quantity units of one sale item.
type RefundLine struct {
	SaleItemID int64
	Quantity   int
}

type refunded struct {
	qty      int
	subtotal Money
	tax      Money
}

// divRound returns round-half-up(a / b) for a >= 0 and b > 0.
func divRound(a, b int64) int64 { return (2*a + b) / (2 * b) }

// NewRefund validates the request against the sale and the refunds already
// made, and computes the amounts.
//
// Amounts per item come from the original sale snapshot, so discounts are
// respected: net = round(item net x qty / sold qty), same for tax. Refunding
// the last remaining units returns exactly what is left, so the sum of all
// refunds of an item equals the original amount to the cent.
func NewRefund(sale Sale, previous []Refund, lines []RefundLine, reason string, restock bool, user User, now time.Time) (*Refund, error) {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n == 0 || n > 200 {
		return nil, invalid("a reason is required (max 200 characters)")
	}
	if len(lines) == 0 {
		return nil, invalid("select at least one item to refund")
	}

	done := map[int64]refunded{}
	for _, r := range previous {
		for _, it := range r.Items {
			d := done[it.SaleItemID]
			d.qty += it.Quantity
			d.subtotal += it.Subtotal
			d.tax += it.Tax
			done[it.SaleItemID] = d
		}
	}

	// Merge duplicated lines and keep the request order.
	want := map[int64]int{}
	var order []int64
	for _, l := range lines {
		if l.Quantity <= 0 {
			return nil, invalid("refund quantity must be greater than zero")
		}
		if _, seen := want[l.SaleItemID]; !seen {
			order = append(order, l.SaleItemID)
		}
		want[l.SaleItemID] += l.Quantity
	}

	rf := &Refund{SaleID: sale.ID, Reason: reason, Restock: restock, Method: sale.Payment,
		UserID: user.ID, UserName: user.DisplayName, CreatedAt: now}
	for _, id := range order {
		var item *SaleItem
		for i := range sale.Items {
			if sale.Items[i].ID == id {
				item = &sale.Items[i]
			}
		}
		if item == nil {
			return nil, invalid("item does not belong to this sale")
		}
		d := done[id]
		remaining := item.Quantity - d.qty
		qty := want[id]
		switch {
		case remaining == 0:
			return nil, ErrNothingToRefund
		case qty > remaining:
			return nil, invalid("cannot refund " + itoa(qty) + " units of " + item.Name + ": only " + itoa(remaining) + " left")
		}
		remSub, remTax := item.Subtotal-d.subtotal, item.Tax-d.tax
		sub := Money(divRound(int64(item.Subtotal)*int64(qty), int64(item.Quantity)))
		tax := Money(divRound(int64(item.Tax)*int64(qty), int64(item.Quantity)))
		if qty == remaining || sub > remSub {
			sub = remSub
		}
		if qty == remaining || tax > remTax {
			tax = remTax
		}
		rf.Items = append(rf.Items, RefundItem{SaleItemID: id, ProductID: item.ProductID, SKU: item.SKU,
			Name: item.Name, Quantity: qty, Subtotal: sub, Tax: tax})
		rf.Subtotal += sub
		rf.Tax += tax
	}
	rf.Total = rf.Subtotal + rf.Tax
	return rf, nil
}
