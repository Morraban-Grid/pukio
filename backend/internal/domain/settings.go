package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// StoreSettings is the store information printed on receipts.
type StoreSettings struct {
	Name    string
	Address string // may span several lines
	Phone   string
	TaxID   string
	Footer  string
}

// DefaultStoreSettings is used until an admin saves their own.
func DefaultStoreSettings() StoreSettings { return StoreSettings{Name: "My Store"} }

// Validate trims, normalizes line endings to \n and checks every field.
func (s *StoreSettings) Validate() error {
	norm := func(v string) string {
		v = strings.ReplaceAll(strings.ReplaceAll(v, "\r\n", "\n"), "\r", "\n")
		lines := strings.Split(v, "\n")
		for i := range lines {
			lines[i] = strings.TrimSpace(lines[i])
		}
		return strings.TrimSpace(strings.Join(lines, "\n"))
	}
	s.Name, s.Address, s.Phone, s.TaxID, s.Footer = norm(s.Name), norm(s.Address), norm(s.Phone), norm(s.TaxID), norm(s.Footer)

	if s.Name == "" {
		return invalid("store name is required")
	}
	fields := []struct {
		label     string
		value     string
		max       int
		multiline bool
	}{
		{"store name", s.Name, 60, false},
		{"address", s.Address, 200, true},
		{"phone", s.Phone, 30, false},
		{"tax id", s.TaxID, 30, false},
		{"footer", s.Footer, 120, false},
	}
	for _, f := range fields {
		if utf8.RuneCountInString(f.value) > f.max {
			return invalid(f.label + " must have at most " + itoa(f.max) + " characters")
		}
		if !f.multiline && strings.Contains(f.value, "\n") {
			return invalid(f.label + " must be a single line")
		}
		for _, r := range f.value {
			if unicode.IsControl(r) && r != '\n' {
				return invalid(f.label + " contains invalid characters")
			}
		}
	}
	return nil
}
