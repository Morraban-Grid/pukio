package domain

import (
	"regexp"
	"strings"
)

var barcodePattern = regexp.MustCompile(`^[A-Z0-9-]{4,32}$`)

// gtinLengths are the numeric formats that carry a GTIN check digit:
// EAN-8, UPC-A, EAN-13 and GTIN-14.
var gtinLengths = []int{8, 12, 13, 14}

// NormalizeBarcode trims and uppercases a scanned or typed code.
func NormalizeBarcode(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// GTINCheckDigit computes the check digit for a numeric body (the code
// without its last digit): digits are weighted 3,1,3,1... from the right.
func GTINCheckDigit(body string) int {
	sum := 0
	for i := 0; i < len(body); i++ {
		d := int(body[len(body)-1-i] - '0')
		if i%2 == 0 {
			sum += d * 3
		} else {
			sum += d
		}
	}
	return (10 - sum%10) % 10
}

// ValidGTIN reports whether a numeric code of a GTIN length has a correct check digit.
func ValidGTIN(code string) bool {
	if !isDigits(code) || !hasGTINLength(code) {
		return false
	}
	body, last := code[:len(code)-1], int(code[len(code)-1]-'0')
	return GTINCheckDigit(body) == last
}

func hasGTINLength(code string) bool {
	for _, l := range gtinLengths {
		if len(code) == l {
			return true
		}
	}
	return false
}

// ValidateBarcode checks an already normalized, non-empty barcode.
func ValidateBarcode(code string) error {
	if !barcodePattern.MatchString(code) {
		return invalid("barcode must have 4-32 characters: letters, digits or hyphen")
	}
	if isDigits(code) && hasGTINLength(code) && !ValidGTIN(code) {
		return invalid("invalid barcode check digit")
	}
	return nil
}

// BarcodeVariants returns the codes that mean the same product: a GTIN may be
// written as UPC-A (12 digits) or EAN-13 (13 digits, leading zero), and so on.
// The first element is always the code itself. Non-numeric codes have no variants.
func BarcodeVariants(code string) []string {
	code = NormalizeBarcode(code)
	out := []string{code}
	if !isDigits(code) {
		return out
	}
	trimmed := strings.TrimLeft(code, "0")
	if trimmed == "" {
		return out
	}
	for _, l := range gtinLengths {
		if len(trimmed) > l {
			continue
		}
		padded := strings.Repeat("0", l-len(trimmed)) + trimmed
		if padded != code {
			out = append(out, padded)
		}
	}
	return out
}

// InternalEAN13 builds an in-store EAN-13: the prefix 200 is reserved by GS1
// for internal use, followed by a 9-digit serial and the check digit.
func InternalEAN13(serial int64) string {
	if serial < 0 {
		serial = -serial
	}
	body := "200" + pad9(serial%1_000_000_000)
	return body + string(rune('0'+GTINCheckDigit(body)))
}

func pad9(n int64) string {
	b := []byte("000000000")
	for i := 8; i >= 0 && n > 0; i-- {
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b)
}
