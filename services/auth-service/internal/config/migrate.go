package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/lib/pq"
)

// ShouldAutoMigrate returns whether the service should run embedded SQL
// migrations on startup. Defaults to true so pods can self-bootstrap when
// external psql access is unavailable; set DB_AUTO_MIGRATE=false in clusters
// where migrations are managed by a dedicated Kubernetes Job.
func ShouldAutoMigrate() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DB_AUTO_MIGRATE")))
	if v == "false" || v == "0" || v == "no" || v == "off" {
		return false
	}
	return true
}

// RunMigrations applies embedded *.sql files into the target PostgreSQL schema
// using a transaction-scoped advisory lock so concurrent RKE2 replicas never
// race on CREATE SCHEMA / CREATE TABLE IF NOT EXISTS.
func RunMigrations(db *sql.DB, schema string, fsys fs.FS) error {
	if !ShouldAutoMigrate() {
		log.Printf("DB_AUTO_MIGRATE=false: skipping automatic migrations for schema %q", schema)
		return nil
	}
	if !validSchemaPattern.MatchString(schema) {
		return fmt.Errorf("invalid DB_SCHEMA %q", schema)
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}
	var sqlFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			sqlFiles = append(sqlFiles, e.Name())
		}
	}
	sort.Strings(sqlFiles)
	if len(sqlFiles) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Serialize concurrent replica startups for the same schema.
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", "nusamart_migrate_"+schema); err != nil {
		return fmt.Errorf("acquire migration advisory lock: %w", err)
	}

	if schema != "public" {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schema)); err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "42501" {
				return fmt.Errorf("permission denied creating schema %q (set DB_SCHEMA=public if your DB role cannot create schemas): %w", schema, err)
			}
			return fmt.Errorf("create schema %q: %w", schema, err)
		}
	}

	if _, err := tx.ExecContext(ctx, fmt.Sprintf("SET LOCAL search_path TO %s", schema)); err != nil {
		return fmt.Errorf("set search_path to %q: %w", schema, err)
	}

	for _, name := range sqlFiles {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		ddl := stripSchemaDirectives(string(raw))
		if ddl == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("execute migration %s in schema %q: %w", name, schema, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migrations for schema %q: %w", schema, err)
	}
	log.Printf("applied %d migration(s) to PostgreSQL schema %q", len(sqlFiles), schema)
	return nil
}

// stripSchemaDirectives removes hardcoded CREATE SCHEMA / SET search_path
// statements so DB_SCHEMA overrides (such as DB_SCHEMA=public) take effect.
func stripSchemaDirectives(sqlText string) string {
	lines := strings.Split(sqlText, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		upper := strings.ToUpper(strings.TrimSpace(line))
		if strings.HasPrefix(upper, "CREATE SCHEMA ") || strings.HasPrefix(upper, "SET SEARCH_PATH ") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}
