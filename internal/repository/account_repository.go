package repository

import (
	"context"

	"github.com/rcase31/clob/internal/domain"
)

// AccountRepository defines persistence operations for accounts.
type AccountRepository interface {
	Save(ctx context.Context, a domain.Account) (domain.Account, error)
	GetByID(ctx context.Context, id string) (domain.Account, error)
	GetByUserAndCurrency(ctx context.Context, userID string, currency domain.CurrencySymbol) (domain.Account, error)
}
