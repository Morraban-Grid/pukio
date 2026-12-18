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
	// CompareWithLastYear asks for the same calendar dates one year earlier.
	CompareWithLastYear = "year"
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
	if q.Compare != "" && q.Compare != CompareWithPrevious && q.Compare != CompareWithLastYear {
		return domain.Report{}, &domain.ValidationError{Msg: "'compare' must be 'previous' or 'year'"}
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
	if q.Compare != "" {
		prevFrom, prevTo := comparisonRange(q.Compare, from, to, rep.Days)
		prev, err := s.repo.Summary(ctx, prevFrom, prevTo)
		if err != nil {
			return domain.Report{}, err
		}
		rep.Previous = &domain.PeriodSummary{
			From: prevFrom.Format(dateLayout), To: prevTo.Format(dateLayout), Days: daysBetween(prevFrom, prevTo),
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

// comparisonRange returns the period to compare with: the one of the same length
// that ends the day before from ("previous"), or the same calendar dates one year
// earlier ("year").
func comparisonRange(kind string, from, to time.Time, days int) (time.Time, time.Time) {
	if kind == CompareWithLastYear {
		return sameDayLastYear(from), sameDayLastYear(to)
	}
	prevTo := from.AddDate(0, 0, -1)
	return prevTo.AddDate(0, 0, -(days - 1)), prevTo
}

// sameDayLastYear keeps month and day; 29 February becomes 28 February.
// (time.AddDate would normalize it to 1 March of the previous year instead.)
func sameDayLastYear(t time.Time) time.Time {
	d := t.Day()
	if t.Month() == time.February && d == 29 {
		d = 28
	}
	return time.Date(t.Year()-1, t.Month(), d, 0, 0, 0, 0, t.Location())
}
