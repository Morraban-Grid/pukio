package application

import (
	"context"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type RefundService struct {
	products ProductRepository
	sales    SaleRepository
	refunds  RefundRepository
	tx       TxManager
	clock    Clock
}

func NewRefundService(p ProductRepository, s SaleRepository, r RefundRepository, tx TxManager, c Clock) *RefundService {
	return &RefundService{products: p, sales: s, refunds: r, tx: tx, clock: c}
}

// Refund validates and records a refund and, when requested, returns the
// units to stock, all in one transaction.
func (s *RefundService) Refund(ctx context.Context, cmd RefundCommand) (domain.Refund, error) {
	var out domain.Refund
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		sale, err := s.sales.GetByID(ctx, cmd.SaleID)
		if err != nil {
			return err
		}
		previous, err := s.refunds.ListBySale(ctx, sale.ID)
		if err != nil {
			return err
		}
		rf, err := domain.NewRefund(sale, previous, cmd.Lines, cmd.Reason, cmd.Restock, cmd.User, s.clock.Now())
		if err != nil {
			return err
		}
		if rf.Restock {
			for _, it := range rf.Items {
				p, err := s.products.GetByID(ctx, it.ProductID)
				if err != nil {
					return err
				}
				p.Restock(it.Quantity)
				if err := s.products.Update(ctx, &p); err != nil {
					return err
				}
			}
		}
		if err := s.refunds.Save(ctx, rf); err != nil {
			return err
		}
		out = *rf
		return nil
	})
	return out, err
}
