package config

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// ConnectDB opens and verifies a PostgreSQL connection pool scoped to cfg.DBSchema via search_path.
func ConnectDB(cfg *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s search_path=%s connect_timeout=5",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
		cfg.DBSchema,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres (%s:%s/%s schema=%s): %w", cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSchema, err)
	}

	log.Printf("connected to PostgreSQL (%s:%s/%s schema=%s sslmode=%s)", cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSchema, cfg.DBSSLMode)
	return db, nil
}
