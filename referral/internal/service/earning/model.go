package earning

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
)

type Repository interface {
	Create(ctx context.Context, param *repo.CreateEarningParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateEarningParam) (int64, error)
	GetUserEarningsStats(ctx context.Context, userId int64) (*EarningsStats, error)
	ListUserEarningsUser(ctx context.Context, userId int64, limit, offset int) ([]EarningUserView, int32, error)
	ListUserEarningsAdmin(ctx context.Context, userId int64, limit, offset int) ([]EarningAdminView, int32, error)
	ListReadyToApply(ctx context.Context, limit int) ([]entity.ReferralEarning, error)
	Update(ctx context.Context, earning *entity.ReferralEarning) error
	UpdateTx(ctx context.Context, tx *sql.Tx, earning *entity.ReferralEarning) error
	MarkAppliedTx(ctx context.Context, tx *sql.Tx, earningId int64) error
}

type ProfileService interface {
	IncreaseBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
}

type EarningsStats struct {
	PendingUSD       float64
	EarningsCount    int32
	EarnedLast30Days float64
	CurrentPercent   int32
}

type EarningUserView struct {
	EarningId int64

	ReferredUserId int64

	PaymentAmountUSD float64
	Percent          int
	AmountUSD        float64
	BalanceApplied   bool

	AvailableAt time.Time

	Reversed bool
}

type EarningAdminView struct {
	EarningId int64

	ReferrerId     int64
	ReferredUserId int64
	PaymentId      int64

	PaymentAmountUSD float64
	Percent          int
	AmountUSD        float64
	BalanceApplied   bool

	CreatedAt   time.Time
	UpdatedAt   time.Time
	AvailableAt time.Time

	Reversed   bool
	ReversedAt *time.Time
}

type CreateParam struct {
	ReferrerId       int64
	ReferredUserId   int64
	PaymentId        int64
	PaymentAmountUSD float64
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrEarningNotFound) {
		return service.ErrEarningNotFound
	}
	if errors.Is(err, repo.ErrEarningAlreadyApplied) {
		return service.ErrEarningAlreadyApplied
	}

	return err
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrReferrerNotFound) {
		return service.ErrReferrerNotFound
	}
	if errors.Is(err, repo.ErrReferredUserNotFound) {
		return service.ErrReferredUserNotFound
	}
	if errors.Is(err, repo.ErrPaymentNotFound) {
		return service.ErrPaymentNotFound
	}
	if errors.Is(err, repo.ErrEarningAlreadyExists) {
		return service.ErrEarningAlreadyExists
	}

	return err
}
