package refereebenefit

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
	Create(ctx context.Context, param *repo.CreateRefereeBenefitParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateRefereeBenefitParam) (int64, error)
	GetById(ctx context.Context, benefitId int64) (*entity.RefereeBenifit, error)
	GetByIdTx(ctx context.Context, tx *sql.Tx, benefitId int64) (*entity.RefereeBenifit, error)
	GetActiveByReferrerId(ctx context.Context, referrerId int64) (*entity.RefereeBenifit, error)
	GetByReferrerId(ctx context.Context, referrerId int64) (*entity.RefereeBenifit, error)
	Update(ctx context.Context, benefit *entity.RefereeBenifit) error
	UpdateTx(ctx context.Context, tx *sql.Tx, benefit *entity.RefereeBenifit) error
}

type CreateParam struct {
	ReferrerId      int64
	CreatedBy       int64
	DiscountPercent int
}

type UpdateParam struct {
	BenefitId       int64
	UpdatedBy       int64
	DiscountPercent *int
	IsActive        *bool
}

type BenefitAdminView struct {
	BenefitId       int64
	ReferrerId      int64
	CreatedBy       int64
	UpdatedBy       int64
	DiscountPercent int
	IsActive        bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (s *Service) validateDiscountPercent(discountPercent int) error {
	if discountPercent <= 0 || discountPercent > s.maxRefereeDiscountPercent {
		return service.ErrInvalidDiscountPercent
	}

	return nil
}

func handleCreateError(err error) error {
	if errors.Is(err, repo.ErrReferrerNotFound) {
		return service.ErrReferrerNotFound
	}
	if errors.Is(err, repo.ErrCreatedByNotFound) {
		return service.ErrCreatedByNotFound
	}
	if errors.Is(err, repo.ErrUpdatedByNotFound) {
		return service.ErrUpdatedByNotFound
	}
	if errors.Is(err, repo.ErrBenefitAlreadyExists) {
		return service.ErrBenefitAlreadyExists
	}

	return err
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrBenefitNotFound) {
		return service.ErrBenefitNotFound
	}

	return err
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrBenefitNotFound) {
		return service.ErrBenefitNotFound
	}
	if errors.Is(err, repo.ErrUpdatedByNotFound) {
		return service.ErrUpdatedByNotFound
	}
	if errors.Is(err, repo.ErrBenefitAlreadyExists) {
		return service.ErrBenefitAlreadyExists
	}

	return err
}

func toBenefitAdminView(benefit *entity.RefereeBenifit) *BenefitAdminView {
	return &BenefitAdminView{
		BenefitId:       benefit.BenifitId,
		ReferrerId:      benefit.ReferrerId,
		CreatedBy:       benefit.CreatedBy,
		UpdatedBy:       benefit.UpdatedBy,
		DiscountPercent: benefit.DiscountPercent,
		IsActive:        benefit.IsActive,
		CreatedAt:       benefit.CreatedAt,
		UpdatedAt:       benefit.UpdatedAt,
	}
}
