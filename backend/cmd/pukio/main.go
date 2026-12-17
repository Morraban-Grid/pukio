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
	if env("PUKIO_SEED", "false") == "true" {
		if err := sqlite.SeedDemo(context.Background(), db); err != nil {
			log.Fatalf("seed: %v", err)
		}
	}

	clock := application.SystemClock{}
	productRepo := sqlite.NewProductRepository(db)
	saleRepo := sqlite.NewSaleRepository(db)
	reportRepo := sqlite.NewReportRepository(db)
	tx := sqlite.NewTxManager(db)

	api := httpapi.NewServer(
		application.NewProductService(productRepo, clock),
		application.NewSaleService(productRepo, saleRepo, tx, clock),
		application.NewReportService(reportRepo, clock),
	)
	srv := &http.Server{Addr: addr, Handler: api.Handler(staticDir), ReadHeaderTimeout: 5 * time.Second}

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
