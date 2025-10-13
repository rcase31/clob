package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/rcase31/clob/internal/domain"
)

var ErrAccountRepoNotFound = errors.New("account not found in repository")

type MemoryAccountRepository struct {
	mu       sync.RWMutex
	accounts map[string]domain.Account
}

func NewMemoryAccountRepository() *MemoryAccountRepository {
	return &MemoryAccountRepository{
		accounts: make(map[string]domain.Account),
	}
}

func (r *MemoryAccountRepository) Save(ctx context.Context, a domain.Account) (domain.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.accounts[a.ID] = a
	return a, nil
}

func (r *MemoryAccountRepository) GetByID(ctx context.Context, id string) (domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.accounts[id]
	if !ok {
		return domain.Account{}, ErrAccountRepoNotFound
	}
	return a, nil
}

func (r *MemoryAccountRepository) GetByUserAndCurrency(ctx context.Context, userID string, currency domain.CurrencySymbol) (domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, a := range r.accounts {
		if a.UserID == userID && a.Currency == currency {
			return a, nil
		}
	}
	return domain.Account{}, ErrAccountRepoNotFound
}
