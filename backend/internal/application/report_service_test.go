package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type spyReports struct{ from, to time.Time }

func (r *spyReports) Summary(_ context.Context, from, to time.Time) (domain.Report, error) {
	r.from, r.to = from, to
	return domain.Report{}, nil
}

func summary(t *testing.T, clock *mutableClock, q application.ReportQuery) (domain.Report, *spyReports, error) {
	t.Helper()
	spy := &spyReports{}
	rep, err := application.NewReportService(spy, clock).Summary(context.Background(), q)
	return rep, spy, err
}

func day(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }

func TestReportRangeResolution(t *testing.T) {
	clock := newClock() // 2026-01-02 10:00 UTC
	cases := []struct {
		name     string
		q        application.ReportQuery
		from, to string
		days     int
	}{
		{"default is the last 7 days", application.ReportQuery{}, "2025-12-27", "2026-01-02", 7},
		{"days", application.ReportQuery{Days: 3}, "2025-12-31", "2026-01-02", 3},
		{"days out of bounds fall back to 7", application.ReportQuery{Days: 999}, "2025-12-27", "2026-01-02", 7},
		{"negative days fall back to 7", application.ReportQuery{Days: -4}, "2025-12-27", "2026-01-02", 7},
		{"explicit range", application.ReportQuery{From: "2026-01-01", To: "2026-01-10"}, "2026-01-01", "2026-01-10", 10},
		{"range wins over days", application.ReportQuery{From: "2026-01-01", To: "2026-01-02", Days: 30}, "2026-01-01", "2026-01-02", 2},
		{"single day", application.ReportQuery{From: "2026-01-02", To: "2026-01-02"}, "2026-01-02", "2026-01-02", 1},
		{"future dates are allowed", application.ReportQuery{From: "2026-02-01", To: "2026-02-03"}, "2026-02-01", "2026-02-03", 3},
		{"maximum 366 days", application.ReportQuery{From: "2025-01-02", To: "2026-01-02"}, "2025-01-02", "2026-01-02", 366},
		{"leap year range", application.ReportQuery{From: "2024-02-28", To: "2024-03-01"}, "2024-02-28", "2024-03-01", 3},
	}
	for _, c := range cases {
		rep, spy, err := summary(t, clock, c.q)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if spy.from.Format("2006-01-02") != c.from || spy.to.Format("2006-01-02") != c.to {
			t.Errorf("%s: repository got %s..%s, want %s..%s", c.name, spy.from.Format("2006-01-02"), spy.to.Format("2006-01-02"), c.from, c.to)
		}
		if rep.From != c.from || rep.To != c.to || rep.Days != c.days {
			t.Errorf("%s: effective range %s..%s (%d days), want %s..%s (%d)", c.name, rep.From, rep.To, rep.Days, c.from, c.to, c.days)
		}
	}
}

func TestReportRangeRejections(t *testing.T) {
	clock := newClock()
	bad := map[string]application.ReportQuery{
		"only from":       {From: "2026-01-01"},
		"only to":         {To: "2026-01-01"},
		"bad format":      {From: "01/01/2026", To: "2026-01-02"},
		"impossible date": {From: "2026-02-30", To: "2026-03-01"},
		"from after to":   {From: "2026-01-10", To: "2026-01-01"},
		"367 days":        {From: "2025-01-01", To: "2026-01-02"},
		"ten years":       {From: "2016-01-01", To: "2026-01-02"},
	}
	for name, q := range bad {
		if _, _, err := summary(t, clock, q); !errors.Is(err, domain.ErrValidation) {
			t.Errorf("%s: expected a validation error, got %v", name, err)
		}
	}
}

func TestReportEndOfDayDoesNotLeakIntoTomorrow(t *testing.T) {
	clock := &mutableClock{now: time.Date(2026, 1, 2, 23, 59, 59, 900_000_000, time.UTC)}
	rep, spy, err := summary(t, clock, application.ReportQuery{Days: 7})
	if err != nil {
		t.Fatal(err)
	}
	if rep.To != "2026-01-02" || spy.to.Format("2006-01-02") != "2026-01-02" {
		t.Fatalf("the last day must be today, got %s", rep.To)
	}
}

func TestReportKeepsTheServersTimeZone(t *testing.T) {
	loc := time.FixedZone("UTC-5", -5*3600)
	clock := &mutableClock{now: time.Date(2026, 1, 2, 22, 0, 0, 0, loc)} // already Jan 3 in UTC
	rep, _, err := summary(t, clock, application.ReportQuery{Days: 1})
	if err != nil || rep.From != "2026-01-02" || rep.To != "2026-01-02" {
		t.Fatalf("local calendar day expected: %+v %v", rep, err)
	}
}

type callsReports struct{ calls [][2]string }

func (r *callsReports) Summary(_ context.Context, from, to time.Time) (domain.Report, error) {
	r.calls = append(r.calls, [2]string{from.Format("2006-01-02"), to.Format("2006-01-02")})
	n := int64(len(r.calls))
	return domain.Report{Revenue: domain.Money(100 * n), Tax: domain.Money(n), Refunded: domain.Money(7 * n), RefundCount: int(n), SalesCount: int(n), AvgTicket: domain.Money(10 * n)}, nil
}

