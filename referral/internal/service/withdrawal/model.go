package withdrawal

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
)

var (
	validWithdrawalMethods = map[entity.WithdrawalMethod]struct{}{
		entity.WithdrawalMethodCrypto: {},
	}
)

type Repository interface {
	CreateCrypto(ctx context.Context, param *repo.CreateCryptoWithdrawalParam) (int64, error)
	CreateCryptoTx(ctx context.Context, tx *sql.Tx, param *repo.CreateCryptoWithdrawalParam) (int64, error)
	Get(ctx context.Context, withdrawalId int64) (*entity.Withdrawal, error)
	GetTx(ctx context.Context, tx *sql.Tx, withdrawalId int64) (*entity.Withdrawal, error)
	GetCrypto(ctx context.Context, withdrawalId int64) (*entity.CryptoWithdrawal, error)
	GetCryptoTx(ctx context.Context, tx *sql.Tx, withdrawalId int64) (*entity.CryptoWithdrawal, error)
	ListUserWithdrawalsUser(ctx context.Context, userId int64, limit, offset int) ([]WithdrawalUserView, int32, error)
	ListUserWithdrawalsAdmin(ctx context.Context, userId int64, limit, offset int) ([]WithdrawalAdminView, int32, error)
	ListCreatedWithdrawals(ctx context.Context, limit, offset int) ([]WithdrawalAdminView, int32, error)
	Update(ctx context.Context, withdrawal *entity.Withdrawal) error
	UpdateTx(ctx context.Context, tx *sql.Tx, withdrawal *entity.Withdrawal) error
	UpdateCrypto(ctx context.Context, withdrawal *entity.CryptoWithdrawal) error
	UpdateCryptoTx(ctx context.Context, tx *sql.Tx, withdrawal *entity.CryptoWithdrawal) error
}

type ProfileService interface {
	RefundBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
	DeductBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
	IncreaseTotalWithdrawn(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
}

type AuthClient interface {
	ValidateTotpCode(parent context.Context, userId int64, totpCode *string) error
	IsAdmin(parent context.Context, userId int64) (bool, error)
}

type WithdrawalInfo struct {
	MinWithdrawalAmount float64
	MaxWithdrawalAmount float64
	CryptoMethods       map[string][]string
}

type CryptoWithdrawalUserView struct {
	CryptoCurrency string
	CryptoNetwork  string
	ToAddress      string

	AmountCrypto *float64
	FeeCrypto    *float64
}

type CryptoWithdrawalAdminView struct {
	CryptoCurrency string
	CryptoNetwork  string
	ToAddress      string

	AmountCrypto *float64
	FeeCrypto    *float64
}

type WithdrawalUserView struct {
	WithdrawalId int64

	AmountUSD float64

	Status entity.WithdrawalStatus
	Method entity.WithdrawalMethod

	CreatedAt   time.Time
	CompletedAt *time.Time
	CancelledAt *time.Time

	CancellationReason *string

	Crypto *CryptoWithdrawalUserView
}

type WithdrawalAdminView struct {
	WithdrawalId int64
	ReferrerId   int64
	ProcessedBy  *int64

	AmountUSD float64

	Status entity.WithdrawalStatus
	Method entity.WithdrawalMethod

	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	CancelledAt *time.Time

	CancellationReason *string

	Crypto *CryptoWithdrawalAdminView
}

type CreateCryptoWithdrawalDetails struct {
	CryptoCurrency string
	CryptoNetwork  string
	ToAddress      string
}

type CreateWithdrawalParam struct {
	ReferrerId int64

	AmountUSD float64

	Method entity.WithdrawalMethod

	CryptoDetails *CreateCryptoWithdrawalDetails

	TotpCode *string
}

type ConfirmCryptoWithdrawalDetails struct {
	AmountCrypto float64
	FeeCrypto    float64
}

type ConfirmWithdrawalParam struct {
	WithdrawalId int64
	CallerId     int64

	CryptoDetails *ConfirmCryptoWithdrawalDetails
}

type CancelWithdrawalParam struct {
	WithdrawalId       int64
	CallerId           int64
	CancellationReason *string
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

func validateAmountUSD(amountUSD, minAmount, maxAmount float64) error {
	if amountUSD < minAmount {
		return service.ErrAmountUSDLessMin
	}
	if amountUSD > maxAmount {
		return service.ErrAmountUSDMoreMax
	}

	return nil
}

func deepCopyCryptoMethods(cryptoMethods map[string][]string) map[string][]string {
	copyMap := make(map[string][]string, len(cryptoMethods))
	for coin, networks := range cryptoMethods {
		copyNetworks := make([]string, len(networks))
		copy(copyNetworks, networks)

		copyMap[coin] = copyNetworks
	}

	return copyMap
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrWithdrawalNotFound) {
		return service.ErrWithdrawalNotFound
	}

	return err
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrWithdrawalNotFound) {
		return service.ErrWithdrawalNotFound
	}

	return handleViolationError(err)
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}
	if errors.Is(err, repo.ErrReferrerNotFound) {
		return service.ErrReferrerNotFound
	}
	if errors.Is(err, repo.ErrUserHasActiveWithdrawal) {
		return service.ErrUserHasActiveWithdrawal
	}
	if errors.Is(err, repo.ErrWithdrawalCompleted) {
		return service.ErrWithdrawalCompleted
	}
	if errors.Is(err, repo.ErrWithdrawalCancelled) {
		return service.ErrWithdrawalCancelled
	}

	return err
}
