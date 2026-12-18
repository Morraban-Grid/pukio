package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

// SettingsRepository keeps the store settings in a single row.
type SettingsRepository struct{ db *sql.DB }

func NewSettingsRepository(db *sql.DB) *SettingsRepository { return &SettingsRepository{db: db} }

var _ application.SettingsRepository = (*SettingsRepository)(nil)

func (r *SettingsRepository) Get(ctx context.Context) (domain.StoreSettings, error) {
	var s domain.StoreSettings
	err := exec(ctx, r.db).QueryRowContext(ctx, "SELECT name, address, phone, tax_id, footer FROM store_settings WHERE id = 1").
		Scan(&s.Name, &s.Address, &s.Phone, &s.TaxID, &s.Footer)
	if errors.Is(err, sql.ErrNoRows) {
		return s, domain.ErrNotFound
	}
	return s, err
}

func (r *SettingsRepository) Save(ctx context.Context, s domain.StoreSettings) error {
	_, err := exec(ctx, r.db).ExecContext(ctx, `
		INSERT INTO store_settings (id, name, address, phone, tax_id, footer) VALUES (1, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, address=excluded.address, phone=excluded.phone,
		                              tax_id=excluded.tax_id, footer=excluded.footer`,
		s.Name, s.Address, s.Phone, s.TaxID, s.Footer)
	return err
}
