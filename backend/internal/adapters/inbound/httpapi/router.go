package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type Server struct {
	products application.ProductUseCases
	sales    application.SaleUseCases
	reports  application.ReportUseCases
}

func NewServer(p application.ProductUseCases, s application.SaleUseCases, r application.ReportUseCases) *Server {
	return &Server{products: p, sales: s, reports: r}
}

// Handler returns the API router. If staticDir is not empty the built SPA is
// served for every non-API path.
func (s *Server) Handler(staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/products", s.listProducts)
	mux.HandleFunc("POST /api/products", s.createProduct)
	mux.HandleFunc("GET /api/products/{id}", s.getProduct)
	mux.HandleFunc("PUT /api/products/{id}", s.updateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", s.deleteProduct)
	mux.HandleFunc("POST /api/sales", s.checkout)
	mux.HandleFunc("GET /api/sales", s.listSales)
	mux.HandleFunc("GET /api/sales/{id}", s.getSale)
	mux.HandleFunc("GET /api/reports/summary", s.summary)
	if staticDir != "" {
		mux.Handle("/", spa(staticDir))
	}
	return cors(mux)
}

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ps, err := s.products.List(r.Context(), application.ProductFilter{Search: q.Get("search"), Category: q.Get("category")})
	respond(w, toProductDTOs(ps), err, http.StatusOK)
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var dto productDTO
	if !decode(w, r, &dto) {
		return
	}
	p, err := s.products.Create(r.Context(), dto.toDomain())
	respond(w, toProductDTO(p), err, http.StatusCreated)
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := s.products.Get(r.Context(), id)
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
	p, err := s.products.Update(r.Context(), dto.toDomain())
	respond(w, toProductDTO(p), err, http.StatusOK)
}

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.products.Deactivate(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) checkout(w http.ResponseWriter, r *http.Request) {
	var dto checkoutDTO
	if !decode(w, r, &dto) {
		return
	}
	cmd := application.CheckoutCommand{Payment: domain.PaymentMethod(dto.Payment),
		DiscountBP: dto.DiscountBP, Tendered: domain.Money(dto.Tendered)}
	for _, it := range dto.Items {
		cmd.Items = append(cmd.Items, application.CheckoutItem{ProductID: it.ProductID, Quantity: it.Quantity})
	}
	sale, err := s.sales.Checkout(r.Context(), cmd)
	respond(w, toSaleDTO(sale), err, http.StatusCreated)
}

func (s *Server) listSales(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := s.sales.List(r.Context(), limit)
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
	sale, err := s.sales.Get(r.Context(), id)
	respond(w, toSaleDTO(sale), err, http.StatusOK)
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	rep, err := s.reports.Summary(r.Context(), days)
	respond(w, toReportDTO(rep), err, http.StatusOK)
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
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body: " + err.Error()})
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
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInsufficientStock):
		status = http.StatusConflict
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

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
