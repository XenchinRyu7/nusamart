package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"order-service/internal/config"
	httpdelivery "order-service/internal/delivery/http"
	"order-service/internal/repository"
	"order-service/internal/shared/httputil"
	"order-service/internal/shared/middleware"
	"order-service/internal/usecase"
	"order-service/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("order-service config error: %v", err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("order-service database error: %v", err)
	}
	defer db.Close()

	if err := config.RunMigrations(db, cfg.DBSchema, migrations.FS); err != nil {
		log.Fatalf("order-service migration error: %v", err)
	}

	repo := repository.NewOrderRepository(db)
	catalogClient := repository.NewHTTPCatalogClient(cfg.CatalogServiceURL)
	uc := usecase.NewOrderUsecase(repo, catalogClient)
	handler := httpdelivery.NewOrderHandler(uc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"service": "order-service", "status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			httputil.WriteError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "database connection is not ready")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"service": "order-service", "status": "ready"})
	})

	wrapped := middleware.Chain(mux,
		middleware.RequestID,
		middleware.Logger("order-service"),
		middleware.CORS,
		middleware.BearerAuth(cfg.JWTSecret),
	)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           wrapped,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("order-service (%s) listening on :%s (catalog=%s)", cfg.AppEnv, cfg.Port, cfg.CatalogServiceURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("order-service failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
