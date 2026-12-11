package refereebenefit

import (
	"context"
	"fmt"

	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
)

type Service struct {
	repo                      Repository
	authClient                service.AuthClient
	maxRefereeDiscountPercent int
}

func NewService(repo Repository, authClient service.AuthClient, maxRefereeDiscountPercent int) *Service {
	return &Service{
		repo:                      repo,
		authClient:                authClient,
		maxRefereeDiscountPercent: maxRefereeDiscountPercent,
	}
}

func (s *Service) Create(ctx context.Context, param CreateParam) (int64, error) {
	const op = "service.refereebenefit.Create"

	if err := s.checkIsAdmin(ctx, param.CreatedBy); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.validateDiscountPercent(param.DiscountPercent); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	benefitId, err := s.repo.Create(ctx, &repo.CreateRefereeBenefitParam{
		ReferrerId:      param.ReferrerId,
		CreatedBy:       param.CreatedBy,
		UpdatedBy:       param.CreatedBy,
		DiscountPercent: param.DiscountPercent,
		IsActive:        true,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return benefitId, nil
}

func (s *Service) Update(ctx context.Context, param UpdateParam) error {
	const op = "service.refereebenefit.Update"

	if err := s.checkIsAdmin(ctx, param.UpdatedBy); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	benefit, err := s.repo.GetById(ctx, param.BenefitId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if param.DiscountPercent != nil {
		if err := s.validateDiscountPercent(*param.DiscountPercent); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		benefit.DiscountPercent = *param.DiscountPercent
	}
	if param.IsActive != nil {
		benefit.IsActive = *param.IsActive
	}

	benefit.UpdatedBy = param.UpdatedBy

	if err := s.repo.Update(ctx, benefit); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	return nil
}

func (s *Service) Get(ctx context.Context, benefitId, callerId int64) (*BenefitAdminView, error) {
	const op = "service.refereebenefit.Get"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	benefit, err := s.repo.GetById(ctx, benefitId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return toBenefitAdminView(benefit), nil
}

func (s *Service) GetByReferrerId(ctx context.Context, referrerId, callerId int64) (*BenefitAdminView, error) {
	const op = "service.refereebenefit.GetByReferrerId"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	benefit, err := s.repo.GetByReferrerId(ctx, referrerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return toBenefitAdminView(benefit), nil
}

func (s *Service) GetByReferrerIdForReferrer(ctx context.Context, referrerId int64) (*BenefitAdminView, error) {
	const op = "service.refereebenefit.GetByReferrerIdForReferrer"

	benefit, err := s.repo.GetByReferrerId(ctx, referrerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return toBenefitAdminView(benefit), nil
}

func (s *Service) GetActiveByReferrerId(ctx context.Context, referrerId int64) (*BenefitAdminView, error) {
	const op = "service.refereebenefit.GetActiveByReferrerId"

	benefit, err := s.repo.GetActiveByReferrerId(ctx, referrerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return toBenefitAdminView(benefit), nil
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
