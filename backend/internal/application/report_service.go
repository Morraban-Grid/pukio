package application

import (
	"context"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

const (
	defaultReportDays = 7
	// MaxReportDays keeps the zero-filled daily series and the queries bounded.
	MaxReportDays = 366
	dateLayout    = "2006-01-02"

	// CompareWithPrevious asks for the period right before the requested one.
	CompareWithPrevious = "previous"
)

type ReportService struct {
	repo  ReportRepository
	clock Clock
}

func NewReportService(repo ReportRepository, clock Clock) *ReportService {
	return &ReportService{repo: repo, clock: clock}
}

// Summary reports the requested period. Days are calendar days of the
// server's local time zone, the same ones stored in created_at.
func (s *ReportService) Summary(ctx context.Context, q ReportQuery) (domain.Report, error) {
	if q.Compare != "" && q.Compare != CompareWithPrevious {
		return domain.Report{}, &domain.ValidationError{Msg: "'compare' must be 'previous'"}
	}
	from, to, err := s.resolve(q)
	if err != nil {
		return domain.Report{}, err
	}
	rep, err := s.repo.Summary(ctx, from, to)
	if err != nil {
		return domain.Report{}, err
	}
	rep.From, rep.To, rep.Days = from.Format(dateLayout), to.Format(dateLayout), daysBetween(from, to)
	if q.Compare == CompareWithPrevious {
		prevTo := from.AddDate(0, 0, -1)
		prevFrom := prevTo.AddDate(0, 0, -(rep.Days - 1))
		prev, err := s.repo.Summary(ctx, prevFrom, prevTo)
		if err != nil {
			return domain.Report{}, err
		}
		rep.Previous = &domain.PeriodSummary{
			From: prevFrom.Format(dateLayout), To: prevTo.Format(dateLayout), Days: rep.Days,
			Revenue: prev.Revenue, Subtotal: prev.Subtotal, Tax: prev.Tax, Discount: prev.Discount,
			Refunded: prev.Refunded, RefundCount: prev.RefundCount, SalesCount: prev.SalesCount, AvgTicket: prev.AvgTicket, Daily: prev.Daily,
		}
	}
	return rep, nil
}

// resolve turns the query into two local midnights, from <= to.
func (s *ReportService) resolve(q ReportQuery) (from, to time.Time, err error) {
	now := s.clock.Now()
	loc := now.Location()

	if q.From != "" || q.To != "" {
		if q.From == "" || q.To == "" {
			return from, to, &domain.ValidationError{Msg: "'from' and 'to' must be given together"}
		}
		if _, err := domain.NewDateRange(q.From, q.To); err != nil {
			return from, to, err
		}
		from, _ = time.ParseInLocation(dateLayout, q.From, loc)
		to, _ = time.ParseInLocation(dateLayout, q.To, loc)
		if n := daysBetween(from, to); n > MaxReportDays {
			return from, to, &domain.ValidationError{Msg: "the range must not exceed 366 days"}
		}
		return from, to, nil
	}

	days := q.Days
	if days <= 0 || days > MaxReportDays {
		days = defaultReportDays
	}
	to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	return to.AddDate(0, 0, -(days - 1)), to, nil
}

// daysBetween counts the calendar days from..to inclusive, immune to DST shifts.
func daysBetween(from, to time.Time) int {
	a := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours()/24) + 1
}
