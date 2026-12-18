package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

const sessionCookie = "pukio_session"

// Deps are the inbound ports the HTTP adapter drives.
type Deps struct {
	Products application.ProductUseCases
	Sales    application.SaleUseCases
	Refunds  application.RefundUseCases
	Reports  application.ReportUseCases
	Auth     application.AuthUseCases
	Users    application.UserUseCases
	Export   application.ExportUseCases
	Settings application.SettingsUseCases
}

type Options struct {
	StaticDir    string // built SPA to serve for non-API paths
	SecureCookie bool   // set the Secure flag (use behind HTTPS)
}

type Server struct {
	Deps
	opts Options
}

func NewServer(d Deps, o Options) *Server { return &Server{Deps: d, opts: o} }

type ctxKey struct{}

func currentUser(ctx context.Context) domain.User {
	u, _ := ctx.Value(ctxKey{}).(domain.User)
	return u
}

// Handler returns the API router. Every /api route except health and login
// requires a session; role checks are declared next to each route.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	anyUser := func(h http.HandlerFunc) http.Handler { return s.authenticate(h, false) }
	adminOnly := func(h http.HandlerFunc) http.Handler { return s.authenticate(requireAdmin(h), false) }
	// The few routes a user who must change their password may still use (FR-151).
	pendingOK := func(h http.HandlerFunc) http.Handler { return s.authenticate(h, true) }

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.Handle("POST /api/auth/logout", pendingOK(s.logout))
	mux.Handle("GET /api/auth/me", pendingOK(s.me))
	mux.Handle("POST /api/auth/password", pendingOK(s.changePassword))

	mux.Handle("GET /api/products", anyUser(s.listProducts))
	mux.Handle("GET /api/products/{id}", anyUser(s.getProduct))
	mux.Handle("GET /api/products/by-barcode/{code}", anyUser(s.getProductByBarcode))
	mux.Handle("POST /api/products", adminOnly(s.createProduct))
	mux.Handle("PUT /api/products/{id}", adminOnly(s.updateProduct))
	mux.Handle("DELETE /api/products/{id}", adminOnly(s.deleteProduct))

	mux.Handle("POST /api/sales", anyUser(s.checkout))
	mux.Handle("GET /api/sales", anyUser(s.listSales))
	mux.Handle("GET /api/sales/{id}", anyUser(s.getSale))
	mux.Handle("POST /api/sales/{id}/refunds", adminOnly(s.refundSale))

	mux.Handle("GET /api/reports/summary", adminOnly(s.summary))

	mux.Handle("GET /api/users", adminOnly(s.listUsers))
	mux.Handle("POST /api/users", adminOnly(s.createUser))
	mux.Handle("PUT /api/users/{id}", adminOnly(s.updateUser))

	mux.Handle("GET /api/settings", anyUser(s.getSettings))
	mux.Handle("PUT /api/settings", adminOnly(s.updateSettings))

	mux.Handle("GET /api/export/products.csv", adminOnly(s.exportProducts))
	mux.Handle("GET /api/export/sales.csv", adminOnly(s.exportSales))
	mux.Handle("GET /api/export/refunds.csv", adminOnly(s.exportRefunds))

	// Unknown API paths must not fall through to the SPA.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	})
	if s.opts.StaticDir != "" {
		mux.Handle("/", spa(s.opts.StaticDir))
	}
	return securityHeaders(mux)
}

// ---- middleware ----

func (s *Server) authenticate(next http.Handler, allowPasswordChangePending bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			writeError(w, domain.ErrUnauthenticated)
			return
		}
		user, err := s.Auth.Authenticate(r.Context(), c.Value)
		if err != nil {
			s.clearCookie(w)
			writeError(w, err)
			return
		}
		if user.MustChangePassword && !allowPasswordChangePending {
			writeError(w, domain.ErrPasswordChangeRequired)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, user)))
	})
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !currentUser(r.Context()).IsAdmin() {
			writeError(w, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// ---- auth ----

func (s *Server) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, Secure: s.opts.SecureCookie,
		MaxAge: int(application.SessionTTL.Seconds())})
}

func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, Secure: s.opts.SecureCookie, MaxAge: -1})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var dto loginDTO
	if !decode(w, r, &dto) {
		return
	}
	token, user, err := s.Auth.Login(r.Context(), dto.Username, dto.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	s.setCookie(w, token)
	writeJSON(w, http.StatusOK, toUserDTO(user))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.Auth.Logout(r.Context(), c.Value); err != nil {
			writeError(w, err)
			return
		}
	}
	s.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toUserDTO(currentUser(r.Context())))
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var dto passwordDTO
	if !decode(w, r, &dto) {
		return
	}
	c, _ := r.Cookie(sessionCookie)
	if err := s.Auth.ChangePassword(r.Context(), currentUser(r.Context()).ID, c.Value, dto.Current, dto.New); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- users ----

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	list, err := s.Users.List(r.Context())
	out := make([]userDTO, 0, len(list))
	for _, u := range list {
		out = append(out, toUserDTO(u))
	}
	respond(w, out, err, http.StatusOK)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var dto createUserDTO
	if !decode(w, r, &dto) {
		return
	}
	u, err := s.Users.Create(r.Context(), application.CreateUserCommand{Username: dto.Username,
		DisplayName: dto.DisplayName, Password: dto.Password, Role: domain.Role(dto.Role),
		MustChangePassword: dto.MustChangePassword == nil || *dto.MustChangePassword})
	respond(w, toUserDTO(u), err, http.StatusCreated)
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var dto updateUserDTO
	if !decode(w, r, &dto) {
		return
	}
	cmd := application.UpdateUserCommand{ID: id, DisplayName: dto.DisplayName, Active: dto.Active, NewPassword: dto.NewPassword}
	if dto.Role != nil {
		role := domain.Role(*dto.Role)
		cmd.Role = &role
	}
	u, err := s.Users.Update(r.Context(), currentUser(r.Context()).ID, cmd)
	respond(w, toUserDTO(u), err, http.StatusOK)
}

