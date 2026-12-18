package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Morraban-Grid/pukio/backend/internal/adapters/inbound/httpapi"
	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/security"
	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/sqlite"
	"github.com/Morraban-Grid/pukio/backend/internal/application"
)

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	db, err := sqlite.Open("file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	c := application.SystemClock{}
	hasher, tokens := security.BcryptHasher{Cost: bcrypt.MinCost}, security.RandomTokens{}
	pr, sr, rr := sqlite.NewProductRepository(db), sqlite.NewSaleRepository(db), sqlite.NewRefundRepository(db)
	ur, ss, tx := sqlite.NewUserRepository(db), sqlite.NewSessionRepository(db), sqlite.NewTxManager(db)
	users := application.NewUserService(ur, ss, hasher, c)
	if _, err := users.Bootstrap(t.Context(), application.BootstrapOptions{Demo: true}); err != nil {
		t.Fatal(err)
	}
	return httpapi.NewServer(httpapi.Deps{
		Products: application.NewProductService(pr, c),
		Sales:    application.NewSaleService(pr, sr, rr, tx, c),
		Refunds:  application.NewRefundService(pr, sr, rr, tx, c),
		Reports:  application.NewReportService(sqlite.NewReportRepository(db), c),
		Auth:     application.NewAuthService(ur, ss, hasher, tokens, c),
		Users:    users,
		Export:   application.NewExportService(pr, sqlite.NewExportRepository(db)),
		Settings: application.NewSettingsService(sqlite.NewSettingsRepository(db)),
	}, httpapi.Options{}).Handler()
}

// client keeps the session cookie like a browser would.
type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (c *client) do(method, path, body string) (int, map[string]any, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "pukio_session" {
			if ck.MaxAge < 0 {
				c.cookie = nil
			} else {
				c.cookie = ck
			}
		}
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec
}

func (c *client) code(method, path, body string) int {
	code, _, _ := c.do(method, path, body)
	return code
}

func login(t *testing.T, h http.Handler, user, pass string) *client {
	t.Helper()
	c := &client{t: t, h: h}
	if code, _, _ := c.do("POST", "/api/auth/login", fmt.Sprintf(`{"username":%q,"password":%q}`, user, pass)); code != 200 {
		t.Fatalf("login %s: %d", user, code)
	}
	return c
}

func id(m map[string]any, key string) string { return fmt.Sprint(int64(m[key].(float64))) }

func TestEveryProtectedRouteRequiresASession(t *testing.T) {
	h := newAPI(t)
	anon := &client{t: t, h: h}
	routes := [][2]string{
		{"GET", "/api/products"}, {"POST", "/api/products"}, {"GET", "/api/products/1"}, {"PUT", "/api/products/1"},
		{"DELETE", "/api/products/1"}, {"POST", "/api/sales"}, {"GET", "/api/sales"}, {"GET", "/api/sales/1"},
		{"POST", "/api/sales/1/refunds"}, {"GET", "/api/reports/summary"}, {"GET", "/api/users"},
		{"POST", "/api/users"}, {"PUT", "/api/users/1"}, {"GET", "/api/auth/me"}, {"POST", "/api/auth/logout"},
		{"POST", "/api/auth/password"}, {"GET", "/api/export/products.csv"}, {"GET", "/api/export/sales.csv"},
		{"GET", "/api/export/refunds.csv"},
	}
	for _, r := range routes {
		if code := anon.code(r[0], r[1], `{}`); code != 401 {
			t.Errorf("%s %s without session = %d, want 401", r[0], r[1], code)
		}
	}
	if code := anon.code("GET", "/api/health", ""); code != 200 {
		t.Fatal("health must be public")
	}
	if code, body, _ := anon.do("GET", "/api/nope", ""); code != 404 || body["error"] == nil {
		t.Fatalf("unknown api path: %d", code)
	}
}

func TestLoginCookieAndLogout(t *testing.T) {
	h := newAPI(t)
	c := &client{t: t, h: h}
	code, body, rec := c.do("POST", "/api/auth/login", `{"username":"admin","password":"admin123"}`)
	if code != 200 || body["role"] != "admin" {
		t.Fatalf("login: %d %v", code, body)
	}
	for _, leaked := range []string{"password", "passwordHash", "hash"} {
		if _, ok := body[leaked]; ok {
			t.Fatalf("response leaks %q", leaked)
		}
	}
	ck := rec.Result().Cookies()[0]
	if !ck.HttpOnly || ck.SameSite != http.SameSiteStrictMode || ck.Path != "/" || ck.MaxAge <= 0 {
		t.Fatalf("cookie flags: %+v", ck)
	}
	if strings.Contains(rec.Body.String(), ck.Value) {
		t.Fatal("the token must only travel in the cookie")
	}
	if code, me, _ := c.do("GET", "/api/auth/me", ""); code != 200 || me["username"] != "admin" {
		t.Fatalf("me: %d", code)
	}
	old := c.cookie
	if code := c.code("POST", "/api/auth/logout", ""); code != 204 {
		t.Fatalf("logout: %d", code)
	}
	stale := &client{t: t, h: h, cookie: old}
	if code := stale.code("GET", "/api/auth/me", ""); code != 401 {
		t.Fatalf("a logged-out cookie must stop working, got %d", code)
	}
}

func TestBadLoginsAndThrottle(t *testing.T) {
	h := newAPI(t)
	c := &client{t: t, h: h}
	_, b1, _ := c.do("POST", "/api/auth/login", `{"username":"admin","password":"nope"}`)
	_, b2, _ := c.do("POST", "/api/auth/login", `{"username":"ghost","password":"nope"}`)
	if b1["error"] != b2["error"] {
		t.Fatal("wrong password and unknown user must look the same")
	}
	for i := 0; i < 4; i++ {
		c.code("POST", "/api/auth/login", `{"username":"admin","password":"nope"}`)
	}
	code, _, rec := c.do("POST", "/api/auth/login", `{"username":"admin","password":"admin123"}`)
	if code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("throttle: %d", code)
	}
}

func TestRoleMatrix(t *testing.T) {
	h := newAPI(t)
	admin, cashier := login(t, h, "admin", "admin123"), login(t, h, "cashier", "cashier123")
	_, p, _ := admin.do("POST", "/api/products", `{"sku":"m-1","name":"Matrix","price":1000,"taxRateBp":1800,"stock":10}`)
	pid := id(p, "id")

	type row struct {
		method, path, body string
		cashier, admin     int
	}
	checkout := `{"items":[{"productId":` + pid + `,"quantity":1}],"payment":"card"}`
	rows := []row{
		{"GET", "/api/products", "", 200, 200},
		{"POST", "/api/products", `{"sku":"m-2","name":"Two","price":1,"stock":1}`, 403, 201},
		{"PUT", "/api/products/" + pid, `{"sku":"m-1","name":"Matrix","price":1100,"stock":10}`, 403, 200},
		{"GET", "/api/sales", "", 200, 200},
		{"POST", "/api/sales", checkout, 201, 201},
		{"GET", "/api/reports/summary", "", 403, 200},
		{"GET", "/api/users", "", 403, 200},
		{"POST", "/api/users", `{"username":"newbie","displayName":"N","password":"password1","role":"cashier"}`, 403, 201},
		{"PUT", "/api/users/1", `{"displayName":"Boss"}`, 403, 200},
		{"POST", "/api/sales/1/refunds", `{"items":[{"saleItemId":1,"quantity":1}],"reason":"x"}`, 403, -1},
		{"DELETE", "/api/products/" + pid, "", 403, 204},
	}
	// the cashier name is recorded on the sale
	if _, sale, _ := cashier.do("POST", "/api/sales", checkout); sale["cashierName"] != "Demo Cashier" {
		t.Fatalf("cashier name: %v", sale["cashierName"])
	}
	for _, r := range rows {
		if got := cashier.code(r.method, r.path, r.body); got != r.cashier {
			t.Errorf("cashier %s %s = %d, want %d", r.method, r.path, got, r.cashier)
		}
		if r.admin >= 0 {
			if got := admin.code(r.method, r.path, r.body); got != r.admin {
				t.Errorf("admin %s %s = %d, want %d", r.method, r.path, got, r.admin)
			}
		}
	}
}

func TestProductFlowAndConflicts(t *testing.T) {
	h := newAPI(t)
	admin := login(t, h, "admin", "admin123")
	code, p, _ := admin.do("POST", "/api/products", `{"sku":"x-1","name":"Widget","price":1000,"taxRateBp":1800,"stock":5}`)
	if code != 201 || p["sku"] != "X-1" {
		t.Fatalf("create: %d %v", code, p)
	}
	if code = admin.code("POST", "/api/products", `{"sku":"X-1","name":"Dup","price":1,"stock":1}`); code != 409 {
		t.Fatalf("duplicate sku: %d", code)
	}
	body := `{"items":[{"productId":` + id(p, "id") + `,"quantity":2}],"payment":"card"}`
	code, sale, _ := admin.do("POST", "/api/sales", body)
	if code != 201 || sale["total"].(float64) != 2360 || sale["status"] != "completed" {
		t.Fatalf("checkout: %d %v", code, sale)
	}
	body = `{"items":[{"productId":` + id(p, "id") + `,"quantity":4}],"payment":"card"}`
	if code = admin.code("POST", "/api/sales", body); code != 409 {
		t.Fatalf("insufficient stock: %d", code)
	}
}

func TestRefundFlow(t *testing.T) {
	h := newAPI(t)
	admin := login(t, h, "admin", "admin123")
	_, p, _ := admin.do("POST", "/api/products", `{"sku":"r-1","name":"Refundable","price":1000,"taxRateBp":1800,"stock":5}`)
	pid := id(p, "id")
	_, sale, _ := admin.do("POST", "/api/sales", `{"items":[{"productId":`+pid+`,"quantity":2}],"payment":"card","discountBp":1000}`)
	sid := id(sale, "id")
	itemID := id(sale["items"].([]any)[0].(map[string]any), "id")
	refund := func(qty int, restock bool) (int, map[string]any) {
		code, body, _ := admin.do("POST", "/api/sales/"+sid+"/refunds",
			fmt.Sprintf(`{"items":[{"saleItemId":%s,"quantity":%d}],"reason":"customer changed mind","restock":%t}`, itemID, qty, restock))
		return code, body
	}

	// worked example: 2 units, net 1800, tax 324 -> one unit refunds 900 + 162
	code, r1 := refund(1, true)
	if code != 201 || r1["total"].(float64) != 1062 || r1["method"] != "card" || r1["userName"] != "Demo Admin" {
		t.Fatalf("refund 1: %d %v", code, r1)
	}
	_, got, _ := admin.do("GET", "/api/sales/"+sid, "")
	if got["status"] != "partially_refunded" || len(got["refunds"].([]any)) != 1 || got["total"].(float64) != 2124 {
		t.Fatalf("sale after refund must keep its totals: %v", got)
	}
	_, prod, _ := admin.do("GET", "/api/products/"+pid, "")
	if prod["stock"].(float64) != 4 { // 5 - 2 sold + 1 restocked
		t.Fatalf("stock: %v", prod["stock"])
	}
	if code, _ = refund(5, true); code != 400 {
		t.Fatalf("over-refund must be 400, got %d", code)
	}
	if code, _ = refund(1, false); code != 201 {
		t.Fatalf("second refund: %d", code)
	}
	_, got, _ = admin.do("GET", "/api/sales/"+sid, "")
	if got["status"] != "refunded" {
		t.Fatalf("status: %v", got["status"])
	}
	if code, _ = refund(1, true); code != 409 {
		t.Fatalf("nothing left must be 409, got %d", code)
	}
	if code, _, _ := admin.do("POST", "/api/sales/"+sid+"/refunds", `{"items":[{"saleItemId":`+itemID+`,"quantity":1}],"reason":" "}`); code != 400 {
		t.Fatalf("reason required: %d", code)
	}
	_, prod, _ = admin.do("GET", "/api/products/"+pid, "")
	if prod["stock"].(float64) != 4 {
		t.Fatalf("stock must be unchanged by failed refunds / restock=false: %v", prod["stock"])
	}
	// the report nets the refunds out: sale 2124 - refunds 2124 = 0
	_, rep, _ := admin.do("GET", "/api/reports/summary?days=3", "")
	if rep["revenue"].(float64) != 0 || rep["refunded"].(float64) != 2124 || rep["salesCount"].(float64) != 1 {
		t.Fatalf("report: %v", rep)
	}
}

func TestUserManagementOverAPI(t *testing.T) {
	h := newAPI(t)
	admin := login(t, h, "admin", "admin123")
	code, u, _ := admin.do("POST", "/api/users", `{"username":"Maria","displayName":"Maria","password":"maria-pass","role":"cashier"}`)
	if code != 201 || u["username"] != "maria" {
		t.Fatalf("create: %d %v", code, u)
	}
	if code = admin.code("POST", "/api/users", `{"username":"maria","displayName":"X","password":"maria-pass","role":"cashier"}`); code != 409 {
		t.Fatalf("duplicate: %d", code)
	}
	if code = admin.code("POST", "/api/users", `{"username":"weak","displayName":"X","password":"123","role":"cashier"}`); code != 400 {
		t.Fatalf("weak password: %d", code)
	}
	adminID := "1"
	if code = admin.code("PUT", "/api/users/"+adminID, `{"role":"cashier"}`); code != 400 {
		t.Fatalf("self demotion: %d", code)
	}
	// a deactivated user's open session stops working immediately
	maria := login(t, h, "maria", "maria-pass")
	if code = maria.code("GET", "/api/auth/me", ""); code != 200 {
		t.Fatal("maria should be in")
	}
	if code = admin.code("PUT", "/api/users/"+id(u, "id"), `{"active":false}`); code != 200 {
		t.Fatal("deactivate")
	}
	if code = maria.code("GET", "/api/auth/me", ""); code != 401 {
		t.Fatalf("deactivated user's session must end, got %d", code)
	}
	// own password change
	if code = admin.code("POST", "/api/auth/password", `{"current":"wrong","new":"another-pass"}`); code != 400 {
		t.Fatalf("wrong current: %d", code)
	}
	if code = admin.code("POST", "/api/auth/password", `{"current":"admin123","new":"another-pass"}`); code != 204 {
		t.Fatalf("change password: %d", code)
	}
	login(t, h, "admin", "another-pass")
}

func TestCSVExport(t *testing.T) {
	h := newAPI(t)
	admin, cashier := login(t, h, "admin", "admin123"), login(t, h, "cashier", "cashier123")
	anon := &client{t: t, h: h}

	// permissions: admin only
	for _, path := range []string{"/api/export/products.csv", "/api/export/sales.csv", "/api/export/refunds.csv"} {
		if got := anon.code("GET", path, ""); got != 401 {
			t.Errorf("anonymous %s = %d", path, got)
		}
		if got := cashier.code("GET", path, ""); got != 403 {
			t.Errorf("cashier %s = %d", path, got)
		}
		if got := admin.code("GET", path, ""); got != 200 {
			t.Errorf("admin %s = %d", path, got)
		}
	}

	// data, including a formula-injection attempt and special characters
	_, p, _ := admin.do("POST", "/api/products", `{"sku":"csv-1","barcode":"2000000000015","name":"=HYPERLINK(\"http://evil\")","category":"Salt, fine","price":1062,"taxRateBp":1800,"stock":9}`)
	pid := id(p, "id")
	_, sale, _ := admin.do("POST", "/api/sales", `{"items":[{"productId":`+pid+`,"quantity":2}],"payment":"card","discountBp":1000}`)
	sid, item := id(sale, "id"), id(sale["items"].([]any)[0].(map[string]any), "id")
	if code := admin.code("POST", "/api/sales/"+sid+"/refunds", `{"items":[{"saleItemId":`+item+`,"quantity":1}],"reason":"+cmd, \"quoted\"","restock":true}`); code != 201 {
		t.Fatalf("refund: %d", code)
	}

	get := func(path string) (string, *httptest.ResponseRecorder) {
		_, _, rec := admin.do("GET", path, "")
		return rec.Body.String(), rec
	}

	body, rec := get("/api/export/products.csv")
	if rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" || rec.Header().Get("Content-Disposition") != `attachment; filename="pukio-products.csv"` {
		t.Fatalf("headers: %v", rec.Header())
	}
	if !strings.HasPrefix(body, "\xEF\xBB\xBF") {
		t.Fatal("UTF-8 BOM expected")
	}
	if !strings.Contains(body, "\r\n") || strings.Contains(strings.ReplaceAll(body, "\r\n", ""), "\n") {
		t.Fatal("CRLF line endings expected")
	}
	if !strings.HasPrefix(body, "\xEF\xBB\xBFsku,barcode,name,category,price,tax_rate_percent,stock,active,created_at\r\n") {
		t.Fatalf("header row: %q", body)
	}
	// formula neutralized and escaped; comma cell quoted; money and rate formatted; stock 9 - 2 sold + 1 refunded = 8
	if !strings.Contains(body, `CSV-1,2000000000015,"'=HYPERLINK(""http://evil"")","Salt, fine",10.62,18.00,8,true,`) {
		t.Fatalf("product row: %q", body)
	}

	body, rec = get("/api/export/sales.csv")
	if rec.Header().Get("Content-Disposition") != `attachment; filename="pukio-sales.csv"` {
		t.Fatalf("sales file name: %v", rec.Header())
	}
	// 2 x 10.62 = 21.24, 10% off = 2.12, net 19.12, 18% tax = 3.44, total 22.56, one unit refunded
	if !strings.Contains(body, `CSV-1`) || !strings.Contains(body, `,2,10.62,2.12,19.12,18.00,3.44,22.56,1`+"\r\n") || !strings.Contains(body, ",partially_refunded,") {
		t.Fatalf("sales row: %q", body)
	}
	if !strings.Contains(body, "sale_number,sale_date,cashier,payment,status,sku,product,quantity,unit_price,discount,net,tax_rate_percent,tax,line_total,refunded_quantity\r\n") {
		t.Fatalf("sales header: %q", body)
	}

	body, _ = get("/api/export/refunds.csv")
	// 1 unit: net 9.56, tax 1.72, total 11.28; reason is neutralized and quoted
	if !strings.Contains(body, `,1,9.56,1.72,11.28,"'+cmd, ""quoted""",true`+"\r\n") {
		t.Fatalf("refund row: %q", body)
	}

	// date range: filter, file name and validation
	today := time.Now().Format("2006-01-02")
	body, rec = get("/api/export/sales.csv?from=" + today + "&to=" + today)
	if !strings.Contains(body, "CSV-1") || rec.Header().Get("Content-Disposition") != `attachment; filename="pukio-sales-`+today+`_`+today+`.csv"` {
		t.Fatalf("today range: %v", rec.Header())
	}
	body, _ = get("/api/export/sales.csv?to=2000-01-01")
	if strings.Contains(body, "CSV-1") {
		t.Fatal("old range must exclude today's sale")
	}
	for _, bad := range []string{"?from=yesterday", "?to=31/12/2026", "?from=2026-02-01&to=2026-01-01"} {
		if code := admin.code("GET", "/api/export/sales.csv"+bad, ""); code != 400 {
			t.Errorf("%s = %d, want 400", bad, code)
		}
		if code := admin.code("GET", "/api/export/refunds.csv"+bad, ""); code != 400 {
			t.Errorf("refunds %s = %d, want 400", bad, code)
		}
	}
}

