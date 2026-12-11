package gen

const (
	ErrInvalidWithdrawalId       = "INVALID_WITHDRAWAL_ID"
	ErrInvalidReferrerId         = "INVALID_REFERRER_ID"
	ErrInvalidReferredUserId     = "INVALID_REFERRER_USER_ID"
	ErrInvalidPaymentAmountUSD   = "INVALID_PAYMENT_AMOUNT_USD"
	ErrInvalidAmountUSD          = "INVALID_AMOUNT_USD"
	ErrNilWithdrawalMethod       = "NIL_WITHDRAWAL_METHOD"
	ErrInvalidWithdrawalMethod   = "INVALID_WITHDRAWAL_METHOD"
	ErrAmountUSDLessMin          = "AMOUNT_USD_LESS_MIN"
	ErrAmountUSDMoreMax          = "AMOUNT_USD_MORE_MAX"
	ErrInvalidFeeCrypto          = "INVALID_FEE_CRYPTO"
	ErrUnsupportedCryptoCurrency = "UNSUPPORTED_CRYPTO_CURRENCY"
	ErrUnsupportedCryptoNetwork  = "UNSUPPORTED_CRYPTO_NETWORK"

	ErrReferrerNotFound     = "REFERRER_NOT_FOUND"
	ErrReferredUserNotFound = "REFERRER_USER_NOT_FOUND"
	ErrProfileNotFound      = "PROFILE_NOT_FOUND"
	ErrEarningNotFound      = "EARNING_NOT_FOUND"
	ErrWithdrawalNotFound   = "WITHDRAWAL_NOT_FOUND"

	ErrProfileAlreadyExists          = "PROFILE_ALREADY_EXISTS"
	ErrEarningAlreadyExists          = "EARNING_ALREADY_EXISTS"
	ErrUserHasActiveWithdrawal       = "USER_HAS_ACTIVE_WITHDRAWAL"
	ErrWithdrawalStatusNotCreated    = "WITHDRAWAL_STATUS_NOT_CREATED"
	ErrWithdrawalStatusNotProcessing = "WITHDRAWAL_STATUS_NOT_PROCESSING"
	ErrWithdrawalCompleted           = "WITHDRAWAL_COMPLETED"
	ErrWithdrawalCancelled           = "WITHDRAWAL_CANCELLED"

	ErrWithdrawalAccessDenied = "WITHDRAWAL_ACCESS_DENIED"

	ErrNotEnoughBalance = "NOT_ENOUGH_BALANCE"

	ErrBenefitNotFound            = "BENEFIT_NOT_FOUND"
	ErrBenefitAlreadyExists       = "BENEFIT_ALREADY_EXISTS"

	ErrClaimNotFound      = "CLAIM_NOT_FOUND"
	ErrClaimAlreadyExists = "CLAIM_ALREADY_EXISTS"
	ErrClaimNotAllocated  = "CLAIM_NOT_ALLOCATED"

	ErrInvalidDiscountPercent     = "INVALID_DISCOUNT_PERCENT"
	ErrInvalidBenefitId           = "INVALID_BENEFIT_ID"
	ErrInvalidClaimId             = "INVALID_CLAIM_ID"
	ErrReferralTokenAlreadyExists = "REFERRAL_TOKEN_ALREADY_EXISTS"
)
