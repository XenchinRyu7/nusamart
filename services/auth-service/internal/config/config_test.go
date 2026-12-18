package config_test

import (
	"testing"

	"auth-service/internal/config"
)

func TestLoadStrictProductionValidation(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DB_PASSWORD", "")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected error in production when JWT_SECRET and DB_PASSWORD are missing")
	}
}

func TestLoadProductionValid(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "8081")
	t.Setenv("JWT_SECRET", "super-strong-production-secret-32-chars-minimum")
	t.Setenv("DB_HOST", "postgres.internal")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "auth_app")
	t.Setenv("DB_PASSWORD", "secret-db-pass")
	t.Setenv("DB_NAME", "auth_db")
	t.Setenv("DB_SSLMODE", "require")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected valid production config, got error: %v", err)
	}
	if cfg.DBSSLMode != "require" || cfg.DBName != "auth_db" {
		t.Fatalf("unexpected config values: %+v", cfg)
	}
}

func TestShouldAutoMigrate(t *testing.T) {
	t.Setenv("DB_AUTO_MIGRATE", "")
	if !config.ShouldAutoMigrate() {
		t.Fatal("expected ShouldAutoMigrate to default to true")
	}

	t.Setenv("DB_AUTO_MIGRATE", "false")
	if config.ShouldAutoMigrate() {
		t.Fatal("expected ShouldAutoMigrate to return false when DB_AUTO_MIGRATE=false")
	}

	t.Setenv("DB_AUTO_MIGRATE", "0")
	if config.ShouldAutoMigrate() {
		t.Fatal("expected ShouldAutoMigrate to return false when DB_AUTO_MIGRATE=0")
	}
}

func TestInvalidDBSchema(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DB_SCHEMA", "auth; DROP TABLE users;--")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected error for invalid DB_SCHEMA")
	}
}
