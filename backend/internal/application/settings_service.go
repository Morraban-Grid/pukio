package application

import (
	"context"
	"errors"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type SettingsService struct{ repo SettingsRepository }

func NewSettingsService(repo SettingsRepository) *SettingsService {
	return &SettingsService{repo: repo}
}

// Get returns the saved store settings, or the defaults before the first save.
func (s *SettingsService) Get(ctx context.Context) (domain.StoreSettings, error) {
	st, err := s.repo.Get(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.DefaultStoreSettings(), nil
	}
	return st, err
}

func (s *SettingsService) Update(ctx context.Context, st domain.StoreSettings) (domain.StoreSettings, error) {
	if err := st.Validate(); err != nil {
		return domain.StoreSettings{}, err
	}
	if err := s.repo.Save(ctx, st); err != nil {
		return domain.StoreSettings{}, err
	}
	return st, nil
}
