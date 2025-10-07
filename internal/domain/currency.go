package domain

import "slices"

type CurrencySymbol string

const (
	BTC  CurrencySymbol = "BTC"
	ETH  CurrencySymbol = "ETH"
	USDT CurrencySymbol = "USDT"
	USDC CurrencySymbol = "USDC"
	DAI  CurrencySymbol = "DAI"
	BNB  CurrencySymbol = "BNB"
	BUSD CurrencySymbol = "BUSD"
	USD  CurrencySymbol = "USD"
	BRL  CurrencySymbol = "BRL"
	EUR  CurrencySymbol = "EUR"
	GBP  CurrencySymbol = "GBP"
	JPY  CurrencySymbol = "JPY"
	AUD  CurrencySymbol = "AUD"
	CAD  CurrencySymbol = "CAD"
)

var ValidCurrencySymbols = []CurrencySymbol{
	BTC,
	ETH,
	USDT,
	USDC,
	DAI,
	BNB,
	BUSD,
	USD,
	BRL,
	EUR,
	GBP,
	JPY,
	AUD,
	CAD,
}

func IsValidCurrency[S ~string](symbol S) bool {
	return slices.Contains(ValidCurrencySymbols, CurrencySymbol(symbol))
}
