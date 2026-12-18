package domain

import "time"

// DateRange is an inclusive range of calendar days (YYYY-MM-DD). An empty
// bound means unbounded on that side.
type DateRange struct {
	From string
	To   string
}

const dateLayout = "2006-01-02"

// NewDateRange validates the bounds.
func NewDateRange(from, to string) (DateRange, error) {
	var f, t time.Time
	var err error
	if from != "" {
		if f, err = time.Parse(dateLayout, from); err != nil {
			return DateRange{}, invalid("'from' must be a date like 2026-01-31")
		}
	}
	if to != "" {
		if t, err = time.Parse(dateLayout, to); err != nil {
			return DateRange{}, invalid("'to' must be a date like 2026-01-31")
		}
	}
	if from != "" && to != "" && f.After(t) {
		return DateRange{}, invalid("'from' must not be after 'to'")
	}
	return DateRange{From: from, To: to}, nil
}

// Bounds returns the range as comparable date strings; unbounded sides get
// the minimum and maximum possible values.
func (r DateRange) Bounds() (from, to string) {
	from, to = r.From, r.To
	if from == "" {
		from = "0000-01-01"
	}
	if to == "" {
		to = "9999-12-31"
	}
	return from, to
}

// SaleExportLine is a read model: one line of a sale, flattened for export.
type SaleExportLine struct {
	SaleNumber       string
	SaleDate         time.Time
	Cashier          string
	Payment          PaymentMethod
	Status           SaleStatus
	SKU              string
	Product          string
	Quantity         int
	UnitPrice        Money
	Discount         Money
	Net              Money
	TaxRateBP        int
	Tax              Money
	RefundedQuantity int
}

// LineTotal is the net amount plus tax.
func (l SaleExportLine) LineTotal() Money { return l.Net + l.Tax }

// RefundExportLine is a read model: one refunded line, flattened for export.
type RefundExportLine struct {
	RefundNumber string
	RefundDate   time.Time
	SaleNumber   string
	User         string
	Method       PaymentMethod
	SKU          string
	Product      string
	Quantity     int
	Net          Money
	Tax          Money
	Reason       string
	Restocked    bool
}

func (l RefundExportLine) Total() Money { return l.Net + l.Tax }
