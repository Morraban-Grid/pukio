package application

import (
	"context"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type ExportService struct {
	products ProductRepository
	export   ExportRepository
}

func NewExportService(p ProductRepository, e ExportRepository) *ExportService {
	return &ExportService{products: p, export: e}
}

func (s *ExportService) Products(ctx context.Context) ([]domain.Product, error) {
	return s.products.List(ctx, ProductFilter{IncludeInactive: true})
}

func (s *ExportService) SaleLines(ctx context.Context, from, to string) ([]domain.SaleExportLine, error) {
	r, err := domain.NewDateRange(from, to)
	if err != nil {
		return nil, err
	}
	return s.export.SaleLines(ctx, r)
}

func (s *ExportService) RefundLines(ctx context.Context, from, to string) ([]domain.RefundExportLine, error) {
	r, err := domain.NewDateRange(from, to)
	if err != nil {
		return nil, err
	}
	return s.export.RefundLines(ctx, r)
}
