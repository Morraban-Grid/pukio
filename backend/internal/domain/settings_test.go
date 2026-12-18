package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestStoreSettingsValidation(t *testing.T) {
	ok := StoreSettings{Name: "  Shop \n", Address: "1 Main St \r\n Town\r\n", Phone: " 555 ", TaxID: "X-1", Footer: " Thanks "}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	if ok.Name != "Shop" || ok.Address != "1 Main St\nTown" || ok.Phone != "555" || ok.Footer != "Thanks" {
		t.Fatalf("normalization: %+v", ok)
	}
	long := func(n int) string { return strings.Repeat("a", n) }
	bad := []StoreSettings{
		{Name: ""}, {Name: "  "}, {Name: long(61)}, {Name: "A", Address: long(201)}, {Name: "A", Phone: long(31)},
		{Name: "A", TaxID: long(31)}, {Name: "A", Footer: long(121)}, {Name: "A", Phone: "1\n2"}, {Name: "A", Footer: "x\ty"},
	}
	for i, b := range bad {
		if err := b.Validate(); !errors.Is(err, ErrValidation) {
			t.Errorf("case %d must be invalid: %v", i, err)
		}
	}
	edge := StoreSettings{Name: long(60), Address: long(200)}
	if err := edge.Validate(); err != nil {
		t.Fatalf("limits are inclusive: %v", err)
	}
}
