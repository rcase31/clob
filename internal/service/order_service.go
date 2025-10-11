package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rcase31/clob/internal/domain"
	"github.com/rcase31/clob/internal/repository"
)

var (
	ErrOrderNotFound   = errors.New("order not found")
	ErrOrderNotPending = errors.New("order is not pending and cannot be cancelled")
)

// OrderService provides order registration and cancellation using a repository.
type OrderService struct {
	repo repository.OrderRepository
}

// NewOrderService constructs an OrderService backed by the given repository.
func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

// RegisterOrder registers a new order and returns the stored order (including generated ID).
// The provided order's Status will be set to PENDING and timestamps populated.
func (s *OrderService) RegisterOrder(ctx context.Context, o domain.Order) (domain.Order, error) {
	now := time.Now()
	id := generateID(now)

	o.ID = id
	o.Status = domain.PENDING
	o.CreatedAt = now
	o.UpdatedAt = now

	return s.repo.Save(ctx, o)
}

// CancelOrder marks a pending order as CANCELLED. Returns the updated order.
func (s *OrderService) CancelOrder(ctx context.Context, id string) (domain.Order, error) {
	ord, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Order{}, ErrOrderNotFound
	}
	if ord.Status != domain.PENDING {
		return domain.Order{}, ErrOrderNotPending
	}
	ord.Status = domain.CANCELLED
	ord.UpdatedAt = time.Now()
	return s.repo.Update(ctx, ord)
}

// GetOrder returns the stored order with the given id.
func (s *OrderService) GetOrder(ctx context.Context, id string) (domain.Order, error) {
	return s.repo.GetByID(ctx, id)
}

// generateID creates a simple unique-ish ID based on the timestamp.
// It's intentionally dependency-free: if you want UUIDs, swap this implementation.
func generateID(t time.Time) string {
	return fmt.Sprintf("o-%d", t.UnixNano())
}
