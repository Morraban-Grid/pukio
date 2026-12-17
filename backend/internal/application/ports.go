// Package application contains the use cases and the ports (interfaces) that
// connect the domain with the outside world.
package application

import (
	"context"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

// ---- Inbound ports (driven by adapters such as HTTP) ----

type ProductUseCases interface {
	Create(ctx context.Context, p domain.Product) (domain.Product, error)
	Update(ctx context.Context, p domain.Product) (domain.Product, error)
	Get(ctx context.Context, id int64) (domain.Product, error)
	List(ctx context.Context, f ProductFilter) ([]domain.Product, error)
	Deactivate(ctx context.Context, id int64) error
}

type CheckoutItem struct {
	ProductID int64
	Quantity  int
}

type CheckoutCommand struct {
	Items      []CheckoutItem
	Payment    domain.PaymentMethod
	DiscountBP int
	Tendered   domain.Money
}

type SaleUseCases interface {
	Checkout(ctx context.Context, cmd CheckoutCommand) (domain.Sale, error)
	Get(ctx context.Context, id int64) (domain.Sale, error)
	List(ctx context.Context, limit int) ([]domain.Sale, error)
}

type ReportUseCases interface {
	Summary(ctx context.Context, days int) (domain.Report, error)
}

// ---- Outbound ports (implemented by adapters such as SQLite) ----

type ProductFilter struct {
	Search          string
	Category        string
	IncludeInactive bool
}

type ProductRepository interface {
	Create(ctx context.Context, p *domain.Product) error
	Update(ctx context.Context, p *domain.Product) error
	GetByID(ctx context.Context, id int64) (domain.Product, error)
	List(ctx context.Context, f ProductFilter) ([]domain.Product, error)
}

type SaleRepository interface {
	Save(ctx context.Context, s *domain.Sale) error
	GetByID(ctx context.Context, id int64) (domain.Sale, error)
	List(ctx context.Context, limit int) ([]domain.Sale, error)
}

type ReportRepository interface {
	Summary(ctx context.Context, from, to time.Time) (domain.Report, error)
}

// TxManager runs fn atomically; repositories join the transaction carried by ctx.
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type Clock interface{ Now() time.Time }

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }
