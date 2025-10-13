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
	ErrAccountNotFound      = errors.New("account not found")
	ErrInvalidAccount       = errors.New("invalid account")
	ErrAccountAlreadyExists = errors.New("account already exists")
	ErrInsufficientFunds    = errors.New("insufficient funds")
	ErrInvalidReserveAmount = errors.New("invalid reserve amount")
	ErrInvalidReleaseAmount = errors.New("invalid release amount")
)

// AccountService handles creation and retrieval of accounts.
type AccountService struct {
	repo repository.AccountRepository
}

// NewAccountService constructs an AccountService with the provided repository.
func NewAccountService(repo repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

// CreateAccount persists a new account and generates an ID when one is not provided.
func (s *AccountService) CreateAccount(ctx context.Context, a domain.Account) (domain.Account, error) {
	if a.UserID == "" || !domain.IsValidCurrency(a.Currency) {
		return domain.Account{}, ErrInvalidAccount
	}
	if existing, err := s.repo.GetByUserAndCurrency(ctx, a.UserID, a.Currency); err == nil && existing.ID != "" {
		return domain.Account{}, ErrAccountAlreadyExists
	} else if err != nil && !errors.Is(err, repository.ErrAccountRepoNotFound) {
		return domain.Account{}, err
	}
	if a.ID == "" {
		a.ID = generateID("a", time.Now())
	}
	return s.repo.Save(ctx, a)
}

// GetAccount fetches an account by ID, translating repository sentinel errors.
func (s *AccountService) GetAccount(ctx context.Context, id string) (domain.Account, error) {
	acc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrAccountRepoNotFound) {
			return domain.Account{}, ErrAccountNotFound
		}
		return domain.Account{}, err
	}
	return acc, nil
}

// ReserveFunds moves amount from available to locked balance.
func (s *AccountService) ReserveFunds(ctx context.Context, accountID string, amount d64.Decimal) (domain.Account, error) {
	if amount.Cmp(d64.Zero) <= 0 {
		return domain.Account{}, ErrInvalidReserveAmount
	}
	acc, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrAccountRepoNotFound) {
			return domain.Account{}, ErrAccountNotFound
		}
		return domain.Account{}, err
	}
	if acc.AvailableBalance.Cmp(amount) < 0 {
		return domain.Account{}, ErrInsufficientFunds
	}
	acc.AvailableBalance = acc.AvailableBalance.Sub(amount)
	acc.LockedBalance = acc.LockedBalance.Add(amount)
	return s.repo.Save(ctx, acc)
}

// ReleaseFunds moves amount from locked to available balance.
func (s *AccountService) ReleaseFunds(ctx context.Context, accountID string, amount d64.Decimal) (domain.Account, error) {
	if amount.Cmp(d64.Zero) <= 0 {
		return domain.Account{}, ErrInvalidReleaseAmount
	}
	acc, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrAccountRepoNotFound) {
			return domain.Account{}, ErrAccountNotFound
		}
		return domain.Account{}, err
	}
	if acc.LockedBalance.Cmp(amount) < 0 {
		return domain.Account{}, ErrInvalidReleaseAmount
	}
	acc.LockedBalance = acc.LockedBalance.Sub(amount)
	acc.AvailableBalance = acc.AvailableBalance.Add(amount)
	return s.repo.Save(ctx, acc)
}
