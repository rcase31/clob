package domain

type Book struct {
	ID        string
	Pair      [2]CurrencyPair
	Bids      []Order
	Asks      []Order
	CreatedAt int64
	UpdatedAt int64
}

var Catalogue map[CurrencySymbol]map[CurrencySymbol]Book
