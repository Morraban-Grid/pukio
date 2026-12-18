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
