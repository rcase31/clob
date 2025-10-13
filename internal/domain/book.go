package domain

type Book struct {
	ID    string
	Base  CurrencySymbol
	Quote CurrencySymbol
}

var predefinedBooks = []Book{
	{ID: "BTC-USD", Base: BTC, Quote: USD},
	{ID: "ETH-USD", Base: ETH, Quote: USD},
	{ID: "BTC-USDT", Base: BTC, Quote: USDT},
	{ID: "ETH-BRL", Base: ETH, Quote: BRL},
}

var booksByID = func() map[string]Book {
	m := make(map[string]Book, len(predefinedBooks))
	for _, b := range predefinedBooks {
		m[b.ID] = b
	}
	return m
}()

func ListBooks() []Book {
	out := make([]Book, len(predefinedBooks))
	copy(out, predefinedBooks)
	return out
}

func BookExists(id string) bool {
	_, ok := booksByID[id]
	return ok
}
