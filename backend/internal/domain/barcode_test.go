package domain

import (
	"errors"
	"testing"
)

func TestGTINCheckDigits(t *testing.T) {
	valid := []string{
		"5901234123457",  // EAN-13
		"036000291452",   // UPC-A
		"96385074",       // EAN-8
		"00012345678905", // GTIN-14
		"4006381333931",  // EAN-13 (a well known example)
	}
	for _, c := range valid {
		if !ValidGTIN(c) {
			t.Errorf("%s should be valid", c)
		}
	}
	for _, c := range []string{"5901234123458", "036000291453", "96385075", "123", "59012341234a7", ""} {
		if ValidGTIN(c) {
			t.Errorf("%q should be invalid", c)
		}
	}
	if GTINCheckDigit("590123412345") != 7 {
		t.Fatal("check digit")
	}
}

func TestValidateBarcode(t *testing.T) {
	for _, ok := range []string{"5901234123457", "ABC-1234", "1234", "0123456789", "A-B-C-D", "SKU20260001"} {
		if err := ValidateBarcode(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"123", "has space", "ünïcode1", "5901234123458", "with_underscore", "A", "12345678901234567890123456789012345"} {
		if err := ValidateBarcode(bad); !errors.Is(err, ErrValidation) {
			t.Errorf("%q should be a validation error, got %v", bad, err)
		}
	}
	// a 10-digit numeric code has no GTIN format, so it is an internal code without a check digit
	if ValidateBarcode("1234567890") != nil {
		t.Fatal("10 digits is an internal code")
	}
	if err := ValidateBarcode("5901234123458"); err == nil || err.Error() != "invalid barcode check digit" {
		t.Fatalf("message: %v", err)
	}
}

func TestBarcodeVariants(t *testing.T) {
	has := func(list []string, want string) bool {
		for _, s := range list {
			if s == want {
				return true
			}
		}
		return false
	}
	v := BarcodeVariants("036000291452") // UPC-A
	if v[0] != "036000291452" || !has(v, "0036000291452") || !has(v, "00036000291452") {
		t.Fatalf("UPC-A variants: %v", v)
	}
	v = BarcodeVariants("0036000291452") // the same GTIN as EAN-13
	if !has(v, "036000291452") {
		t.Fatalf("EAN-13 must reach UPC-A: %v", v)
	}
	if v := BarcodeVariants("abc-1234"); len(v) != 1 || v[0] != "ABC-1234" {
		t.Fatalf("alphanumeric codes are normalized only: %v", v)
	}
	if v := BarcodeVariants("0000"); len(v) != 1 {
		t.Fatalf("all zeros: %v", v)
	}
	for _, c := range []string{"5901234123457", "96385074"} {
		for _, x := range BarcodeVariants(c) {
			if len(x) != len(c) && !isDigits(x) {
				t.Fatalf("variant %q of %q", x, c)
			}
			if hasGTINLength(x) && !ValidGTIN(x) {
				t.Fatalf("a variant of a valid GTIN must keep a valid check digit: %q", x)
			}
		}
	}
}

func TestInternalEAN13(t *testing.T) {
	for _, n := range []int64{0, 1, 2, 15, 123456789, 999999999} {
		c := InternalEAN13(n)
		if len(c) != 13 || c[:3] != "200" || !ValidGTIN(c) {
			t.Errorf("InternalEAN13(%d) = %q", n, c)
		}
	}
	if InternalEAN13(1) != "2000000000015" {
		t.Fatalf("got %s", InternalEAN13(1))
	}
	if InternalEAN13(1) == InternalEAN13(2) {
		t.Fatal("different serials, different codes")
	}
}

func TestProductNormalizesBarcode(t *testing.T) {
	p := Product{SKU: "a", Name: "b", Barcode: " abc-1234 "}
	if err := p.Validate(); err != nil || p.Barcode != "ABC-1234" {
		t.Fatalf("%v %q", err, p.Barcode)
	}
	empty := Product{SKU: "a", Name: "b", Barcode: "   "}
	if err := empty.Validate(); err != nil || empty.Barcode != "" {
		t.Fatal("empty barcode is allowed")
	}
	bad := Product{SKU: "a", Name: "b", Barcode: "5901234123458"}
	if !errors.Is(bad.Validate(), ErrValidation) {
		t.Fatal("bad check digit must fail")
	}
}