func TestReportRangeParameters(t *testing.T) {
	h := newAPI(t)
	admin := login(t, h, "admin", "admin123")
	_, p, _ := admin.do("POST", "/api/products", `{"sku":"rr-1","name":"Ranged","price":1000,"taxRateBp":0,"stock":50}`)
	admin.do("POST", "/api/sales", `{"items":[{"productId":`+id(p, "id")+`,"quantity":2}],"payment":"card"}`)

	today := time.Now().Format("2006-01-02")
	week := time.Now().AddDate(0, 0, -6).Format("2006-01-02")

	// default: last 7 days, with the effective range in the response
	_, def, _ := admin.do("GET", "/api/reports/summary", "")
	if def["from"] != week || def["to"] != today || def["days"].(float64) != 7 || def["revenue"].(float64) != 2000 {
		t.Fatalf("default: %v", def)
	}
	_, three, _ := admin.do("GET", "/api/reports/summary?days=3", "")
	if three["days"].(float64) != 3 || len(three["daily"].([]any)) != 3 {
		t.Fatalf("days=3: %v", three)
	}
	// from/to win over days
	_, rg, _ := admin.do("GET", "/api/reports/summary?from="+today+"&to="+today+"&days=30", "")
	if rg["days"].(float64) != 1 || rg["from"] != today || rg["salesCount"].(float64) != 1 || len(rg["daily"].([]any)) != 1 {
		t.Fatalf("range: %v", rg)
	}
	_, old, _ := admin.do("GET", "/api/reports/summary?from=2020-01-01&to=2020-01-31", "")
	if old["days"].(float64) != 31 || old["salesCount"].(float64) != 0 || old["revenue"].(float64) != 0 || len(old["daily"].([]any)) != 31 {
		t.Fatalf("empty range: %v", old)
	}
	for _, bad := range []string{"?from=" + today, "?to=" + today, "?from=nope&to=" + today, "?from=2026-02-01&to=2026-01-01", "?from=2020-01-01&to=2022-01-01"} {
		code, body, _ := admin.do("GET", "/api/reports/summary"+bad, "")
		if code != 400 || body["error"] == nil {
			t.Errorf("%s = %d %v, want 400 with a message", bad, code, body)
		}
	}
}

