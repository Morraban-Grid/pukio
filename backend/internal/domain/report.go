package domain

// DailyTotal aggregates the sales of a single day.
type DailyTotal struct {
	Date    string // YYYY-MM-DD
	Revenue Money
	Tax     Money
	Sales   int
}

// TopProduct ranks products by units sold.
type TopProduct struct {
	SKU     string
	Name    string
	Units   int
	Revenue Money
}

// PeriodSummary holds the KPIs of a period, used to compare it with another.
type PeriodSummary struct {
	From        string
	To          string
	Days        int
	Revenue     Money
	Subtotal    Money
	Tax         Money
	Discount    Money
	Refunded    Money
	RefundCount int
	SalesCount  int
	AvgTicket   Money
	Daily       []DailyTotal
}

// Report is a read model with the key sales indicators of a period.
type Report struct {
	From        string // effective range, YYYY-MM-DD inclusive
	To          string
	Days        int
	Revenue     Money // net of refunds, including tax
	Subtotal    Money // net of refunds
	Tax         Money // net of refunds
	Discount    Money
	Refunded    Money // total amount refunded in the period
	RefundCount int
	SalesCount  int
	AvgTicket   Money
	Daily       []DailyTotal
	TopProducts []TopProduct
	LowStock    []Product
	// Previous is set only when a comparison was requested.
	Previous *PeriodSummary
}
