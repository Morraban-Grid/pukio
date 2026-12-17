package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Morraban-Grid/pukio/backend/internal/adapters/inbound/httpapi"
	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/sqlite"
	"github.com/Morraban-Grid/pukio/backend/internal/application"
)

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	db, err := sqlite.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	c := application.SystemClock{}
	pr, sr := sqlite.NewProductRepository(db), sqlite.NewSaleRepository(db)
	return httpapi.NewServer(
		application.NewProductService(pr, c),
		application.NewSaleService(pr, sr, sqlite.NewTxManager(db), c),
		application.NewReportService(sqlite.NewReportRepository(db), c),
	).Handler("")
}

func call(h http.Handler, method, path, body string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestProductAndCheckoutFlow(t *testing.T) {
	h := newAPI(t)
	code, p := call(h, "POST", "/api/products", `{"sku":"x-1","name":"Widget","price":1000,"taxRateBp":1800,"stock":5}`)
	if code != 201 || p["sku"] != "X-1" {
		t.Fatalf("create: %d %v", code, p)
	}
	if code, _ = call(h, "POST", "/api/products", `{"sku":"X-1","name":"Dup","price":1,"stock":1}`); code != 409 {
		t.Fatalf("duplicate sku should be 409, got %d", code)
	}
	id := int(p["id"].(float64))
	body := `{"items":[{"productId":` + itoa(id) + `,"quantity":2}],"payment":"card"}`
	code, sale := call(h, "POST", "/api/sales", body)
	if code != 201 || sale["total"].(float64) != 2360 || sale["tax"].(float64) != 360 {
		t.Fatalf("checkout: %d %v", code, sale)
	}
	// 3 left: buying 4 must fail and leave stock untouched.
	body = `{"items":[{"productId":` + itoa(id) + `,"quantity":4}],"payment":"card"}`
	if code, _ = call(h, "POST", "/api/sales", body); code != 409 {
		t.Fatalf("expected 409, got %d", code)
	}
	_, p = call(h, "GET", "/api/products/"+itoa(id), "")
	if p["stock"].(float64) != 3 {
		t.Fatalf("stock = %v", p["stock"])
	}
	code, rep := call(h, "GET", "/api/reports/summary?days=3", "")
	if code != 200 || rep["salesCount"].(float64) != 1 {
		t.Fatalf("report: %d %v", code, rep)
	}
	if code, _ = call(h, "DELETE", "/api/products/"+itoa(id), ""); code != 204 {
		t.Fatalf("delete: %d", code)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }
