package payment

import "encoding/json"

type tempCryptoPaymentForUser struct {
	Uuid *string
	Link *string

	AmountToPay    *float64
	AmountToPayUSD *float64
	AmountPaid     *float64
	AmountPaidUSD  *float64

	CryptoCurrency *string
	CryptoNetwork  *string
}

type tempCryptoPaymentForAdmin struct {
	Uuid      *string
	ToAddress *string
	Link      *string

	AmountCrypto *float64
	AmountUSD    *float64
	AmountFiat   *float64
	Fiat         *string

	AmountToPay    *float64
	AmountToPayUSD *float64
	AmountPaid     *float64
	AmountPaidUSD  *float64

	Fee           *float64
	FeeUSD        *float64
	ServiceFee    *float64
	ServiceFeeUSD *float64

	CryptoCurrency *string
	CryptoNetwork  *string

	ProviderData *json.RawMessage
}

func isValidCryptoPaymentForUser(p tempCryptoPaymentForUser) bool {
	if p.Uuid == nil || p.Link == nil {
		return false
	}

	return true
}

func isValidCryptoPaymentForAdmin(p tempCryptoPaymentForAdmin) bool {
	if p.Uuid == nil || p.ToAddress == nil || p.Link == nil ||
		p.AmountUSD == nil || p.AmountFiat == nil || p.Fiat == nil ||
		p.FeeUSD == nil || p.ServiceFeeUSD == nil || p.ProviderData == nil {

		return false
	}

	return true
}
