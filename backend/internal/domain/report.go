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
}
