// Package httpapi is the inbound HTTP adapter exposing the use cases as a JSON API.
package httpapi

import (
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type productDTO struct {
	ID        int64     `json:"id"`
	SKU       string    `json:"sku"`
	Barcode   string    `json:"barcode"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Price     int64     `json:"price"`
	TaxRateBP int       `json:"taxRateBp"`
	Stock     int       `json:"stock"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
}

func (d productDTO) toDomain() domain.Product {
	return domain.Product{ID: d.ID, SKU: d.SKU, Barcode: d.Barcode, Name: d.Name, Category: d.Category,
		Price: domain.Money(d.Price), TaxRateBP: d.TaxRateBP, Stock: d.Stock, Active: true}
}

func toProductDTO(p domain.Product) productDTO {
	return productDTO{p.ID, p.SKU, p.Barcode, p.Name, p.Category, int64(p.Price), p.TaxRateBP, p.Stock, p.Active, p.CreatedAt}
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
	ID        int64  `json:"id"`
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

	Status      string      `json:"status"`
	CashierName string      `json:"cashierName"`
	Refunds     []refundDTO `json:"refunds"`
}

func toSaleDTO(s domain.Sale) saleDTO {
	items := make([]saleItemDTO, 0, len(s.Items))
	for _, i := range s.Items {
		items = append(items, saleItemDTO{i.ID, i.ProductID, i.SKU, i.Name, int64(i.UnitPrice), i.Quantity,
			i.TaxRateBP, int64(i.Discount), int64(i.Subtotal), int64(i.Tax)})
	}
	refunds := make([]refundDTO, 0, len(s.Refunds))
	for _, r := range s.Refunds {
		refunds = append(refunds, toRefundDTO(r))
	}
	return saleDTO{s.ID, s.Number, items, int64(s.Subtotal), int64(s.Discount), int64(s.Tax),
		int64(s.Total), string(s.Payment), int64(s.Tendered), int64(s.Change), s.CreatedAt,
		string(s.Status()), s.CashierName, refunds}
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
	From        string          `json:"from"`
	To          string          `json:"to"`
	Days        int             `json:"days"`
	Revenue     int64           `json:"revenue"`
	Subtotal    int64           `json:"subtotal"`
	Tax         int64           `json:"tax"`
	Discount    int64           `json:"discount"`
	Refunded    int64           `json:"refunded"`
	RefundCount int             `json:"refundCount"`
	SalesCount  int             `json:"salesCount"`
	AvgTicket   int64           `json:"avgTicket"`
	Daily       []dailyDTO      `json:"daily"`
	TopProducts []topProductDTO `json:"topProducts"`
	LowStock    []productDTO    `json:"lowStock"`
	Previous    *periodDTO      `json:"previous"`
}

type periodDTO struct {
	From        string     `json:"from"`
	To          string     `json:"to"`
	Days        int        `json:"days"`
	Revenue     int64      `json:"revenue"`
	Subtotal    int64      `json:"subtotal"`
	Tax         int64      `json:"tax"`
	Discount    int64      `json:"discount"`
	Refunded    int64      `json:"refunded"`
	RefundCount int        `json:"refundCount"`
	SalesCount  int        `json:"salesCount"`
	AvgTicket   int64      `json:"avgTicket"`
	Daily       []dailyDTO `json:"daily"`
}

func toReportDTO(r domain.Report) reportDTO {
	out := reportDTO{From: r.From, To: r.To, Days: r.Days, Revenue: int64(r.Revenue), Subtotal: int64(r.Subtotal), Tax: int64(r.Tax),
		Discount: int64(r.Discount), Refunded: int64(r.Refunded), RefundCount: r.RefundCount, SalesCount: r.SalesCount, AvgTicket: int64(r.AvgTicket),
		Daily: []dailyDTO{}, TopProducts: []topProductDTO{}, LowStock: toProductDTOs(r.LowStock)}
	for _, d := range r.Daily {
		out.Daily = append(out.Daily, dailyDTO{d.Date, int64(d.Revenue), int64(d.Tax), d.Sales})
	}
	for _, p := range r.TopProducts {
		out.TopProducts = append(out.TopProducts, topProductDTO{p.SKU, p.Name, p.Units, int64(p.Revenue)})
	}
	if p := r.Previous; p != nil {
		out.Previous = &periodDTO{p.From, p.To, p.Days, int64(p.Revenue), int64(p.Subtotal), int64(p.Tax), int64(p.Discount),
			int64(p.Refunded), p.RefundCount, p.SalesCount, int64(p.AvgTicket), []dailyDTO{}}
		for _, d := range p.Daily {
			out.Previous.Daily = append(out.Previous.Daily, dailyDTO{d.Date, int64(d.Revenue), int64(d.Tax), d.Sales})
		}
	}
	return out
}

type refundItemDTO struct {
	SaleItemID int64  `json:"saleItemId"`
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	Quantity   int    `json:"quantity"`
	Subtotal   int64  `json:"subtotal"`
	Tax        int64  `json:"tax"`
}

type refundDTO struct {
	ID        int64           `json:"id"`
	Number    string          `json:"number"`
	SaleID    int64           `json:"saleId"`
	Items     []refundItemDTO `json:"items"`
	Subtotal  int64           `json:"subtotal"`
	Tax       int64           `json:"tax"`
	Total     int64           `json:"total"`
	Reason    string          `json:"reason"`
	Restock   bool            `json:"restock"`
	Method    string          `json:"method"`
	UserName  string          `json:"userName"`
	CreatedAt time.Time       `json:"createdAt"`
}

func toRefundDTO(r domain.Refund) refundDTO {
	items := make([]refundItemDTO, 0, len(r.Items))
	for _, i := range r.Items {
		items = append(items, refundItemDTO{i.SaleItemID, i.SKU, i.Name, i.Quantity, int64(i.Subtotal), int64(i.Tax)})
	}
	return refundDTO{r.ID, r.Number, r.SaleID, items, int64(r.Subtotal), int64(r.Tax), int64(r.Total),
		r.Reason, r.Restock, string(r.Method), r.UserName, r.CreatedAt}
}

type refundRequestDTO struct {
	Items []struct {
		SaleItemID int64 `json:"saleItemId"`
		Quantity   int   `json:"quantity"`
	} `json:"items"`
	Reason  string `json:"reason"`
	Restock bool   `json:"restock"`
}

type userDTO struct {
	ID                 int64     `json:"id"`
	Username           string    `json:"username"`
	DisplayName        string    `json:"displayName"`
	Role               string    `json:"role"`
	Active             bool      `json:"active"`
	CreatedAt          time.Time `json:"createdAt"`
	MustChangePassword bool      `json:"mustChangePassword"`
}

// toUserDTO never includes the password hash.
func toUserDTO(u domain.User) userDTO {
	return userDTO{u.ID, u.Username, u.DisplayName, string(u.Role), u.Active, u.CreatedAt, u.MustChangePassword}
}

type loginDTO struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type passwordDTO struct {
	Current string `json:"current"`
	New     string `json:"new"`
}

type createUserDTO struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	// MustChangePassword defaults to true when omitted.
	MustChangePassword *bool `json:"mustChangePassword"`
}

type updateUserDTO struct {
	DisplayName *string `json:"displayName"`
	Role        *string `json:"role"`
	Active      *bool   `json:"active"`
	NewPassword *string `json:"newPassword"`
}

type settingsDTO struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	TaxID   string `json:"taxId"`
	Footer  string `json:"footer"`
}

func toSettingsDTO(s domain.StoreSettings) settingsDTO {
	return settingsDTO{s.Name, s.Address, s.Phone, s.TaxID, s.Footer}
}
