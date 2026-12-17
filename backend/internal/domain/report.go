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
	Revenue     Money // total including tax
	Subtotal    Money
	Tax         Money
	Discount    Money
	SalesCount  int
	AvgTicket   Money
	Daily       []DailyTotal
	TopProducts []TopProduct
	LowStock    []Product
}
