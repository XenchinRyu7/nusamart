package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"

	"auth-service/internal/domain"
)

const pgUniqueViolation = "23505"

// PostgresUserRepository implements domain.UserRepository against PostgreSQL (auth_db).
type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *domain.User) error {
	const q = `
		INSERT INTO users (id, name, email, password_hash, salt, role, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, q,
		user.ID,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Salt,
		string(user.Role),
		string(user.Status),
		user.CreatedAt,
	)
	if isUniqueViolation(err) {
		return domain.ErrEmailAlreadyExists
	}
	return err
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, name, email, password_hash, salt, role, status, created_at
		FROM users
		WHERE email = $1
	`
	return scanUser(r.db.QueryRowContext(ctx, q, email))
}

func (r *PostgresUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	const q = `
		SELECT id, name, email, password_hash, salt, role, status, created_at
		FROM users
		WHERE id = $1
	`
	return scanUser(r.db.QueryRowContext(ctx, q, id))
}

func (r *PostgresUserRepository) ListUsers(ctx context.Context) ([]*domain.User, error) {
	const q = `
		SELECT id, name, email, password_hash, salt, role, status, created_at
		FROM users
		ORDER BY created_at DESC, id ASC
	`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *PostgresUserRepository) SetUserStatus(ctx context.Context, id string, status domain.AccountStatus) (*domain.User, error) {
	const q = `
		UPDATE users
		SET status = $2
		WHERE id = $1
		RETURNING id, name, email, password_hash, salt, role, status, created_at
	`
	return scanUser(r.db.QueryRowContext(ctx, q, id, string(status)))
}

