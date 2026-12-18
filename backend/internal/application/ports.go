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
	// GetByBarcode finds an active product by barcode (equivalent GTIN forms match).
	GetByBarcode(ctx context.Context, code string) (domain.Product, error)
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
	Cashier    domain.User
}

type SaleUseCases interface {
	Checkout(ctx context.Context, cmd CheckoutCommand) (domain.Sale, error)
	Get(ctx context.Context, id int64) (domain.Sale, error)
	List(ctx context.Context, limit int) ([]domain.Sale, error)
}

type RefundCommand struct {
	SaleID  int64
	Lines   []domain.RefundLine
	Reason  string
	Restock bool
	User    domain.User
}

type RefundUseCases interface {
	Refund(ctx context.Context, cmd RefundCommand) (domain.Refund, error)
}

// ReportQuery selects the period: either From and To (YYYY-MM-DD, inclusive,
// both required) or Days (the last N days, today included). From/To win.
type ReportQuery struct {
	From string
	To   string
	Days int
	// Compare is "" (none), "previous" (the period of the same length that ends
	// the day before From) or "year" (the same dates one year earlier).
	Compare string
}

type ReportUseCases interface {
	Summary(ctx context.Context, q ReportQuery) (domain.Report, error)
}

type ExportUseCases interface {
	// Products returns every product, inactive ones included.
	Products(ctx context.Context) ([]domain.Product, error)
	SaleLines(ctx context.Context, from, to string) ([]domain.SaleExportLine, error)
	RefundLines(ctx context.Context, from, to string) ([]domain.RefundExportLine, error)
}

type SettingsUseCases interface {
	Get(ctx context.Context) (domain.StoreSettings, error)
	Update(ctx context.Context, s domain.StoreSettings) (domain.StoreSettings, error)
}

type AuthUseCases interface {
	// Login returns the raw session token; it is only ever stored hashed.
	Login(ctx context.Context, username, password string) (token string, user domain.User, err error)
	Logout(ctx context.Context, token string) error
	Authenticate(ctx context.Context, token string) (domain.User, error)
	// ChangePassword also ends every other session of the user.
	ChangePassword(ctx context.Context, userID int64, currentToken, current, next string) error
}

type CreateUserCommand struct {
	Username, DisplayName, Password string
	Role                            domain.Role
	// MustChangePassword forces a new password at the first sign-in (FR-150).
	MustChangePassword bool
}

// UpdateUserCommand changes only the fields that are not nil.
type UpdateUserCommand struct {
	ID          int64
	DisplayName *string
	Role        *domain.Role
	Active      *bool
	NewPassword *string
}

type BootstrapOptions struct {
	Username string // optional: initial admin
	Password string
	Demo     bool // create the documented demo users instead
}

type BootstrapResult struct {
	Created           bool
	Username          string
	GeneratedPassword string // set only when a random password was generated
}

type UserUseCases interface {
	Create(ctx context.Context, cmd CreateUserCommand) (domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	Update(ctx context.Context, actorID int64, cmd UpdateUserCommand) (domain.User, error)
	Bootstrap(ctx context.Context, opts BootstrapOptions) (BootstrapResult, error)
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
	GetByBarcodes(ctx context.Context, codes []string) (domain.Product, error)
}

type SaleRepository interface {
	Save(ctx context.Context, s *domain.Sale) error
	GetByID(ctx context.Context, id int64) (domain.Sale, error)
	List(ctx context.Context, limit int) ([]domain.Sale, error)
}

type RefundRepository interface {
	Save(ctx context.Context, r *domain.Refund) error
	ListBySale(ctx context.Context, saleID int64) ([]domain.Refund, error)
	// ListBySales returns the refunds of many sales grouped by sale id.
	ListBySales(ctx context.Context, saleIDs []int64) (map[int64][]domain.Refund, error)
}

type ReportRepository interface {
	Summary(ctx context.Context, from, to time.Time) (domain.Report, error)
}

type ExportRepository interface {
	SaleLines(ctx context.Context, r domain.DateRange) ([]domain.SaleExportLine, error)
	RefundLines(ctx context.Context, r domain.DateRange) ([]domain.RefundExportLine, error)
}

type SettingsRepository interface {
	// Get returns domain.ErrNotFound until settings are saved for the first time.
	Get(ctx context.Context) (domain.StoreSettings, error)
	Save(ctx context.Context, s domain.StoreSettings) error
}

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	Update(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id int64) (domain.User, error)
	GetByUsername(ctx context.Context, username string) (domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	Count(ctx context.Context) (int, error)
	CountActiveAdmins(ctx context.Context) (int, error)
}

type SessionRepository interface {
	Create(ctx context.Context, s domain.Session) error
	GetByTokenHash(ctx context.Context, hash string) (domain.Session, error)
	DeleteByTokenHash(ctx context.Context, hash string) error
	// DeleteByUser ends the user's sessions, except the one with keepHash (may be empty).
	DeleteByUser(ctx context.Context, userID int64, keepHash string) error
	DeleteExpired(ctx context.Context, now time.Time) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error // nil when they match
}

type TokenGenerator interface {
	New() (string, error)
}

// TxManager runs fn atomically; repositories join the transaction carried by ctx.
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type Clock interface{ Now() time.Time }

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }
