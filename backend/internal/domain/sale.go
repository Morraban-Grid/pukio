package domain

import "time"

type PaymentMethod string

const (
	PaymentCash     PaymentMethod = "cash"
	PaymentCard     PaymentMethod = "card"
	PaymentTransfer PaymentMethod = "transfer"
)

func (m PaymentMethod) Valid() bool {
	return m == PaymentCash || m == PaymentCard || m == PaymentTransfer
}

// SaleItem is an immutable snapshot of a product at the moment of the sale.
type SaleItem struct {
	ID        int64
	ProductID int64
	SKU       string
	Name      string
	UnitPrice Money
	Quantity  int
	TaxRateBP int
	Discount  Money
	Subtotal  Money // net amount after discount, before tax
	Tax       Money
}

// Sale is the aggregate that represents a completed checkout.
type Sale struct {
	ID        int64
	Number    string
	Items     []SaleItem
	Subtotal  Money // sum of net line amounts
	Discount  Money // total discount granted
	Tax       Money
	Total     Money
	Payment   PaymentMethod
	Tendered  Money
	Change    Money
	CreatedAt time.Time

	CashierID   int64
	CashierName string
	Refunds     []Refund // loaded on demand; a refund never modifies the sale
}

// SaleStatus is derived from the refunded quantities, never stored.
type SaleStatus string

const (
	SaleCompleted         SaleStatus = "completed"
	SalePartiallyRefunded SaleStatus = "partially_refunded"
	SaleRefunded          SaleStatus = "refunded"
)

// Status derives the sale status from its refunds.
func (s Sale) Status() SaleStatus {
	sold, refunded := 0, 0
	for _, it := range s.Items {
		sold += it.Quantity
	}
	for _, r := range s.Refunds {
		for _, it := range r.Items {
			refunded += it.Quantity
		}
	}
	return StatusFromCounts(sold, refunded)
}

// StatusFromCounts derives a sale status from sold and refunded units.
func StatusFromCounts(sold, refunded int) SaleStatus {
	switch {
	case refunded <= 0:
		return SaleCompleted
	case refunded >= sold:
		return SaleRefunded
	default:
		return SalePartiallyRefunded
	}
}

// Line is a requested purchase of a product.
type Line struct {
	Product  *Product
	Quantity int
}

// NewSale builds a sale: it validates the lines, removes the stock from the
// given products, and computes discounts, taxes and totals.
//
// Calculation rules (per line):
//
//	gross    = unit price * quantity
//	discount = gross * discount%      (rounded half up)
//	net      = gross - discount
//	tax      = net * product tax rate (rounded half up)
func NewSale(lines []Line, payment PaymentMethod, discountBP int, tendered Money, now time.Time) (*Sale, error) {
	if len(lines) == 0 {
		return nil, invalid("a sale needs at least one item")
	}
	if !payment.Valid() {
		return nil, invalid("unsupported payment method")
	}
	if discountBP < 0 || discountBP > BasisPointsScale {
		return nil, invalid("discount must be between 0% and 100%")
	}

	s := &Sale{Payment: payment, CreatedAt: now}
	for _, l := range lines {
		if l.Quantity <= 0 {
			return nil, invalid("quantity must be greater than zero")
		}
		p := l.Product
		if err := p.Remove(l.Quantity); err != nil {
			if err == ErrInsufficientStock {
				return nil, &stockError{sku: p.SKU, name: p.Name, available: p.Stock}
			}
			return nil, err
		}
		gross := p.Price * Money(l.Quantity)
		disc := gross.Percent(discountBP)
		net := gross - disc
		tax := net.Percent(p.TaxRateBP)
		s.Items = append(s.Items, SaleItem{
			ProductID: p.ID, SKU: p.SKU, Name: p.Name, UnitPrice: p.Price,
			Quantity: l.Quantity, TaxRateBP: p.TaxRateBP,
			Discount: disc, Subtotal: net, Tax: tax,
		})
		s.Discount += disc
		s.Subtotal += net
		s.Tax += tax
	}
	s.Total = s.Subtotal + s.Tax

	if payment == PaymentCash {
		if tendered < s.Total {
			return nil, invalid("cash tendered is lower than the total")
		}
		s.Tendered, s.Change = tendered, tendered-s.Total
	} else {
		s.Tendered = s.Total
	}
	return s, nil
}

type stockError struct {
	sku, name string
	available int
}

func (e *stockError) Error() string {
	return "insufficient stock for " + e.sku + " (" + e.name + "): " + itoa(e.available) + " available"
}
func (e *stockError) Unwrap() error { return ErrInsufficientStock }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
