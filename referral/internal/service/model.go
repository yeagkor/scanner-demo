package service

import (
	"context"
	"errors"
)

const (
	MaxLimit = 100
)

var (
	ErrUserNotFound              = errors.New("user not found")
	ErrReferrerNotFound          = errors.New("referrer not found")
	ErrReferredUserNotFound      = errors.New("referred user not found")
	ErrPaymentNotFound           = errors.New("payment not found")
	ErrEarningNotFound           = errors.New("earning not found")
	ErrProfileNotFound           = errors.New("profile not found")
	ErrWithdrawalNotFound        = errors.New("withdrawal not found")
	ErrNilDetails                = errors.New("nil details")
	ErrUnsupportedCryptoCurrency = errors.New("unsupported crypto currency")
	ErrUnsupportedCryptoNetwork  = errors.New("unsupported crypto network")

	ErrEarningAlreadyExists          = errors.New("earning already exists")
	ErrProfileAlreadyExists          = errors.New("profile already exists")
	ErrReferralTokenAlreadyExists    = errors.New("referral token already exists")
	ErrEarningAlreadyApplied         = errors.New("earning already applied")
	ErrUserHasActiveWithdrawal       = errors.New("user has active withdrawal")
	ErrWithdrawalCompleted           = errors.New("withdrawal completed")
	ErrWithdrawalCancelled           = errors.New("withdrawal cancelled")
	ErrWithdrawalStatusNotProcessing = errors.New("withdrawal status not processing")
	ErrWithdrawalStatusNotCreated    = errors.New("withdrawal status not created")

	ErrInvalidPaymentAmount    = errors.New("invalid payment amount")
	ErrInvalidReferralToken    = errors.New("invalid referral token")
	ErrInvalidPage             = errors.New("invalid page")
	ErrInvalidLimit            = errors.New("invalid limit")
	ErrAmountUSDLessMin        = errors.New("amount is less than min")
	ErrAmountUSDMoreMax        = errors.New("amount is more than max")
	ErrInvalidWithdrawalMethod = errors.New("invalid withdrawal method")

	ErrNotEnoughBalance = errors.New("not enough balance")

	ErrBenefitNotFound      = errors.New("benefit not found")
	ErrBenefitAlreadyExists = errors.New("benefit already exists")
	ErrCreatedByNotFound    = errors.New("created by not found")
	ErrUpdatedByNotFound    = errors.New("updated by not found")

	ErrClaimNotFound      = errors.New("claim not found")
	ErrClaimAlreadyExists = errors.New("claim already exists")
	ErrClaimNotAllocated  = errors.New("claim not allocated")

	ErrInvalidDiscountPercent = errors.New("invalid discount percent")

	ErrNotAdmin               = errors.New("not admin")
	ErrWithdrawalAccessDenied = errors.New("withdrawal access denied")
)

type AuthClient interface {
	GetUserReferralsCount(ctx context.Context, userId int64) (int32, error)
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

func ValidatePageAndLimit(page, limit int) error {
	if page <= 0 {
		return ErrInvalidPage
	}
	if limit <= 0 || limit > MaxLimit {
		return ErrInvalidLimit
	}

	return nil
}
