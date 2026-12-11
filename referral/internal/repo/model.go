package repo

import (
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/referral/internal/entity"
)

var (
	ErrUserNotFound         = errors.New("user not found")
	ErrReferrerNotFound     = errors.New("referrer not found")
	ErrReferredUserNotFound = errors.New("referred user not found")
	ErrPaymentNotFound      = errors.New("payment not found")
	ErrEarningNotFound      = errors.New("earning not found")
	ErrProfileNotFound      = errors.New("profile not found")
	ErrWithdrawalNotFound   = errors.New("withdrawal not found")

	ErrEarningAlreadyExists       = errors.New("earning already exists")
	ErrProfileAlreadyExists       = errors.New("profile already exists")
	ErrReferralTokenAlreadyExists = errors.New("referral token already exists")
	ErrEarningAlreadyApplied      = errors.New("earning already applied")
	ErrWithdrawalCompleted        = errors.New("withdrawal completed")
	ErrWithdrawalCancelled        = errors.New("withdrawal cancelled")
	ErrUserHasActiveWithdrawal    = errors.New("user has active withdrawal")

	ErrNotEnoughBalance = errors.New("not enough balance")

	ErrBenefitNotFound      = errors.New("benefit not found")
	ErrBenefitAlreadyExists = errors.New("benefit already exists")
	ErrCreatedByNotFound    = errors.New("created by not found")
	ErrUpdatedByNotFound    = errors.New("updated by not found")

	ErrClaimNotFound      = errors.New("claim not found")
	ErrClaimAlreadyExists = errors.New("claim already exists")
	ErrClaimNotAllocated  = errors.New("claim not allocated")
)

type CreateProfileParam struct {
	ReferrerId    int64
	ReferralToken string
}

type CreateEarningParam struct {
	ReferrerId     int64
	ReferredUserId int64
	PaymentId      int64

	PaymentAmountUSD float64
	Percent          int
	AmountUSD        float64

	AvailableAfter time.Duration
}

type CreateWithdrawalParam struct {
	ReferrerId int64
	Method     entity.WithdrawalMethod
	AmountUSD  float64
}

type CreateCryptoWithdrawalParam struct {
	ReferrerId     int64
	AmountUSD      float64
	CryptoCurrency string
	CryptoNetwork  string
	ToAddress      string
}

type ConfirmCryptoWithdrawalParam struct {
	WithdrawalId int64
	ProcessedBy  int64

	AmountCrypto float64
	FeeCrypto    float64
}

type CreateRefereeBenefitParam struct {
	ReferrerId      int64
	CreatedBy       int64
	UpdatedBy       int64
	DiscountPercent int
	IsActive        bool
}

type CreateRefereeClaimParam struct {
	ReferredUserId  int64
	ReferrerId      int64
	ReferralToken   string
	DiscountPercent int
}

type MarkRefereeClaimConsumedParam struct {
	ClaimId   int64
	PaymentId int64
}
