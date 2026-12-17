// Package httpapi is the inbound HTTP adapter exposing the use cases as a JSON API.
package httpapi

import (
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type productDTO struct {
	ID        int64     `json:"id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Price     int64     `json:"price"`
	TaxRateBP int       `json:"taxRateBp"`
	Stock     int       `json:"stock"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
}

func (d productDTO) toDomain() domain.Product {
	return domain.Product{ID: d.ID, SKU: d.SKU, Name: d.Name, Category: d.Category,
		Price: domain.Money(d.Price), TaxRateBP: d.TaxRateBP, Stock: d.Stock, Active: true}
}

func toProductDTO(p domain.Product) productDTO {
	return productDTO{p.ID, p.SKU, p.Name, p.Category, int64(p.Price), p.TaxRateBP, p.Stock, p.Active, p.CreatedAt}
}

func toProductDTOs(ps []domain.Product) []productDTO {
	out := make([]productDTO, 0, len(ps))
	for _, p := range ps {
		out = append(out, toProductDTO(p))
	}
	return out
}

type checkoutItemDTO struct {
	ProductID int64 `json:"productId"`
	Quantity  int   `json:"quantity"`
}

type checkoutDTO struct {
	Items      []checkoutItemDTO `json:"items"`
	Payment    string            `json:"payment"`
	DiscountBP int               `json:"discountBp"`
	Tendered   int64             `json:"tendered"`
}

type saleItemDTO struct {
	ProductID int64  `json:"productId"`
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	UnitPrice int64  `json:"unitPrice"`
	Quantity  int    `json:"quantity"`
	TaxRateBP int    `json:"taxRateBp"`
	Discount  int64  `json:"discount"`
	Subtotal  int64  `json:"subtotal"`
	Tax       int64  `json:"tax"`
}

type saleDTO struct {
	ID        int64         `json:"id"`
	Number    string        `json:"number"`
	Items     []saleItemDTO `json:"items"`
	Subtotal  int64         `json:"subtotal"`
	Discount  int64         `json:"discount"`
	Tax       int64         `json:"tax"`
	Total     int64         `json:"total"`
	Payment   string        `json:"payment"`
	Tendered  int64         `json:"tendered"`
	Change    int64         `json:"change"`
	CreatedAt time.Time     `json:"createdAt"`
}

func toSaleDTO(s domain.Sale) saleDTO {
	items := make([]saleItemDTO, 0, len(s.Items))
	for _, i := range s.Items {
		items = append(items, saleItemDTO{i.ProductID, i.SKU, i.Name, int64(i.UnitPrice), i.Quantity,
			i.TaxRateBP, int64(i.Discount), int64(i.Subtotal), int64(i.Tax)})
	}
	return saleDTO{s.ID, s.Number, items, int64(s.Subtotal), int64(s.Discount), int64(s.Tax),
		int64(s.Total), string(s.Payment), int64(s.Tendered), int64(s.Change), s.CreatedAt}
}

type dailyDTO struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
	Tax     int64  `json:"tax"`
	Sales   int    `json:"sales"`
}

type topProductDTO struct {
	SKU     string `json:"sku"`
	Name    string `json:"name"`
	Units   int    `json:"units"`
	Revenue int64  `json:"revenue"`
}

type reportDTO struct {
	Revenue     int64           `json:"revenue"`
	Subtotal    int64           `json:"subtotal"`
	Tax         int64           `json:"tax"`
	Discount    int64           `json:"discount"`
	SalesCount  int             `json:"salesCount"`
	AvgTicket   int64           `json:"avgTicket"`
	Daily       []dailyDTO      `json:"daily"`
	TopProducts []topProductDTO `json:"topProducts"`
	LowStock    []productDTO    `json:"lowStock"`
}

func toReportDTO(r domain.Report) reportDTO {
	out := reportDTO{Revenue: int64(r.Revenue), Subtotal: int64(r.Subtotal), Tax: int64(r.Tax),
		Discount: int64(r.Discount), SalesCount: r.SalesCount, AvgTicket: int64(r.AvgTicket),
		Daily: []dailyDTO{}, TopProducts: []topProductDTO{}, LowStock: toProductDTOs(r.LowStock)}
	for _, d := range r.Daily {
		out.Daily = append(out.Daily, dailyDTO{d.Date, int64(d.Revenue), int64(d.Tax), d.Sales})
	}
	for _, p := range r.TopProducts {
		out.TopProducts = append(out.TopProducts, topProductDTO{p.SKU, p.Name, p.Units, int64(p.Revenue)})
	}
	return out
}
