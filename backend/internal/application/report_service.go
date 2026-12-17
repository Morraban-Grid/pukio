package application

import (
	"context"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type ReportService struct {
	repo  ReportRepository
	clock Clock
}

func NewReportService(repo ReportRepository, clock Clock) *ReportService {
	return &ReportService{repo: repo, clock: clock}
}

// Summary reports the last `days` days, today included.
func (s *ReportService) Summary(ctx context.Context, days int) (domain.Report, error) {
	if days <= 0 || days > 365 {
		days = 7
	}
	now := s.clock.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))
	return s.repo.Summary(ctx, start, now.Add(time.Second))
}
