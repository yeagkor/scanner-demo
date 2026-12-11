package refereeclaim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
	profileservice "github.com/yeagkor/scanner-demo/referral/internal/service/profile"
	refereebenefit "github.com/yeagkor/scanner-demo/referral/internal/service/referee_benefit"
)

type Service struct {
	db             *sql.DB
	repo           Repository
	profileService ProfileService
	benefitService *refereebenefit.Service
	authClient     service.AuthClient
}

func NewService(db *sql.DB, repo Repository, profileService ProfileService,
	benefitService *refereebenefit.Service, authClient service.AuthClient) *Service {
	return &Service{
		db:             db,
		repo:           repo,
		profileService: profileService,
		benefitService: benefitService,
		authClient:     authClient,
	}
}

func (s *Service) Create(ctx context.Context, param CreateParam) (int64, error) {
	const op = "service.refereeclaim.Create"

	if err := validateReferralToken(param.ReferralToken); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	referralToken := profileservice.NormalizeReferralToken(param.ReferralToken)

	existing, err := s.repo.GetAllocatedByReferredUserId(ctx, param.ReferredUserId)
	if err == nil {
		return existing.ClaimId, nil
	}
	if !errors.Is(err, repo.ErrClaimNotFound) {
		return 0, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	referrerId, err := s.profileService.GetReferrerIdByToken(ctx, referralToken)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	benefit, err := s.benefitService.GetActiveByReferrerId(ctx, referrerId)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	claimId, err := s.repo.Create(ctx, &repo.CreateRefereeClaimParam{
		ReferredUserId:  param.ReferredUserId,
		ReferrerId:      referrerId,
		ReferralToken:   referralToken,
		DiscountPercent: benefit.DiscountPercent,
	})
	if err != nil {
		if errors.Is(err, repo.ErrClaimAlreadyExists) {
			existing, getErr := s.repo.GetAllocatedByReferredUserId(ctx, param.ReferredUserId)
			if getErr == nil {
				return existing.ClaimId, nil
			}
		}
		return 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return claimId, nil
}

func (s *Service) GetAllocated(ctx context.Context, referredUserId int64) (*ClaimView, error) {
	const op = "service.refereeclaim.GetAllocated"

	claim, err := s.repo.GetAllocatedByReferredUserId(ctx, referredUserId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return toClaimView(claim), nil
}

func (s *Service) Consume(ctx context.Context, param ConsumeParam) error {
	const op = "service.refereeclaim.Consume"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	claim, err := s.repo.GetByReferredUserIdTx(ctx, tx, param.ReferredUserId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if claim.Status == entity.ClaimsStatusConsumed {
		if claim.ComsumedPaymentId != nil && *claim.ComsumedPaymentId == param.PaymentId {
			return nil
		}
		return fmt.Errorf("%s: %w", op, service.ErrClaimNotAllocated)
	}

	if err := s.repo.MarkConsumedTx(ctx, tx, &repo.MarkRefereeClaimConsumedParam{
		ClaimId:   claim.ClaimId,
		PaymentId: param.PaymentId,
	}); err != nil {
		return fmt.Errorf("%s: %w", op, handleConsumeError(err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) GetForAdmin(ctx context.Context, claimId, callerId int64) (*ClaimAdminView, error) {
	const op = "service.refereeclaim.GetForAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	claim, err := s.repo.GetById(ctx, claimId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return toClaimAdminView(claim), nil
}

func (s *Service) ListForAdmin(ctx context.Context, referrerId, callerId int64, page, limit int) ([]ClaimAdminView, int32, error) {
	const op = "service.refereeclaim.ListForAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := service.ValidatePageAndLimit(page, limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	claims, total, err := s.repo.ListByReferrerId(ctx, referrerId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	views := make([]ClaimAdminView, len(claims))
	for i := range claims {
		views[i] = *toClaimAdminView(&claims[i])
	}

	return views, total, nil
}

func (s *Service) checkIsAdmin(ctx context.Context, userId int64) error {
	isAdmin, err := s.authClient.IsAdmin(ctx, userId)
	if err != nil {
		return err
	}

	if !isAdmin {
		return service.ErrNotAdmin
	}

	return nil
}
