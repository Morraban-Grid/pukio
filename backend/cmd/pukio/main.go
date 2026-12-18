// Command pukio is the composition root: it wires adapters to ports and starts the server.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/adapters/inbound/httpapi"
	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/security"
	"github.com/Morraban-Grid/pukio/backend/internal/adapters/outbound/sqlite"
	"github.com/Morraban-Grid/pukio/backend/internal/application"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	addr := env("PUKIO_ADDR", ":8080")
	dsn := env("PUKIO_DB", "file:pukio.db")
	staticDir := os.Getenv("PUKIO_STATIC_DIR")

	db, err := sqlite.Open(dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()
	seed := env("PUKIO_SEED", "false") == "true"
	if seed {
		if err := sqlite.SeedDemo(context.Background(), db); err != nil {
			log.Fatalf("seed: %v", err)
		}
	}

	clock := application.SystemClock{}
	hasher, tokens := security.NewBcryptHasher(), security.RandomTokens{}
	productRepo, saleRepo := sqlite.NewProductRepository(db), sqlite.NewSaleRepository(db)
	refundRepo, reportRepo := sqlite.NewRefundRepository(db), sqlite.NewReportRepository(db)
	userRepo, sessionRepo := sqlite.NewUserRepository(db), sqlite.NewSessionRepository(db)
	tx := sqlite.NewTxManager(db)

	users := application.NewUserService(userRepo, sessionRepo, hasher, clock)
	res, err := users.Bootstrap(context.Background(), application.BootstrapOptions{
		Username: os.Getenv("PUKIO_ADMIN_USER"), Password: os.Getenv("PUKIO_ADMIN_PASSWORD"), Demo: seed})
	if err != nil {
		log.Fatalf("bootstrap users: %v", err)
	}
	if res.Created {
		if seed {
			log.Printf("demo users created: admin / admin123 and cashier / cashier123 (demo only!)")
		} else if res.GeneratedPassword != "" {
			log.Printf("initial admin created. username: %s  password: %s  (shown once; you must change it at the first sign-in)", res.Username, res.GeneratedPassword)
		} else {
			log.Printf("initial admin %q created from the environment", res.Username)
		}
	}

	api := httpapi.NewServer(httpapi.Deps{
		Products: application.NewProductService(productRepo, clock),
		Sales:    application.NewSaleService(productRepo, saleRepo, refundRepo, tx, clock),
		Refunds:  application.NewRefundService(productRepo, saleRepo, refundRepo, tx, clock),
		Reports:  application.NewReportService(reportRepo, clock),
		Auth:     application.NewAuthService(userRepo, sessionRepo, hasher, tokens, clock),
		Users:    users,
		Export:   application.NewExportService(productRepo, sqlite.NewExportRepository(db)),
		Settings: application.NewSettingsService(sqlite.NewSettingsRepository(db)),
	}, httpapi.Options{StaticDir: staticDir, SecureCookie: env("PUKIO_COOKIE_SECURE", "false") == "true"})
	srv := &http.Server{Addr: addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Printf("Pukio listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