func TestPreviousPeriodResolution(t *testing.T) {
	clock := newClock() // 2026-01-02
	cases := []struct {
		name         string
		q            application.ReportQuery
		prevFrom, to string
	}{
		{"week", application.ReportQuery{From: "2026-03-08", To: "2026-03-14", Compare: "previous"}, "2026-03-01", "2026-03-07"},
		{"default last 7 days", application.ReportQuery{Compare: "previous"}, "2025-12-20", "2025-12-26"},
		{"single day", application.ReportQuery{From: "2026-03-01", To: "2026-03-01", Compare: "previous"}, "2026-02-28", "2026-02-28"},
		{"crosses a leap day", application.ReportQuery{From: "2024-03-01", To: "2024-03-03", Compare: "previous"}, "2024-02-27", "2024-02-29"},
		{"crosses the year", application.ReportQuery{From: "2026-01-01", To: "2026-01-31", Compare: "previous"}, "2025-12-01", "2025-12-31"},
		{"366 days stays unbounded", application.ReportQuery{From: "2025-01-02", To: "2026-01-02", Compare: "previous"}, "2024-01-02", "2025-01-01"},
		{"before the first sale", application.ReportQuery{From: "2000-01-01", To: "2000-01-10", Compare: "previous"}, "1999-12-22", "1999-12-31"},
	}
	for _, c := range cases {
		spy := &callsReports{}
		rep, err := application.NewReportService(spy, clock).Summary(context.Background(), c.q)
		if err != nil || len(spy.calls) != 2 || rep.Previous == nil {
			t.Fatalf("%s: %v %v", c.name, err, spy.calls)
		}
		p := rep.Previous
		if p.From != c.prevFrom || p.To != c.to || p.Days != rep.Days || spy.calls[1] != [2]string{c.prevFrom, c.to} {
			t.Errorf("%s: previous %s..%s (%d days), want %s..%s (%d)", c.name, p.From, p.To, p.Days, c.prevFrom, c.to, rep.Days)
		}
		// the two periods are adjacent and the main figures come from the first query only
		if rep.Revenue != 100 || p.Revenue != 200 || p.Refunded != 14 || p.SalesCount != 2 || p.AvgTicket != 20 {
			t.Errorf("%s: figures mixed up: %+v / %+v", c.name, rep, p)
		}
	}
	// without compare there is a single query and no previous
	spy := &callsReports{}
	rep, _ := application.NewReportService(spy, clock).Summary(context.Background(), application.ReportQuery{Days: 3})
	if rep.Previous != nil || len(spy.calls) != 1 {
		t.Fatalf("no comparison requested: %+v %v", rep.Previous, spy.calls)
	}
	// invalid value
	spy = &callsReports{}
	if _, err := application.NewReportService(spy, clock).Summary(context.Background(), application.ReportQuery{Compare: "last-year"}); !errors.Is(err, domain.ErrValidation) || len(spy.calls) != 0 {
		t.Fatalf("invalid compare: %v", err)
	}
}

func TestSamePeriodLastYear(t *testing.T) {
	clock := newClock()
	cases := []struct {
		name             string
		from, to         string
		prevFrom, prevTo string
		prevDays         int
	}{
		{"plain week", "2026-03-08", "2026-03-14", "2025-03-08", "2025-03-14", 7},
		{"single day", "2026-06-01", "2026-06-01", "2025-06-01", "2025-06-01", 1},
		{"leap day end moves to 28 Feb", "2024-02-01", "2024-02-29", "2023-02-01", "2023-02-28", 28},
		{"leap day start", "2024-02-29", "2024-03-02", "2023-02-28", "2023-03-02", 3},
		{"leap day alone", "2024-02-29", "2024-02-29", "2023-02-28", "2023-02-28", 1},
		{"from a leap year to a leap year", "2028-02-29", "2028-03-01", "2027-02-28", "2027-03-01", 2},
		{"year boundary", "2026-01-01", "2026-12-31", "2025-01-01", "2025-12-31", 365},
		{"the previous year may be a day longer than the 366-day limit", "2025-01-02", "2026-01-02", "2024-01-02", "2025-01-02", 367},
	}
	for _, c := range cases {
		spy := &callsReports{}
		rep, err := application.NewReportService(spy, clock).Summary(context.Background(), application.ReportQuery{From: c.from, To: c.to, Compare: "year"})
		if err != nil || rep.Previous == nil || len(spy.calls) != 2 {
			t.Fatalf("%s: %v", c.name, err)
		}
		p := rep.Previous
		if p.From != c.prevFrom || p.To != c.prevTo || p.Days != c.prevDays || spy.calls[1] != [2]string{c.prevFrom, c.prevTo} {
			t.Errorf("%s: got %s..%s (%d days), want %s..%s (%d)", c.name, p.From, p.To, p.Days, c.prevFrom, c.prevTo, c.prevDays)
		}
		if rep.Revenue != 100 || p.Revenue != 200 {
			t.Errorf("%s: the main period must come from the first query: %+v", c.name, rep.Revenue)
		}
	}
}