// ---- products ----

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ps, err := s.Products.List(r.Context(), application.ProductFilter{Search: q.Get("search"), Category: q.Get("category")})
	respond(w, toProductDTOs(ps), err, http.StatusOK)
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var dto productDTO
	if !decode(w, r, &dto) {
		return
	}
	p, err := s.Products.Create(r.Context(), dto.toDomain())
	respond(w, toProductDTO(p), err, http.StatusCreated)
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := s.Products.Get(r.Context(), id)
	respond(w, toProductDTO(p), err, http.StatusOK)
}

func (s *Server) getProductByBarcode(w http.ResponseWriter, r *http.Request) {
	p, err := s.Products.GetByBarcode(r.Context(), r.PathValue("code"))
	respond(w, toProductDTO(p), err, http.StatusOK)
}

func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var dto productDTO
	if !decode(w, r, &dto) {
		return
	}
	dto.ID = id
	p, err := s.Products.Update(r.Context(), dto.toDomain())
	respond(w, toProductDTO(p), err, http.StatusOK)
}

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.Products.Deactivate(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- sales ----

func (s *Server) checkout(w http.ResponseWriter, r *http.Request) {
	var dto checkoutDTO
	if !decode(w, r, &dto) {
		return
	}
	cmd := application.CheckoutCommand{Payment: domain.PaymentMethod(dto.Payment),
		DiscountBP: dto.DiscountBP, Tendered: domain.Money(dto.Tendered), Cashier: currentUser(r.Context())}
	for _, it := range dto.Items {
		cmd.Items = append(cmd.Items, application.CheckoutItem{ProductID: it.ProductID, Quantity: it.Quantity})
	}
	sale, err := s.Sales.Checkout(r.Context(), cmd)
	respond(w, toSaleDTO(sale), err, http.StatusCreated)
}

func (s *Server) listSales(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := s.Sales.List(r.Context(), limit)
	out := make([]saleDTO, 0, len(list))
	for _, sale := range list {
		out = append(out, toSaleDTO(sale))
	}
	respond(w, out, err, http.StatusOK)
}

func (s *Server) getSale(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	sale, err := s.Sales.Get(r.Context(), id)
	respond(w, toSaleDTO(sale), err, http.StatusOK)
}

func (s *Server) refundSale(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var dto refundRequestDTO
	if !decode(w, r, &dto) {
		return
	}
	cmd := application.RefundCommand{SaleID: id, Reason: dto.Reason, Restock: dto.Restock, User: currentUser(r.Context())}
	for _, l := range dto.Items {
		cmd.Lines = append(cmd.Lines, domain.RefundLine{SaleItemID: l.SaleItemID, Quantity: l.Quantity})
	}
	rf, err := s.Refunds.Refund(r.Context(), cmd)
	respond(w, toRefundDTO(rf), err, http.StatusCreated)
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	days, _ := strconv.Atoi(q.Get("days"))
	rep, err := s.Reports.Summary(r.Context(), application.ReportQuery{From: q.Get("from"), To: q.Get("to"), Days: days, Compare: q.Get("compare")})
	respond(w, toReportDTO(rep), err, http.StatusOK)
}

// ---- settings ----

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	st, err := s.Settings.Get(r.Context())
	respond(w, toSettingsDTO(st), err, http.StatusOK)
}

func (s *Server) updateSettings(w http.ResponseWriter, r *http.Request) {
	var dto settingsDTO
	if !decode(w, r, &dto) {
		return
	}
	st, err := s.Settings.Update(r.Context(), domain.StoreSettings{Name: dto.Name, Address: dto.Address,
		Phone: dto.Phone, TaxID: dto.TaxID, Footer: dto.Footer})
	respond(w, toSettingsDTO(st), err, http.StatusOK)
}

// ---- helpers ----

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return false
	}
	return true
}

func respond(w http.ResponseWriter, body any, err error, status int) {
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, status, body)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrValidation):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrUnauthenticated):
		status = http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInsufficientStock):
		status = http.StatusConflict
	case errors.Is(err, domain.ErrTooManyAttempts):
		status = http.StatusTooManyRequests
		w.Header().Set("Retry-After", "60")
	}
	msg := err.Error()
	if status == http.StatusInternalServerError {
		log.Printf("internal error: %v", err)
		msg = "internal server error"
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
