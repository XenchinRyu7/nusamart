package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var validSchemaPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Config holds validated runtime configuration for auth-service.
type Config struct {
	AppEnv string
	Port   string

	JWTSecret string
	JWTTTL    time.Duration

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

	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

// Load reads environment variables and enforces strict validation outside development mode.
func Load() (*Config, error) {
	appEnv := strings.ToLower(getEnv("APP_ENV", "production"))
	isDev := appEnv == "development" || appEnv == "dev" || appEnv == "local"

	cfg := &Config{
		AppEnv:            appEnv,
		Port:              getEnv("PORT", "8081"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		JWTTTL:            getDurationEnv("JWT_TTL", 24*time.Hour),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPassword:        os.Getenv("DB_PASSWORD"),
		DBName:            getEnv("DB_NAME", "postgres"),
		DBSchema:          getEnv("DB_SCHEMA", "auth"),
		DBSSLMode:         getEnv("DB_SSLMODE", defaultSSLMode(isDev)),
		DBMaxOpenConns:    getIntEnv("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:    getIntEnv("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime: getDurationEnv("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		ReadTimeout:       getDurationEnv("HTTP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:      getDurationEnv("HTTP_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:       getDurationEnv("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout:   getDurationEnv("SHUTDOWN_TIMEOUT", 15*time.Second),
	}

	if isDev && cfg.JWTSecret == "" {
		cfg.JWTSecret = "dev-only-jwt-secret-change-me-32chars"
	}

	if err := cfg.validate(isDev); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate(isDev bool) error {
	var errs []error
	if c.Port == "" {
		errs = append(errs, errors.New("PORT is required"))
	}
	if c.DBHost == "" || c.DBPort == "" || c.DBUser == "" || c.DBName == "" {
		errs = append(errs, errors.New("DB_HOST, DB_PORT, DB_USER, and DB_NAME are required"))
	}
	if !validSchemaPattern.MatchString(c.DBSchema) {
		errs = append(errs, fmt.Errorf("DB_SCHEMA %q must match ^[a-z][a-z0-9_]*$", c.DBSchema))
	}
	if !isDev {
		if len(c.JWTSecret) < 32 {
			errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters in production"))
		}
		if c.DBPassword == "" {
			errs = append(errs, errors.New("DB_PASSWORD is required in production"))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("invalid configuration: %w", errors.Join(errs...))
	}
	return nil
}

func defaultSSLMode(isDev bool) string {
	if isDev {
		return "disable"
	}
	return "require"
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}