func TestBarcodeAPI(t *testing.T) {
	h := newAPI(t)
	admin, cashier := login(t, h, "admin", "admin123"), login(t, h, "cashier", "cashier123")
	anon := &client{t: t, h: h}

	code, p, _ := admin.do("POST", "/api/products", `{"sku":"bc-1","barcode":" 036000291452 ","name":"Scanned","price":500,"taxRateBp":0,"stock":4}`)
	if code != 201 || p["barcode"] != "036000291452" {
		t.Fatalf("create: %d %v", code, p)
	}
	if code = admin.code("POST", "/api/products", `{"sku":"bc-2","barcode":"0036000291452","name":"Same GTIN","price":1,"stock":1}`); code != 409 {
		t.Fatalf("equivalent GTIN must conflict: %d", code)
	}
	code, body, _ := admin.do("POST", "/api/products", `{"sku":"bc-3","barcode":"5901234123458","name":"Typo","price":1,"stock":1}`)
	if code != 400 || body["error"] != "invalid barcode check digit" {
		t.Fatalf("check digit: %d %v", code, body)
	}

	// any signed-in user can look a product up; anonymous cannot
	if code = anon.code("GET", "/api/products/by-barcode/036000291452", ""); code != 401 {
		t.Fatalf("anonymous: %d", code)
	}
	for _, c := range []string{"036000291452", "0036000291452", "036000291452%20"} {
		code, got, _ := cashier.do("GET", "/api/products/by-barcode/"+c, "")
		if code != 200 || got["sku"] != "BC-1" {
			t.Errorf("lookup %q: %d %v", c, code, got)
		}
	}
	for _, c := range []string{"9999999999999", "x", "0000"} {
		if code = cashier.code("GET", "/api/products/by-barcode/"+c, ""); code != 404 {
			t.Errorf("lookup %q = %d, want 404", c, code)
		}
	}
	// the route does not shadow ids
	if code, got, _ := cashier.do("GET", "/api/products/"+id(p, "id"), ""); code != 200 || got["barcode"] != "036000291452" {
		t.Fatalf("by id: %d", code)
	}
	// search by barcode
	if code := cashier.code("GET", "/api/products?search=0291", ""); code != 200 {
		t.Fatal("search")
	}
	// deactivated products are no longer found
	admin.code("DELETE", "/api/products/"+id(p, "id"), "")
	if code = cashier.code("GET", "/api/products/by-barcode/036000291452", ""); code != 404 {
		t.Fatalf("inactive: %d", code)
	}
}

func TestSettingsAPI(t *testing.T) {
	h := newAPI(t)
	admin, cashier := login(t, h, "admin", "admin123"), login(t, h, "cashier", "cashier123")
	anon := &client{t: t, h: h}

	if code := anon.code("GET", "/api/settings", ""); code != 401 {
		t.Fatalf("anonymous read: %d", code)
	}
	code, got, _ := cashier.do("GET", "/api/settings", "")
	if code != 200 || got["name"] == "" {
		t.Fatalf("cashier read: %d %v", code, got)
	}
	body := `{"name":" Corner Shop ","address":"1 Main St\r\nTown","phone":"555","taxId":"T-1","footer":"Bye"}`
	if code = cashier.code("PUT", "/api/settings", body); code != 403 {
		t.Fatalf("cashier write: %d", code)
	}
	code, got, _ = admin.do("PUT", "/api/settings", body)
	if code != 200 || got["name"] != "Corner Shop" || got["address"] != "1 Main St\nTown" || got["taxId"] != "T-1" {
		t.Fatalf("admin write: %d %v", code, got)
	}
	if _, got, _ = cashier.do("GET", "/api/settings", ""); got["footer"] != "Bye" {
		t.Fatalf("persisted: %v", got)
	}
	if code = admin.code("PUT", "/api/settings", `{"name":"  "}`); code != 400 {
		t.Fatalf("blank name: %d", code)
	}
}

