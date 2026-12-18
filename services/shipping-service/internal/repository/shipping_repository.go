package repository

import (
	"context"
	"database/sql"
	"fmt"

	"shipping-service/internal/domain"
)

// ShippingRepository implements domain.ShippingRepository backed by PostgreSQL.
type ShippingRepository struct {
	db *sql.DB
}

func NewShippingRepository(db *sql.DB) *ShippingRepository {
	return &ShippingRepository{db: db}
}

func (r *ShippingRepository) Create(ctx context.Context, s *domain.Shipment) error {
	const q = `
		INSERT INTO shipments (id, order_id, courier, awb_number, cost_idr, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	if _, err := r.db.ExecContext(ctx, q,
		s.ID, s.OrderID, s.Courier, s.AWBNumber, s.CostIDR, s.Status, s.CreatedAt,
	); err != nil {
		return fmt.Errorf("insert shipment: %w", err)
	}
	return nil
}

func (r *ShippingRepository) List(ctx context.Context) ([]*domain.Shipment, error) {
	const q = `
		SELECT id, order_id, courier, awb_number, cost_idr, status, created_at
		FROM shipments
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list shipments: %w", err)
	}
	defer rows.Close()

	out := make([]*domain.Shipment, 0)
	for rows.Next() {
		var s domain.Shipment
		if err := rows.Scan(
			&s.ID, &s.OrderID, &s.Courier, &s.AWBNumber, &s.CostIDR, &s.Status, &s.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan shipment: %w", err)
		}
		out = append(out, &s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate shipments: %w", err)
	}
	return out, nil
}
