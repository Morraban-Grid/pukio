package httpapi

import (
	"testing"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

func TestMoneyAndRateFormatting(t *testing.T) {
	for in, want := range map[domain.Money]string{0: "0.00", 5: "0.05", 1062: "10.62", 100: "1.00", 123456789: "1234567.89", -250: "-2.50", -5: "-0.05"} {
		if got := moneyCSV(in); got != want {
			t.Errorf("moneyCSV(%d) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[int]string{0: "0.00", 1800: "18.00", 825: "8.25", 10000: "100.00", 5: "0.05"} {
		if got := rateCSV(in); got != want {
			t.Errorf("rateCSV(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestTextCSVNeutralizesFormulas(t *testing.T) {
	for _, dangerous := range []string{`=HYPERLINK("http://x")`, "+1+1", "-2+3", "@SUM(A1)", "\tcmd", "\rcmd"} {
		if got := textCSV(dangerous); got != "'"+dangerous {
			t.Errorf("textCSV(%q) = %q, must be prefixed", dangerous, got)
		}
	}
	for _, safe := range []string{"", "Espresso", "100% juice", "Salt, fine", "a=b", "O'Brien", "Çafé"} {
		if got := textCSV(safe); got != safe {
			t.Errorf("textCSV(%q) = %q, must not change", safe, got)
		}
	}
}

func TestExportName(t *testing.T) {
	cases := [][4]string{
		{"sales", "", "", "pukio-sales.csv"},
		{"sales", "2026-01-01", "2026-01-31", "pukio-sales-2026-01-01_2026-01-31.csv"},
		{"refunds", "2026-01-01", "", "pukio-refunds-from-2026-01-01.csv"},
		{"refunds", "", "2026-01-31", "pukio-refunds-until-2026-01-31.csv"},
	}
	for _, c := range cases {
		if got := exportName(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("exportName(%v) = %q, want %q", c[:3], got, c[3])
		}
	}
}