func TestReportComparisonAPI(t *testing.T) {
	h := newAPI(t)
	admin, cashier := login(t, h, "admin", "admin123"), login(t, h, "cashier", "cashier123")
	_, p, _ := admin.do("POST", "/api/products", `{"sku":"cp-1","name":"Compared","price":1000,"taxRateBp":1800,"stock":50}`)
	admin.do("POST", "/api/sales", `{"items":[{"productId":`+id(p, "id")+`,"quantity":2}],"payment":"card"}`)

	today := time.Now().Format("2006-01-02")
	prevFrom := time.Now().AddDate(0, 0, -13).Format("2006-01-02")
	prevTo := time.Now().AddDate(0, 0, -7).Format("2006-01-02")

	_, plain, _ := admin.do("GET", "/api/reports/summary", "")
	if v, ok := plain["previous"]; !ok || v != nil {
		t.Fatalf("no comparison requested -> previous is null: %v", v)
	}
	_, cmp, _ := admin.do("GET", "/api/reports/summary?compare=previous", "")
	prev, _ := cmp["previous"].(map[string]any)
	if prev == nil || prev["from"] != prevFrom || prev["to"] != prevTo || prev["days"].(float64) != 7 {
		t.Fatalf("previous range: %v", cmp["previous"])
	}
	if d, _ := prev["daily"].([]any); len(d) != 7 {
		t.Fatalf("previous has its own zero-filled daily series: %v", prev["daily"])
	}
	if prev["revenue"].(float64) != 0 || prev["salesCount"].(float64) != 0 {
		t.Fatalf("nothing was sold before: %v", prev)
	}
	if cmp["revenue"] != plain["revenue"] || cmp["to"] != today {
		t.Fatalf("the comparison never changes the main period")
	}
	// the previous figures equal a separate request for those dates
	_, sep, _ := admin.do("GET", "/api/reports/summary?from="+prevFrom+"&to="+prevTo, "")
	for _, k := range []string{"revenue", "subtotal", "tax", "discount", "refunded", "refundCount", "salesCount", "avgTicket"} {
		if prev[k] != sep[k] {
			t.Errorf("%s: %v != %v", k, prev[k], sep[k])
		}
	}
	// a period that sits right after the sale sees it as "previous"
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	_, after, _ := admin.do("GET", "/api/reports/summary?from="+tomorrow+"&to="+tomorrow+"&compare=previous", "")
	if a := after["previous"].(map[string]any); a["to"] != today || a["salesCount"].(float64) != 1 || a["revenue"].(float64) != 2360 {
		t.Fatalf("yesterday's figures: %v", a)
	}
	if code := admin.code("GET", "/api/reports/summary?compare=last-year", ""); code != 400 {
		t.Fatalf("invalid compare: %d", code)
	}
	// same period last year: the same dates one year earlier, nothing was sold then
	lastYear := time.Now().AddDate(-1, 0, 0)
	_, yoy, _ := admin.do("GET", "/api/reports/summary?from="+today+"&to="+today+"&compare=year", "")
	py, _ := yoy["previous"].(map[string]any)
	if py == nil || py["from"] != py["to"] || py["salesCount"].(float64) != 0 || len(py["daily"].([]any)) != 1 {
		t.Fatalf("year comparison: %v", yoy["previous"])
	}
	if want := lastYear.Format("2006-01-02"); py["from"] != want && time.Now().Month() != time.February {
		t.Fatalf("previous = %v, want %s", py["from"], want)
	}
	if yoy["revenue"].(float64) != 2360 {
		t.Fatalf("the main period is unchanged: %v", yoy["revenue"])
	}
	if code := cashier.code("GET", "/api/reports/summary?compare=previous", ""); code != 403 {
		t.Fatalf("cashiers cannot read reports: %d", code)
	}
}

