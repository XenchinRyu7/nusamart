package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"

	"internal-iam-service/internal/domain"
)

const pgUniqueViolation = "23505"

// StaffRepository implements domain.StaffRepository against PostgreSQL (schema: iam).
type StaffRepository struct {
	db *sql.DB
}

func NewStaffRepository(db *sql.DB) *StaffRepository {
	return &StaffRepository{db: db}
}

func (r *StaffRepository) FindByEmail(ctx context.Context, email string) (*domain.Staff, error) {
	const q = `
		SELECT id, name, email, role, active, password_hash, salt, created_at
		FROM staff
		WHERE email = $1
	`
	return scanStaff(r.db.QueryRowContext(ctx, q, email))
}

func (r *StaffRepository) FindByID(ctx context.Context, id string) (*domain.Staff, error) {
	const q = `
		SELECT id, name, email, role, active, password_hash, salt, created_at
		FROM staff
		WHERE id = $1
	`
	return scanStaff(r.db.QueryRowContext(ctx, q, id))
}

func (r *StaffRepository) List(ctx context.Context) ([]*domain.Staff, error) {
	const q = `
		SELECT id, name, email, role, active, password_hash, salt, created_at
		FROM staff
		ORDER BY created_at ASC, id ASC
	`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Staff, 0)
	for rows.Next() {
		s, err := scanStaff(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *StaffRepository) Create(ctx context.Context, s *domain.Staff) error {
	const q = `
		INSERT INTO staff (id, name, email, role, active, password_hash, salt, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, q,
		s.ID, s.Name, s.Email, string(s.Role), s.Active, s.PasswordHash, s.Salt, s.CreatedAt,
	)
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && string(pqErr.Code) == pgUniqueViolation {
		return domain.ErrEmailExists
	}
	return err
}

func (r *StaffRepository) SetActive(ctx context.Context, id string, active bool) (*domain.Staff, error) {
	const q = `
		UPDATE staff
		SET active = $2
		WHERE id = $1
		RETURNING id, name, email, role, active, password_hash, salt, created_at
	`
	return scanStaff(r.db.QueryRowContext(ctx, q, id, active))
}

func (r *StaffRepository) SetRole(ctx context.Context, id string, role domain.StaffRole) (*domain.Staff, error) {
	const q = `
		UPDATE staff
		SET role = $2
		WHERE id = $1
		RETURNING id, name, email, role, active, password_hash, salt, created_at
	`
	return scanStaff(r.db.QueryRowContext(ctx, q, id, string(role)))
}

// AuditRepository implements append-only domain.AuditRepository against PostgreSQL (schema: iam).
type AuditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Append(ctx context.Context, e *domain.AuditEntry) error {
	const q = `
		INSERT INTO audit_logs (id, actor_id, actor_role, method, path, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, q, e.ID, e.ActorID, e.ActorRole, e.Method, e.Path, e.Status, e.CreatedAt)
	return err
}

func (r *AuditRepository) List(ctx context.Context, limit int) ([]*domain.AuditEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	const q = `
		SELECT id, actor_id, actor_role, method, path, status, created_at
		FROM audit_logs
		ORDER BY created_at DESC
		LIMIT $1
	`
	rows, err := r.db.QueryContext(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.AuditEntry, 0, limit)
	for rows.Next() {
		var e domain.AuditEntry
		if err := rows.Scan(&e.ID, &e.ActorID, &e.ActorRole, &e.Method, &e.Path, &e.Status, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan audit_log: %w", err)
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStaff(row rowScanner) (*domain.Staff, error) {
	var s domain.Staff
	var role string
	if err := row.Scan(&s.ID, &s.Name, &s.Email, &role, &s.Active, &s.PasswordHash, &s.Salt, &s.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrStaffNotFound
		}
		return nil, fmt.Errorf("scan staff: %w", err)
	}
	s.Role = domain.StaffRole(role)
	return &s, nil
}
