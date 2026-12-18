package domain

import (
	"errors"
	"testing"
)

func TestDateRange(t *testing.T) {
	ok := [][2]string{{"", ""}, {"2026-01-01", ""}, {"", "2026-12-31"}, {"2026-01-01", "2026-01-01"}, {"2026-01-01", "2026-02-01"}}
	for _, c := range ok {
		if _, err := NewDateRange(c[0], c[1]); err != nil {
			t.Errorf("%v should be valid: %v", c, err)
		}
	}
	bad := [][2]string{{"2026-1-1", ""}, {"", "31/12/2026"}, {"2026-02-30", ""}, {"nope", "nope"}, {"2026-02-01", "2026-01-01"}}
	for _, c := range bad {
		if _, err := NewDateRange(c[0], c[1]); !errors.Is(err, ErrValidation) {
			t.Errorf("%v should be a validation error, got %v", c, err)
		}
	}
	from, to := DateRange{}.Bounds()
	if from >= to || from == "" || to == "" {
		t.Fatalf("unbounded range must give comparable bounds: %q %q", from, to)
	}
	from, to = DateRange{From: "2026-03-01", To: "2026-03-31"}.Bounds()
	if from != "2026-03-01" || to != "2026-03-31" {
		t.Fatal("bounds must be kept")
	}
}

func TestStatusFromCounts(t *testing.T) {
	cases := []struct {
		sold, refunded int
		want           SaleStatus
	}{{3, 0, SaleCompleted}, {3, 1, SalePartiallyRefunded}, {3, 3, SaleRefunded}, {3, 4, SaleRefunded}}
	for _, c := range cases {
		if got := StatusFromCounts(c.sold, c.refunded); got != c.want {
			t.Errorf("%d/%d = %s, want %s", c.refunded, c.sold, got, c.want)
		}
	}
}
