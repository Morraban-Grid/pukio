package application

import (
	"context"
	"fmt"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type SaleService struct {
	products ProductRepository
	sales    SaleRepository
	refunds  RefundRepository
	tx       TxManager
	clock    Clock
}

func NewSaleService(p ProductRepository, s SaleRepository, r RefundRepository, tx TxManager, c Clock) *SaleService {
	return &SaleService{products: p, sales: s, refunds: r, tx: tx, clock: c}
}

// Checkout loads the products, builds the sale in the domain, persists the new
// stock levels and the sale itself in a single transaction.
func (s *SaleService) Checkout(ctx context.Context, cmd CheckoutCommand) (domain.Sale, error) {
	var out domain.Sale
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		// Merge duplicated products so stock is validated against the total quantity.
		qty := map[int64]int{}
		order := []int64{}
		for _, it := range cmd.Items {
			if _, seen := qty[it.ProductID]; !seen {
				order = append(order, it.ProductID)
			}
			qty[it.ProductID] += it.Quantity
		}
		lines := make([]domain.Line, 0, len(order))
		loaded := make([]*domain.Product, 0, len(order))
		for _, id := range order {
			p, err := s.products.GetByID(ctx, id)
			if err != nil {
				return fmt.Errorf("product %d: %w", id, err)
			}
			loaded = append(loaded, &p)
			lines = append(lines, domain.Line{Product: &p, Quantity: qty[id]})
		}
		sale, err := domain.NewSale(lines, cmd.Payment, cmd.DiscountBP, cmd.Tendered, s.clock.Now())
		if err != nil {
			return err
		}
		sale.CashierID, sale.CashierName = cmd.Cashier.ID, cmd.Cashier.DisplayName
		for _, p := range loaded {
			if err := s.products.Update(ctx, p); err != nil {
				return err
			}
		}
		if err := s.sales.Save(ctx, sale); err != nil {
			return err
		}
		out = *sale
		return nil
	})
	return out, err
}

func (s *SaleService) Get(ctx context.Context, id int64) (domain.Sale, error) {
	sale, err := s.sales.GetByID(ctx, id)
	if err != nil {
		return sale, err
	}
	sale.Refunds, err = s.refunds.ListBySale(ctx, id)
	return sale, err
}

func (s *SaleService) List(ctx context.Context, limit int) ([]domain.Sale, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	list, err := s.sales.List(ctx, limit)
	if err != nil || len(list) == 0 {
		return list, err
	}
	ids := make([]int64, len(list))
	for i, sale := range list {
		ids[i] = sale.ID
	}
	byID, err := s.refunds.ListBySales(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Refunds = byID[list[i].ID]
	}
	return list, nil
}