func (r *PostgresUserRepository) CreateShopWithOwner(
	ctx context.Context,
	shop *domain.Shop,
	ownerMember *domain.ShopMember,
) (*domain.Shop, *domain.ShopMember, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	var ownerExists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, ownerMember.UserID).Scan(&ownerExists); err != nil {
		return nil, nil, err
	}
	if !ownerExists {
		return nil, nil, domain.ErrUserNotFound
	}

	const insertShop = `
		INSERT INTO shops (id, name, city, tier, owner_user_id, active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	if _, err := tx.ExecContext(ctx, insertShop,
		shop.ID, shop.Name, shop.City, string(shop.Tier), shop.OwnerUserID, shop.Active, shop.CreatedAt,
	); err != nil {
		return nil, nil, err
	}

	const insertMember = `
		INSERT INTO shop_members (id, shop_id, user_id, role, active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.ExecContext(ctx, insertMember,
		ownerMember.ID, ownerMember.ShopID, ownerMember.UserID, string(ownerMember.Role), ownerMember.Active, ownerMember.CreatedAt,
	); err != nil {
		return nil, nil, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE users SET role = $2 WHERE id = $1`, ownerMember.UserID, string(domain.RoleSeller)); err != nil {
		return nil, nil, err
	}

	hydrated, err := r.findMemberByIDTx(ctx, tx, ownerMember.ID)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	shopCopy := *shop
	return &shopCopy, hydrated, nil
}

func (r *PostgresUserRepository) FindShopByID(ctx context.Context, shopID string) (*domain.Shop, error) {
	const q = `
		SELECT id, name, city, tier, owner_user_id, active, created_at
		FROM shops
		WHERE id = $1
	`
	return scanShop(r.db.QueryRowContext(ctx, q, shopID))
}

func (r *PostgresUserRepository) ListShops(ctx context.Context) ([]*domain.Shop, error) {
	const q = `
		SELECT id, name, city, tier, owner_user_id, active, created_at
		FROM shops
		ORDER BY created_at DESC, id ASC
	`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Shop, 0)
	for rows.Next() {
		s, err := scanShop(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *PostgresUserRepository) SetShopActive(ctx context.Context, shopID string, active bool) (*domain.Shop, error) {
	const q = `
		UPDATE shops
		SET active = $2
		WHERE id = $1
		RETURNING id, name, city, tier, owner_user_id, active, created_at
	`
	return scanShop(r.db.QueryRowContext(ctx, q, shopID, active))
}

const memberSelectSQL = `
	SELECT
		m.id, m.shop_id, s.name, s.city, s.tier, s.active,
		m.user_id, u.name, u.email, m.role, m.active, m.created_at
	FROM shop_members m
	JOIN shops s ON s.id = m.shop_id
	JOIN users u ON u.id = m.user_id
`

func (r *PostgresUserRepository) ListMembersByUser(ctx context.Context, userID string) ([]domain.ShopMember, error) {
	rows, err := r.db.QueryContext(ctx, memberSelectSQL+` WHERE m.user_id = $1 ORDER BY m.created_at ASC, m.id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.ShopMember, 0)
	for rows.Next() {
		m, err := scanShopMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *PostgresUserRepository) ListMembersByShop(ctx context.Context, shopID string) ([]domain.ShopMember, error) {
	var exists bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE id = $1)`, shopID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrShopNotFound
	}

	rows, err := r.db.QueryContext(ctx, memberSelectSQL+` WHERE m.shop_id = $1 ORDER BY m.created_at ASC, m.id ASC`, shopID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.ShopMember, 0)
	for rows.Next() {
		m, err := scanShopMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *PostgresUserRepository) FindShopMember(ctx context.Context, shopID, userID string) (*domain.ShopMember, error) {
	m, err := scanShopMember(r.db.QueryRowContext(ctx, memberSelectSQL+` WHERE m.shop_id = $1 AND m.user_id = $2`, shopID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotShopMember
	}
	return m, err
}

func (r *PostgresUserRepository) AddShopMember(ctx context.Context, member *domain.ShopMember) (*domain.ShopMember, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var shopExists, userExists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE id = $1)`, member.ShopID).Scan(&shopExists); err != nil {
		return nil, err
	}
	if !shopExists {
		return nil, domain.ErrShopNotFound
	}
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, member.UserID).Scan(&userExists); err != nil {
		return nil, err
	}
	if !userExists {
		return nil, domain.ErrUserNotFound
	}

	const q = `
		INSERT INTO shop_members (id, shop_id, user_id, role, active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.ExecContext(ctx, q,
		member.ID, member.ShopID, member.UserID, string(member.Role), member.Active, member.CreatedAt,
	); err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrMemberExists
		}
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE users SET role = $2 WHERE id = $1`, member.UserID, string(domain.RoleSeller)); err != nil {
		return nil, err
	}

	hydrated, err := r.findMemberByIDTx(ctx, tx, member.ID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return hydrated, nil
}

