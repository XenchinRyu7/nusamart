package repository

import (
	"context"
	"sort"
	"sync"
	"time"

	"product-catalog-service/internal/domain"
)

type MemoryProductRepository struct {
	mu    sync.RWMutex
	items map[string]*domain.Product
}

func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		items: make(map[string]*domain.Product),
	}
}

func (r *MemoryProductRepository) ListActive(_ context.Context) ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*domain.Product, 0, len(r.items))
	for _, p := range r.items {
		if p.Status == domain.StatusActive {
			cp := *p
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *MemoryProductRepository) ListAll(_ context.Context) ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*domain.Product, 0, len(r.items))
	for _, p := range r.items {
		cp := *p
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *MemoryProductRepository) ListByMerchant(_ context.Context, merchantID string) ([]*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*domain.Product, 0)
	for _, p := range r.items {
		if p.MerchantID == merchantID {
			cp := *p
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *MemoryProductRepository) Update(_ context.Context, id, merchantID string, priceIDR int64, stock int, name, category, desc string) (*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	if p.MerchantID != merchantID {
		return nil, domain.ErrNotProductOwner
	}
	if name != "" {
		p.Name = name
	}
	if category != "" {
		p.Category = category
	}
	if desc != "" {
		p.Description = desc
	}
	if priceIDR > 0 {
		p.PriceIDR = priceIDR
	}
	if stock >= 0 {
		p.Stock = stock
	}
	p.UpdatedAt = time.Now().UTC()
	cp := *p
	return &cp, nil
}

func (r *MemoryProductRepository) Delete(_ context.Context, id, merchantID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.items[id]
	if !ok {
		return domain.ErrProductNotFound
	}
	if p.MerchantID != merchantID {
		return domain.ErrNotProductOwner
	}
	delete(r.items, id)
	return nil
}

func (r *MemoryProductRepository) FindByID(_ context.Context, id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	cp := *p
	return &cp, nil
}

func (r *MemoryProductRepository) Create(_ context.Context, p *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cp := *p
	r.items[p.ID] = &cp
	return nil
}

func (r *MemoryProductRepository) ReserveStock(_ context.Context, id string, qty int) (*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	if p.Status != domain.StatusActive {
		return nil, domain.ErrProductBlocked
	}
	if p.Stock < qty {
		return nil, domain.ErrInsufficientStock
	}
	p.Stock -= qty
	p.UpdatedAt = time.Now().UTC()
	cp := *p
	return &cp, nil
}

func (r *MemoryProductRepository) UpdateStatus(_ context.Context, id string, status domain.ProductStatus) (*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	p.Status = status
	p.UpdatedAt = time.Now().UTC()
	cp := *p
	return &cp, nil
}

func (r *MemoryProductRepository) UpdateCategory(_ context.Context, id, category string) (*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.items[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	p.Category = category
	p.UpdatedAt = time.Now().UTC()
	cp := *p
	return &cp, nil
}