// A user who must change their password reaches only me, logout and password (FR-151).
func TestMustChangePasswordRestrictsTheSession(t *testing.T) {
	h := newAPI(t)
	admin := login(t, h, "admin", "admin123")

	// created by an admin: restricted by default, the flag is visible to admins
	code, u, _ := admin.do("POST", "/api/users", `{"username":"temp","displayName":"Temp","password":"temp-pass-1","role":"admin"}`)
	if code != 201 || u["mustChangePassword"] != true {
		t.Fatalf("create: %d %v", code, u)
	}
	// opting out is possible
	if code, v, _ := admin.do("POST", "/api/users", `{"username":"free","displayName":"Free","password":"free-pass-1","role":"cashier","mustChangePassword":false}`); code != 201 || v["mustChangePassword"] != false {
		t.Fatalf("opt out: %d %v", code, v)
	}
	if code := login(t, h, "free", "free-pass-1").code("GET", "/api/products", ""); code != 200 {
		t.Fatalf("a user without the flag works normally: %d", code)
	}

	temp := &client{t: t, h: h}
	code, me, _ := temp.do("POST", "/api/auth/login", `{"username":"temp","password":"temp-pass-1"}`)
	if code != 200 || me["mustChangePassword"] != true {
		t.Fatalf("login: %d %v", code, me)
	}
	// even an admin gets 403 everywhere else, with a clear message
	for _, r := range [][2]string{
		{"GET", "/api/products"}, {"POST", "/api/products"}, {"GET", "/api/products/1"}, {"PUT", "/api/products/1"},
		{"DELETE", "/api/products/1"}, {"GET", "/api/products/by-barcode/123456"}, {"POST", "/api/sales"}, {"GET", "/api/sales"},
		{"GET", "/api/sales/1"}, {"POST", "/api/sales/1/refunds"}, {"GET", "/api/reports/summary"}, {"GET", "/api/users"},
		{"POST", "/api/users"}, {"PUT", "/api/users/1"}, {"GET", "/api/settings"}, {"PUT", "/api/settings"},
		{"GET", "/api/export/products.csv"}, {"GET", "/api/export/sales.csv"}, {"GET", "/api/export/refunds.csv"},
	} {
		code, body, _ := temp.do(r[0], r[1], `{}`)
		if code != 403 || body["error"] != "you must change your password first" {
			t.Errorf("%s %s = %d %v, want 403 with the password message", r[0], r[1], code, body)
		}
	}
	if code, body, _ := temp.do("GET", "/api/auth/me", ""); code != 200 || body["mustChangePassword"] != true {
		t.Fatalf("me: %d %v", code, body)
	}
	// wrong current, same password and weak password are refused and keep the restriction
	for _, b := range []string{
		`{"current":"nope","new":"brand-new-pass"}`, `{"current":"temp-pass-1","new":"temp-pass-1"}`, `{"current":"temp-pass-1","new":"short"}`,
	} {
		if code := temp.code("POST", "/api/auth/password", b); code != 400 {
			t.Errorf("%s = %d, want 400", b, code)
		}
	}
	if code := temp.code("GET", "/api/products", ""); code != 403 {
		t.Fatalf("still restricted: %d", code)
	}
	// a valid change lifts it; the session survives
	if code := temp.code("POST", "/api/auth/password", `{"current":"temp-pass-1","new":"brand-new-pass"}`); code != 204 && code != 200 {
		t.Fatalf("change: %d", code)
	}
	if code, body, _ := temp.do("GET", "/api/auth/me", ""); code != 200 || body["mustChangePassword"] != false {
		t.Fatalf("flag cleared: %d %v", code, body)
	}
	if code := temp.code("GET", "/api/users", ""); code != 200 {
		t.Fatalf("admin works after the change: %d", code)
	}

	// an admin reset makes it temporary again; logout always works while restricted
	if code := admin.code("PUT", "/api/users/"+id(u, "id"), `{"newPassword":"reset-pass-123"}`); code != 200 {
		t.Fatalf("reset: %d", code)
	}
	again := login(t, h, "temp", "reset-pass-123")
	if code := again.code("GET", "/api/products", ""); code != 403 {
		t.Fatalf("restricted after a reset: %d", code)
	}
	if code := again.code("POST", "/api/auth/logout", ""); code != 204 && code != 200 {
		t.Fatalf("logout while restricted: %d", code)
	}
	if code := again.code("GET", "/api/auth/me", ""); code != 401 {
		t.Fatalf("logged out: %d", code)
	}
	// the admin's own session is never affected by resetting someone else
	if code := admin.code("GET", "/api/users", ""); code != 200 {
		t.Fatalf("admin unaffected: %d", code)
	}
	// demo users are not restricted
	if code := login(t, h, "cashier", "cashier123").code("GET", "/api/products", ""); code != 200 {
		t.Fatalf("demo cashier: %d", code)
	}
}
