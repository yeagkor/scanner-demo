package withdrawal

type tempCryptoWithdrawalUser struct {
	CryptoCurrency *string
	CryptoNetwork  *string
	ToAddress      *string
	AmountCrypto   *float64
	FeeCrypto      *float64
}

type tempCryptoWithdrawalAdmin struct {
	CryptoCurrency *string
	CryptoNetwork  *string
	ToAddress      *string
	AmountCrypto   *float64
	FeeCrypto      *float64
}

func isValidCryptoWithdrawalUser(w tempCryptoWithdrawalUser) bool {
	if w.CryptoCurrency == nil || w.CryptoNetwork == nil || w.ToAddress == nil {
		return false
	}
	return true
}

func isValidCryptoWithdrawalAdmin(w tempCryptoWithdrawalAdmin) bool {
	if w.CryptoCurrency == nil || w.CryptoNetwork == nil || w.ToAddress == nil {
		return false
	}
	return true
}
