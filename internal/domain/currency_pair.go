package domain

type CurrencyPair [2]CurrencySymbol

func NewCurrencyPair(base, quote CurrencySymbol) CurrencyPair {
	return CurrencyPair{base, quote}
}
