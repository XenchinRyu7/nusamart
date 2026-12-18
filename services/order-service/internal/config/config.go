package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

var validSchemaPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type Config struct {
	AppEnv            string
	Port              string
	JWTSecret         string
	CatalogServiceURL string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBSchema          string
	DBSSLMode         string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

func Load() (*Config, error) {
	appEnv := strings.ToLower(getEnv("APP_ENV", "production"))
	isDev := appEnv == "development" || appEnv == "dev" || appEnv == "local"
	sslDefault := "require"
	jwtDefault := ""
	if isDev {
		sslDefault = "disable"
		jwtDefault = "dev-only-jwt-secret-change-me-32chars"
	}

	cfg := &Config{
		AppEnv:            appEnv,
		Port:              getEnv("PORT", "8083"),
		JWTSecret:         getEnv("JWT_SECRET", jwtDefault),
		CatalogServiceURL: getEnv("CATALOG_SERVICE_URL", "http://product-catalog-service:8082"),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPassword:        os.Getenv("DB_PASSWORD"),
		DBName:            getEnv("DB_NAME", "postgres"),
		DBSchema:          getEnv("DB_SCHEMA", "orders"),
		DBSSLMode:         getEnv("DB_SSLMODE", sslDefault),
		DBMaxOpenConns:    getIntEnv("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:    getIntEnv("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime: getDurationEnv("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		ReadTimeout:       getDurationEnv("HTTP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:      getDurationEnv("HTTP_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:       getDurationEnv("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout:   getDurationEnv("SHUTDOWN_TIMEOUT", 15*time.Second),
	}

	var errs []error
	if !validSchemaPattern.MatchString(cfg.DBSchema) {
		errs = append(errs, fmt.Errorf("DB_SCHEMA %q must match ^[a-z][a-z0-9_]*$", cfg.DBSchema))
	}
	if !isDev && cfg.DBPassword == "" {
		errs = append(errs, errors.New("DB_PASSWORD is required in production"))
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("invalid configuration: %w", errors.Join(errs...))
	}
	return cfg, nil
}

func ConnectDB(cfg *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s search_path=%s connect_timeout=5",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode, cfg.DBSchema,
	)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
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
	log.Printf("connected to PostgreSQL (%s:%s/%s schema=%s)", cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSchema)
	return db, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(key))); err == nil && v > 0 {
		return v
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if d, err := time.ParseDuration(strings.TrimSpace(os.Getenv(key))); err == nil && d > 0 {
		return d
	}
	return fallback
}
