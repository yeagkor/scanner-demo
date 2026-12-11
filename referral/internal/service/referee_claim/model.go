package refereeclaim

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
	profileservice "github.com/yeagkor/scanner-demo/referral/internal/service/profile"
)

type Repository interface {
	Create(ctx context.Context, param *repo.CreateRefereeClaimParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateRefereeClaimParam) (int64, error)
	GetById(ctx context.Context, claimId int64) (*entity.RefereeClaims, error)
	GetByIdTx(ctx context.Context, tx *sql.Tx, claimId int64) (*entity.RefereeClaims, error)
	GetAllocatedByReferredUserId(ctx context.Context, referredUserId int64) (*entity.RefereeClaims, error)
	GetAllocatedByReferredUserIdTx(ctx context.Context, tx *sql.Tx, referredUserId int64) (*entity.RefereeClaims, error)
	GetByReferredUserId(ctx context.Context, referredUserId int64) (*entity.RefereeClaims, error)
	GetByReferredUserIdTx(ctx context.Context, tx *sql.Tx, referredUserId int64) (*entity.RefereeClaims, error)
	ListByReferrerId(ctx context.Context, referrerId int64, limit, offset int) ([]entity.RefereeClaims, int32, error)
	MarkConsumedTx(ctx context.Context, tx *sql.Tx, param *repo.MarkRefereeClaimConsumedParam) error
}

type ProfileService interface {
	GetReferrerIdByToken(ctx context.Context, referralToken string) (int64, error)
}

type CreateParam struct {
	ReferredUserId int64
	ReferralToken  string
}

type ConsumeParam struct {
	ReferredUserId int64
	PaymentId      int64
}

type ClaimView struct {
	ClaimId         int64
	ReferredUserId  int64
	ReferrerId      int64
	ReferralToken   string
	DiscountPercent int
	Status          entity.ClaimsStatus
	CreatedAt       time.Time
	UpdatedAt       time.Time
	ConsumedAt      *time.Time
}

type ClaimAdminView struct {
	ClaimId           int64
	ReferredUserId    int64
	ReferrerId        int64
	ConsumedPaymentId *int64
	ReferralToken     string
	DiscountPercent   int
	Status            entity.ClaimsStatus
	CreatedAt         time.Time
	UpdatedAt         time.Time
	ConsumedAt        *time.Time
}

func validateReferralToken(token string) error {
	return profileservice.ValidateReferralToken(token)
}

func handleCreateError(err error) error {
	if errors.Is(err, repo.ErrReferredUserNotFound) {
		return service.ErrReferredUserNotFound
	}
	if errors.Is(err, repo.ErrReferrerNotFound) {
		return service.ErrReferrerNotFound
	}
	if errors.Is(err, repo.ErrClaimAlreadyExists) {
		return service.ErrClaimAlreadyExists
	}

	return err
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrClaimNotFound) {
		return service.ErrClaimNotFound
	}

	return err
}

func handleConsumeError(err error) error {
	if errors.Is(err, repo.ErrClaimNotFound) {
		return service.ErrClaimNotFound
	}
	if errors.Is(err, repo.ErrClaimNotAllocated) {
		return service.ErrClaimNotAllocated
	}
	if errors.Is(err, repo.ErrPaymentNotFound) {
		return service.ErrPaymentNotFound
	}
	if errors.Is(err, repo.ErrClaimAlreadyExists) {
		return service.ErrClaimAlreadyExists
	}

	return err
}

func toClaimView(claim *entity.RefereeClaims) *ClaimView {
	return &ClaimView{
		ClaimId:         claim.ClaimId,
		ReferredUserId:  claim.ReferredUserId,
		ReferrerId:      claim.ReferrerId,
		ReferralToken:   claim.ReferralToken,
		DiscountPercent: claim.DiscountPercent,
		Status:          claim.Status,
		CreatedAt:       claim.CreatedAt,
		UpdatedAt:       claim.UpdatedAt,
		ConsumedAt:      claim.ConsumedAt,
	}
}

func toClaimAdminView(claim *entity.RefereeClaims) *ClaimAdminView {
	return &ClaimAdminView{
		ClaimId:           claim.ClaimId,
		ReferredUserId:    claim.ReferredUserId,
		ReferrerId:        claim.ReferrerId,
		ConsumedPaymentId: claim.ComsumedPaymentId,
		ReferralToken:     claim.ReferralToken,
		DiscountPercent:   claim.DiscountPercent,
		Status:            claim.Status,
		CreatedAt:         claim.CreatedAt,
		UpdatedAt:         claim.UpdatedAt,
		ConsumedAt:        claim.ConsumedAt,
	}
}
