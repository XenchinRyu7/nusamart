package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"product-catalog-service/internal/domain"
)

// ProductRepository implements domain.ProductRepository against PostgreSQL (schema: catalog).
type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

const productCols = `id, merchant_id, name, category, COALESCE(description, ''), price_idr, stock, status, created_at, updated_at`

func (r *ProductRepository) ListActive(ctx context.Context) ([]*domain.Product, error) {
	return r.listQuery(ctx, `SELECT `+productCols+` FROM products WHERE status = $1 ORDER BY created_at DESC`, string(domain.StatusActive))
}

func (r *ProductRepository) ListAll(ctx context.Context) ([]*domain.Product, error) {
	return r.listQuery(ctx, `SELECT `+productCols+` FROM products ORDER BY created_at DESC, id ASC`)
}

func (r *ProductRepository) ListByMerchant(ctx context.Context, merchantID string) ([]*domain.Product, error) {
	return r.listQuery(ctx, `SELECT `+productCols+` FROM products WHERE merchant_id = $1 ORDER BY created_at DESC, id ASC`, merchantID)
}

func (r *ProductRepository) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	return scanProduct(r.db.QueryRowContext(ctx, `SELECT `+productCols+` FROM products WHERE id = $1`, id))
}

func (r *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	const q = `
		INSERT INTO products (id, merchant_id, name, category, description, price_idr, stock, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, q,
		p.ID, p.MerchantID, p.Name, p.Category, p.Description, p.PriceIDR, p.Stock, string(p.Status), p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *ProductRepository) Update(ctx context.Context, id, merchantID string, priceIDR int64, stock int, name, category, desc string) (*domain.Product, error) {
	cur, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if cur.MerchantID != merchantID {
		return nil, domain.ErrNotProductOwner
	}

	if name != "" {
		cur.Name = name
	}
	if category != "" {
		cur.Category = category
	}
	if desc != "" {
		cur.Description = desc
	}
	if priceIDR > 0 {
		cur.PriceIDR = priceIDR
	}
	if stock >= 0 {
		cur.Stock = stock
	}

	const q = `
		UPDATE products
		SET name = $3, category = $4, description = $5, price_idr = $6, stock = $7, updated_at = $8
		WHERE id = $1 AND merchant_id = $2
		RETURNING ` + productCols
	return scanProduct(r.db.QueryRowContext(ctx, q,
		id, merchantID, cur.Name, cur.Category, cur.Description, cur.PriceIDR, cur.Stock, time.Now().UTC(),
	))
}

func (r *ProductRepository) Delete(ctx context.Context, id, merchantID string) error {
	cur, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if cur.MerchantID != merchantID {
		return domain.ErrNotProductOwner
	}
	_, err = r.db.ExecContext(ctx, `DELETE FROM products WHERE id = $1 AND merchant_id = $2`, id, merchantID)
	return err
}

// ReserveStock atomically locks and decrements product inventory inside a transaction.
func (r *ProductRepository) ReserveStock(ctx context.Context, id string, qty int) (*domain.Product, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	p, err := scanProduct(tx.QueryRowContext(ctx, `SELECT `+productCols+` FROM products WHERE id = $1 FOR UPDATE`, id))
	if err != nil {
		return nil, err
	}
	if p.Status != domain.StatusActive {
		return nil, domain.ErrProductBlocked
	}
	if p.Stock < qty {
		return nil, domain.ErrInsufficientStock
	}

	updated, err := scanProduct(tx.QueryRowContext(ctx, `
		UPDATE products
		SET stock = stock - $2, updated_at = $3
		WHERE id = $1
		RETURNING `+productCols, id, qty, time.Now().UTC(),
	))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *ProductRepository) UpdateStatus(ctx context.Context, id string, status domain.ProductStatus) (*domain.Product, error) {
	const q = `
		UPDATE products
		SET status = $2, updated_at = $3
		WHERE id = $1
		RETURNING ` + productCols
	return scanProduct(r.db.QueryRowContext(ctx, q, id, string(status), time.Now().UTC()))
}

func (r *ProductRepository) UpdateCategory(ctx context.Context, id, category string) (*domain.Product, error) {
	const q = `
		UPDATE products
		SET category = $2, updated_at = $3
		WHERE id = $1
		RETURNING ` + productCols
	return scanProduct(r.db.QueryRowContext(ctx, q, id, category, time.Now().UTC()))
}

func (r *ProductRepository) listQuery(ctx context.Context, query string, args ...any) ([]*domain.Product, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProduct(row rowScanner) (*domain.Product, error) {
	var p domain.Product
	var status string
	if err := row.Scan(
		&p.ID, &p.MerchantID, &p.Name, &p.Category, &p.Description,
		&p.PriceIDR, &p.Stock, &status, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("scan product: %w", err)
	}
	p.Status = domain.ProductStatus(status)
	return &p, nil
}
