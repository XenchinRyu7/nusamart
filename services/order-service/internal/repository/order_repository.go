package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"order-service/internal/domain"
)

// OrderRepository implements domain.OrderRepository against PostgreSQL (schema: orders).
type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

const orderCols = `id, buyer_id, merchant_id, product_id, product_name, quantity, unit_price_idr, total_price_idr, status, created_at, updated_at`

func (r *OrderRepository) Create(ctx context.Context, o *domain.Order) error {
	const q = `
		INSERT INTO orders (id, buyer_id, merchant_id, product_id, product_name, quantity, unit_price_idr, total_price_idr, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.ExecContext(ctx, q,
		o.ID, o.BuyerID, o.MerchantID, o.ProductID, o.ProductName,
		o.Quantity, o.UnitPrice, o.TotalPrice, string(o.Status), o.CreatedAt, o.UpdatedAt,
	)
	return err
}

func (r *OrderRepository) FindByID(ctx context.Context, id string) (*domain.Order, error) {
	return scanOrder(r.db.QueryRowContext(ctx, `SELECT `+orderCols+` FROM orders WHERE id = $1`, id))
}

func (r *OrderRepository) ListByBuyer(ctx context.Context, buyerID string) ([]*domain.Order, error) {
	if buyerID == "" {
		return r.listQuery(ctx, `SELECT `+orderCols+` FROM orders ORDER BY created_at DESC`)
	}
	return r.listQuery(ctx, `SELECT `+orderCols+` FROM orders WHERE buyer_id = $1 ORDER BY created_at DESC`, buyerID)
}

func (r *OrderRepository) ListByMerchant(ctx context.Context, merchantID string) ([]*domain.Order, error) {
	return r.listQuery(ctx, `SELECT `+orderCols+` FROM orders WHERE merchant_id = $1 ORDER BY created_at DESC`, merchantID)
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) (*domain.Order, error) {
	const q = `
		UPDATE orders
		SET status = $2, updated_at = $3
		WHERE id = $1
		RETURNING ` + orderCols
	return scanOrder(r.db.QueryRowContext(ctx, q, id, string(status), time.Now().UTC()))
}

func (r *OrderRepository) listQuery(ctx context.Context, query string, args ...any) ([]*domain.Order, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Order, 0)
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOrder(row rowScanner) (*domain.Order, error) {
	var o domain.Order
	var status string
	if err := row.Scan(
		&o.ID, &o.BuyerID, &o.MerchantID, &o.ProductID, &o.ProductName,
		&o.Quantity, &o.UnitPrice, &o.TotalPrice, &status, &o.CreatedAt, &o.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrOrderNotFound
		}
		return nil, fmt.Errorf("scan order: %w", err)
	}
	o.Status = domain.OrderStatus(status)
	return &o, nil
}
