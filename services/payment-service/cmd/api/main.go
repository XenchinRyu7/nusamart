package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"payment-service/internal/config"
	httpdelivery "payment-service/internal/delivery/http"
	"payment-service/internal/repository"
	"payment-service/internal/usecase"
	"payment-service/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("payment-service config error: %v", err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("payment-service database error: %v", err)
	}
	defer db.Close()

	if err := config.RunMigrations(db, cfg.DBSchema, migrations.FS); err != nil {
		log.Fatalf("payment-service migration error: %v", err)
	}

	repo := repository.NewPaymentRepository(db)
	notifier := repository.NewHTTPOrderNotifier(cfg.OrderServiceURL)
	uc := usecase.NewPaymentUsecase(repo, notifier)
	handler := httpdelivery.NewPaymentHandler(uc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]string{"service": "payment-service", "status": "ok"}})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": map[string]string{"code": "DB_UNAVAILABLE", "message": "database connection is not ready"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]string{"service": "payment-service", "status": "ready"}})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpdelivery.WithAuthAndCORS(cfg.JWTSecret, mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("payment-service (%s) listening on :%s (order=%s)", cfg.AppEnv, cfg.Port, cfg.OrderServiceURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("payment-service failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
