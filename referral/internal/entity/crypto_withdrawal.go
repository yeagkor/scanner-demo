package entity

type CryptoWithdrawal struct {
	WithdrawalId int64

	CryptoCurrency string
	CryptoNetwork  string
	ToAddress      string

	AmountCrypto *float64
	FeeCrypto    *float64
}
