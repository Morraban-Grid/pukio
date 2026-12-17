package application

import (
	"context"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type ProductService struct {
	repo  ProductRepository
	clock Clock
}

func NewProductService(repo ProductRepository, clock Clock) *ProductService {
	return &ProductService{repo: repo, clock: clock}
}

func (s *ProductService) Create(ctx context.Context, p domain.Product) (domain.Product, error) {
	if err := p.Validate(); err != nil {
		return domain.Product{}, err
	}
	p.Active = true
	p.CreatedAt = s.clock.Now()
	if err := s.repo.Create(ctx, &p); err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

func (s *ProductService) Update(ctx context.Context, p domain.Product) (domain.Product, error) {
	if err := p.Validate(); err != nil {
		return domain.Product{}, err
	}
	current, err := s.repo.GetByID(ctx, p.ID)
	if err != nil {
		return domain.Product{}, err
	}
	p.CreatedAt = current.CreatedAt
	if err := s.repo.Update(ctx, &p); err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

func (s *ProductService) Get(ctx context.Context, id int64) (domain.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) List(ctx context.Context, f ProductFilter) ([]domain.Product, error) {
	return s.repo.List(ctx, f)
}

// Deactivate is a soft delete so the sales history keeps its references.
func (s *ProductService) Deactivate(ctx context.Context, id int64) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	p.Active = false
	return s.repo.Update(ctx, &p)
}
