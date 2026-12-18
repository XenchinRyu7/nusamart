package repository

import (
	"context"
	"database/sql"
	"time"

	"cart-service/internal/domain"
)

// CartRepository implements domain.CartRepository against PostgreSQL (schema: cart).
type CartRepository struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) Get(ctx context.Context, buyerID string) (*domain.Cart, error) {
	const q = `
		SELECT product_id, product_name, price_idr, quantity, updated_at
		FROM cart_items
		WHERE buyer_id = $1
		ORDER BY created_at ASC, product_id ASC
	`
	rows, err := r.db.QueryContext(ctx, q, buyerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.CartItem, 0)
	var totalIDR int64
	var totalQty int
	updatedAt := time.Now().UTC()

	for rows.Next() {
		var it domain.CartItem
		var ts time.Time
		if err := rows.Scan(&it.ProductID, &it.ProductName, &it.PriceIDR, &it.Quantity, &ts); err != nil {
			return nil, err
		}
		items = append(items, it)
		totalIDR += it.PriceIDR * int64(it.Quantity)
		totalQty += it.Quantity
		if ts.After(updatedAt) {
			updatedAt = ts
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &domain.Cart{
		BuyerID:    buyerID,
		Items:      items,
		TotalIDR:   totalIDR,
		TotalItems: totalQty,
		UpdatedAt:  updatedAt,
	}, nil
}

func (r *CartRepository) AddItem(ctx context.Context, buyerID string, item domain.CartItem) (*domain.Cart, error) {
	const q = `
		INSERT INTO cart_items (buyer_id, product_id, product_name, price_idr, quantity, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		ON CONFLICT (buyer_id, product_id)
		DO UPDATE SET
			product_name = EXCLUDED.product_name,
			price_idr    = EXCLUDED.price_idr,
			quantity     = cart_items.quantity + EXCLUDED.quantity,
			updated_at   = EXCLUDED.updated_at
	`
	now := time.Now().UTC()
	if _, err := r.db.ExecContext(ctx, q, buyerID, item.ProductID, item.ProductName, item.PriceIDR, item.Quantity, now); err != nil {
		return nil, err
	}
	return r.Get(ctx, buyerID)
}

func (r *CartRepository) RemoveItem(ctx context.Context, buyerID, productID string) (*domain.Cart, error) {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM cart_items WHERE buyer_id = $1 AND product_id = $2`, buyerID, productID); err != nil {
		return nil, err
	}
	return r.Get(ctx, buyerID)
}

func (r *CartRepository) Clear(ctx context.Context, buyerID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM cart_items WHERE buyer_id = $1`, buyerID)
	return err
}
