package domain

import (
	"strings"
	"time"
)

// Product is an item that can be sold. Prices do not include tax.
type Product struct {
	ID        int64
	SKU       string
	Barcode   string // optional; normalized by Validate
	Name      string
	Category  string
	Price     Money
	TaxRateBP int // tax rate in basis points, e.g. 1800 = 18%
	Stock     int
	Active    bool
	CreatedAt time.Time
}

// Validate normalizes and checks the invariants of a product.
func (p *Product) Validate() error {
	p.SKU = strings.ToUpper(strings.TrimSpace(p.SKU))
	p.Name = strings.TrimSpace(p.Name)
	p.Category = strings.TrimSpace(p.Category)
	p.Barcode = NormalizeBarcode(p.Barcode)
	if p.Barcode != "" {
		if err := ValidateBarcode(p.Barcode); err != nil {
			return err
		}
	}
	switch {
	case p.SKU == "":
		return invalid("sku is required")
	case p.Name == "":
		return invalid("name is required")
	case p.Price < 0:
		return invalid("price must not be negative")
	case p.TaxRateBP < 0 || p.TaxRateBP > BasisPointsScale:
		return invalid("tax rate must be between 0% and 100%")
	case p.Stock < 0:
		return invalid("stock must not be negative")
	}
	if p.Category == "" {
		p.Category = "General"
	}
	return nil
}

// Remove takes qty units out of stock.
func (p *Product) Remove(qty int) error {
	if !p.Active {
		return invalid("product " + p.SKU + " is not active")
	}
	if p.Stock < qty {
		return ErrInsufficientStock
	}
	p.Stock -= qty
	return nil
}

// Restock puts qty units back into stock (used by refunds).
func (p *Product) Restock(qty int) { p.Stock += qty }
