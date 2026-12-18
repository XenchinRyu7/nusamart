package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"product-catalog-service/internal/config"
	httpdelivery "product-catalog-service/internal/delivery/http"
	"product-catalog-service/internal/repository"
	"product-catalog-service/internal/shared/httputil"
	"product-catalog-service/internal/shared/middleware"
	"product-catalog-service/internal/usecase"
	"product-catalog-service/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("product-catalog-service config error: %v", err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("product-catalog-service database error: %v", err)
	}
	defer db.Close()

	if err := config.RunMigrations(db, cfg.DBSchema, migrations.FS); err != nil {
		log.Fatalf("product-catalog-service migration error: %v", err)
	}

	repo := repository.NewProductRepository(db)
	uc := usecase.NewProductUsecase(repo)
	handler := httpdelivery.NewProductHandler(uc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"service": "product-catalog-service", "status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			httputil.WriteError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "database connection is not ready")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"service": "product-catalog-service", "status": "ready"})
	})

	wrapped := middleware.Chain(mux,
		middleware.RequestID,
		middleware.Logger("product-catalog-service"),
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
		log.Printf("product-catalog-service (%s) listening on :%s", cfg.AppEnv, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("product-catalog-service failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
