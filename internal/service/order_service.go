package service

import (
	"context"
	"errors"
	"time"

	"github.com/anz-bank/decimal/d64"

	"github.com/rcase31/clob/internal/domain"
	"github.com/rcase31/clob/internal/repository"
)

var (
	ErrOrderNotFound        = errors.New("order not found")
	ErrOrderNotPending      = errors.New("order is not pending and cannot be cancelled")
	ErrOrderBookNotFound    = errors.New("order book not found")
	ErrOrderInvalidPrice    = errors.New("order price must be greater than zero")
	ErrOrderInvalidQuantity = errors.New("order quantity must be greater than zero")
)

type CreateOrderInput struct {
	Type      domain.OrderType
	Quantity  int64
	AccountID string
	Currency  domain.CurrencySymbol
	Price     string
	BookID    string
}

// OrderService provides order registration and cancellation using a repository.
type OrderService struct {
	repo        repository.OrderRepository
	accountsSvc *AccountService
	timeNowFn   func() time.Time
}

func NewOrderService(repo repository.OrderRepository, accounts *AccountService) *OrderService {
	return &OrderService{
		repo:        repo,
		accountsSvc: accounts,
		timeNowFn:   time.Now,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, input CreateOrderInput) (domain.Order, error) {
	if input.BookID == "" || !domain.BookExists(input.BookID) {
		return domain.Order{}, ErrOrderBookNotFound
	}
	if input.Quantity <= 0 {
		return domain.Order{}, ErrOrderInvalidQuantity
	}
	price, err := d64.Parse(input.Price)
	if err != nil || price.Cmp(d64.Zero) <= 0 {
		return domain.Order{}, ErrOrderInvalidPrice
	}

	totalCost := price.Mul(d64.NewFromInt64(input.Quantity))
	if _, err := s.accountsSvc.ReserveFunds(ctx, input.AccountID, totalCost); err != nil {
		return domain.Order{}, err
	}

	now := s.timeNowFn()
	id := generateID("o", now)
	order := domain.Order{
		ID:         id,
		Type:       input.Type,
		LimitPrice: price,
		Quantity:   input.Quantity,
		AcountID:   input.AccountID,
		BookID:     input.BookID,
		Currency:   input.Currency,
		Status:     domain.PENDING,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	saved, err := s.repo.Save(ctx, order)
	if err != nil {
		if _, releaseErr := s.accountsSvc.ReleaseFunds(ctx, input.AccountID, totalCost); releaseErr != nil {
			err = errors.Join(err, releaseErr)
		}
		return domain.Order{}, err
	}
	return saved, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, id string) (domain.Order, error) {
	ord, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Order{}, ErrOrderNotFound
	}
	if ord.Status != domain.PENDING {
		return domain.Order{}, ErrOrderNotPending
	}

	ord.Status = domain.CANCELLED
	ord.UpdatedAt = s.timeNowFn()

	updated, err := s.repo.Update(ctx, ord)
	if err != nil {
		return domain.Order{}, err
	}

	totalCost := ord.LimitPrice.Mul(d64.NewFromInt64(ord.Quantity))
	if totalCost.Cmp(d64.Zero) > 0 {
		if _, releaseErr := s.accountsSvc.ReleaseFunds(ctx, ord.AcountID, totalCost); releaseErr != nil {
			return domain.Order{}, releaseErr
		}
	}
	return updated, nil
}

func (s *OrderService) GetOrder(ctx context.Context, id string) (domain.Order, error) {
	return s.repo.GetByID(ctx, id)
}
