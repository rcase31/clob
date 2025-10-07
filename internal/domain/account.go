package domain

import "github.com/anz-bank/decimal/d64"

type Account struct {
	ID               string
	UserID           string
	AvailableBalance d64.Decimal
	LockedBalance    d64.Decimal
	Currency         CurrencySymbol
}
