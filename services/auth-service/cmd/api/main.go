package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"auth-service/internal/config"
	httpdelivery "auth-service/internal/delivery/http"
	"auth-service/internal/repository"
	"auth-service/internal/usecase"
	"auth-service/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("auth-service config error: %v", err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("auth-service database error: %v", err)
	}
	defer db.Close()

	if err := config.RunMigrations(db, cfg.DBSchema, migrations.FS); err != nil {
		log.Fatalf("auth-service migration error: %v", err)
	}

	// Clean Architecture wiring (pure PostgreSQL repository)
	authRepo := repository.NewAuthRepository(db)
	authUC := usecase.NewAuthUsecase(authRepo, cfg.JWTSecret, cfg.JWTTTL)
	router := httpdelivery.NewRouter(authUC, db, cfg.JWTSecret)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("auth-service (%s) listening on :%s", cfg.AppEnv, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("auth-service server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("auth-service shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("auth-service forced shutdown: %v", err)
	}
}
