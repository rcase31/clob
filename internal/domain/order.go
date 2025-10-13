package domain

import (
	"time"

	"github.com/anz-bank/decimal/d64"
)

type OrderType string

const (
	BUY  OrderType = "BUY"
	SELL OrderType = "SELL"
)

type OrderStatus string

const (
	PENDING   OrderStatus = "PENDING"
	FILLED    OrderStatus = "FILLED"
	CANCELLED OrderStatus = "CANCELLED"
)

type Order struct {
	ID         string
	Type       OrderType
	LimitPrice d64.Decimal
	Quantity   int64
	AcountID   string
	BookID     string
	Currency   CurrencySymbol
	Status     OrderStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