func (r *PostgresUserRepository) UpdateShopMember(
	ctx context.Context,
	shopID, memberID string,
	role domain.ShopRole,
	active *bool,
) (*domain.ShopMember, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var userID, curRoleStr string
	var curActive bool
	err = tx.QueryRowContext(ctx, `
		SELECT user_id, role, active
		FROM shop_members
		WHERE id = $1 AND shop_id = $2
		FOR UPDATE
	`, memberID, shopID).Scan(&userID, &curRoleStr, &curActive)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrMemberNotFound
	}
	if err != nil {
		return nil, err
	}

	curRole := domain.ShopRole(curRoleStr)
	nextRole := curRole
	if role != "" {
		nextRole = role
	}
	nextActive := curActive
	if active != nil {
		nextActive = *active
	}

	// Guard against removing or demoting the last active shop owner.
	if curRole == domain.ShopRoleOwner && curActive && (nextRole != domain.ShopRoleOwner || !nextActive) {
		ownerCount, err := countActiveOwnersTx(ctx, tx, shopID)
		if err != nil {
			return nil, err
		}
		if ownerCount <= 1 {
			return nil, domain.ErrLastShopOwner
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE shop_members
		SET role = $3, active = $4
		WHERE id = $1 AND shop_id = $2
	`, memberID, shopID, string(nextRole), nextActive); err != nil {
		return nil, err
	}

	if err := syncUserBaseRoleTx(ctx, tx, userID); err != nil {
		return nil, err
	}

	hydrated, err := r.findMemberByIDTx(ctx, tx, memberID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return hydrated, nil
}

func (r *PostgresUserRepository) RemoveShopMember(ctx context.Context, shopID, memberID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var userID, curRoleStr string
	var curActive bool
	err = tx.QueryRowContext(ctx, `
		SELECT user_id, role, active
		FROM shop_members
		WHERE id = $1 AND shop_id = $2
		FOR UPDATE
	`, memberID, shopID).Scan(&userID, &curRoleStr, &curActive)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrMemberNotFound
	}
	if err != nil {
		return err
	}

	if domain.ShopRole(curRoleStr) == domain.ShopRoleOwner && curActive {
		ownerCount, err := countActiveOwnersTx(ctx, tx, shopID)
		if err != nil {
			return err
		}
		if ownerCount <= 1 {
			return domain.ErrLastShopOwner
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM shop_members WHERE id = $1 AND shop_id = $2`, memberID, shopID); err != nil {
		return err
	}

	if err := syncUserBaseRoleTx(ctx, tx, userID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresUserRepository) findMemberByIDTx(ctx context.Context, tx *sql.Tx, memberID string) (*domain.ShopMember, error) {
	m, err := scanShopMember(tx.QueryRowContext(ctx, memberSelectSQL+` WHERE m.id = $1`, memberID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrMemberNotFound
	}
	return m, err
}

func countActiveOwnersTx(ctx context.Context, tx *sql.Tx, shopID string) (int, error) {
	var count int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM shop_members
		WHERE shop_id = $1 AND role = $2 AND active = TRUE
	`, shopID, string(domain.ShopRoleOwner)).Scan(&count)
	return count, err
}

func syncUserBaseRoleTx(ctx context.Context, tx *sql.Tx, userID string) error {
	var hasActiveShop bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM shop_members m
			JOIN shops s ON s.id = m.shop_id
			WHERE m.user_id = $1 AND m.active = TRUE AND s.active = TRUE
		)
	`, userID).Scan(&hasActiveShop)
	if err != nil {
		return err
	}

	nextRole := domain.RoleBuyer
	if hasActiveShop {
		nextRole = domain.RoleSeller
	}
	_, err = tx.ExecContext(ctx, `UPDATE users SET role = $2 WHERE id = $1`, userID, string(nextRole))
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (*domain.User, error) {
	var u domain.User
	var role, status string
	if err := row.Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Salt, &role, &status, &u.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("scan user: %w", err)
	}
	u.Role = domain.Role(role)
	u.Status = domain.AccountStatus(status)
	return &u, nil
}

func scanShop(row rowScanner) (*domain.Shop, error) {
	var s domain.Shop
	var tier string
	if err := row.Scan(
		&s.ID, &s.Name, &s.City, &tier, &s.OwnerUserID, &s.Active, &s.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrShopNotFound
		}
		return nil, fmt.Errorf("scan shop: %w", err)
	}
	s.Tier = domain.ShopTier(tier)
	return &s, nil
}

func scanShopMember(row rowScanner) (*domain.ShopMember, error) {
	var m domain.ShopMember
	var tier, role string
	if err := row.Scan(
		&m.ID, &m.ShopID, &m.ShopName, &m.ShopCity, &tier, &m.ShopActive,
		&m.UserID, &m.UserName, &m.UserEmail, &role, &m.Active, &m.CreatedAt,
	); err != nil {
		return nil, err
	}
	m.ShopTier = domain.ShopTier(tier)
	m.Role = domain.ShopRole(role)
	m.Permissions = domain.ShopPermissionsForRole(m.Role)
	return &m, nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == pgUniqueViolation
}
