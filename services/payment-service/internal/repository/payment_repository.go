package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"payment-service/internal/domain"
)

// PaymentRepository implements domain.PaymentRepository against PostgreSQL (schema: payments).
type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

const paymentCols = `id, order_id, buyer_id, method, virtual_number, amount_idr, status, escrow_status, created_at, paid_at`

func (r *PaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	const q = `
		INSERT INTO payments (id, order_id, buyer_id, method, virtual_number, amount_idr, status, escrow_status, created_at, paid_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, q,
		p.ID, p.OrderID, p.BuyerID, p.Method, p.VirtualNumber,
		p.AmountIDR, string(p.Status), p.EscrowStatus, p.CreatedAt, p.PaidAt,
	)
	return err
}

func (r *PaymentRepository) FindByID(ctx context.Context, id string) (*domain.Payment, error) {
	return scanPayment(r.db.QueryRowContext(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id))
}

func (r *PaymentRepository) ListByBuyer(ctx context.Context, buyerID string) ([]*domain.Payment, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if buyerID == "" {
		rows, err = r.db.QueryContext(ctx, `SELECT `+paymentCols+` FROM payments ORDER BY created_at DESC`)
	} else {
		rows, err = r.db.QueryContext(ctx, `SELECT `+paymentCols+` FROM payments WHERE buyer_id = $1 ORDER BY created_at DESC`, buyerID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Payment, 0)
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PaymentRepository) MarkPaid(ctx context.Context, id string) (*domain.Payment, error) {
	const q = `
		UPDATE payments
		SET status = $2, escrow_status = 'HELD_IN_ESCROW', paid_at = $3
		WHERE id = $1
		RETURNING ` + paymentCols
	return scanPayment(r.db.QueryRowContext(ctx, q, id, string(domain.PaymentPaid), time.Now().UTC()))
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPayment(row rowScanner) (*domain.Payment, error) {
	var p domain.Payment
	var status string
	var paidAt sql.NullTime
	if err := row.Scan(
		&p.ID, &p.OrderID, &p.BuyerID, &p.Method, &p.VirtualNumber,
		&p.AmountIDR, &status, &p.EscrowStatus, &p.CreatedAt, &paidAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, fmt.Errorf("scan payment: %w", err)
	}
	p.Status = domain.PaymentStatus(status)
	if paidAt.Valid {
		t := paidAt.Time
		p.PaidAt = &t
	}
	return &p, nil
}
