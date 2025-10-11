package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/rcase31/clob/internal/domain"
)

var ErrRepoNotFound = errors.New("order not found in repository")

type MemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[string]domain.Order
}

func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{
		orders: make(map[string]domain.Order),
	}
}

func (r *MemoryOrderRepository) Save(ctx context.Context, o domain.Order) (domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[o.ID] = o
	return o, nil
}

func (r *MemoryOrderRepository) GetByID(ctx context.Context, id string) (domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[id]
	if !ok {
		return domain.Order{}, ErrRepoNotFound
	}
	return o, nil
}

func (r *MemoryOrderRepository) Update(ctx context.Context, o domain.Order) (domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.orders[o.ID]
	if !ok {
		return domain.Order{}, ErrRepoNotFound
	}
	r.orders[o.ID] = o
	return o, nil
}

func (r *MemoryOrderRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.orders[id]
	if !ok {
		return ErrRepoNotFound
	}
	delete(r.orders, id)
	return nil
}
