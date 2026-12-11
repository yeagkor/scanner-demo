package entity

import "encoding/json"

type CryptoPayment struct {
	Payment

	Uuid      string
	ToAddress string
	Link      string

	AmountCrypto *float64
	AmountUSD    float64
	AmountFiat   float64
	Fiat         string

	AmountToPay    *float64
	AmountToPayUSD *float64
	AmountPaid     *float64
	AmountPaidUSD  *float64

	Fee           *float64
	FeeUSD        float64
	ServiceFee    *float64
	ServiceFeeUSD float64

	CryptoCurrency *string
	CryptoNetwork  *string

	ProviderData json.RawMessage
}
