package repository

import (
	"context"

	"github.com/rcase31/clob/internal/domain"
)

// OrderRepository defines persistence operations for orders.
type OrderRepository interface {
	Save(ctx context.Context, o domain.Order) (domain.Order, error)
	GetByID(ctx context.Context, id string) (domain.Order, error)
	Update(ctx context.Context, o domain.Order) (domain.Order, error)
	Delete(ctx context.Context, id string) error
}
