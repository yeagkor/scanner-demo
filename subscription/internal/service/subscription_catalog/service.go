package subscriptioncatalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/subscription/config"
	"github.com/yeagkor/scanner-demo/subscription/internal/client"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

type Service struct {
	cfg               *config.Config
	log               *logger.Logger
	catalogRepository CatalogRepository
	adminChecker      service.AdminChecker
}

func NewService(cfg *config.Config, log *logger.Logger,
	catalogRepository CatalogRepository, adminChecker service.AdminChecker) *Service {
	return &Service{
		cfg:               cfg,
		log:               log,
		catalogRepository: catalogRepository,
		adminChecker:      adminChecker,
	}
}

func (s *Service) ListAvailableSubscriptions(ctx context.Context) ([]AvailableSubscription, error) {
	const op = "service.subscriptioncatalog.ListAvailableSubscriptions"

	subs, err := s.catalogRepository.GetAvailableSubscriptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subs, nil
}

func (s *Service) ListSubscriptionsForAdmin(ctx context.Context, callerId int64) ([]SubscriptionForAdmin, error) {
	const op = "service.subscriptioncatalog.ListSubscriptionsForAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	subs, err := s.catalogRepository.GetSubscriptionsForAdmin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subs, nil
}

func (s *Service) GetPlanPricingWithPlan(ctx context.Context, pricingId int64) (*PlanPricingAdminView, error) {
	const op = "service.subscriptioncatalog.GetPlanPricingWithPlan"

	pricing, err := s.catalogRepository.GetPlanPricingWithPlan(ctx, pricingId)
	if err != nil {
		if errors.Is(err, repo.ErrPricingNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrPricingNotFound)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pricing, nil
}

func (s *Service) GetUserActiveSubscription(ctx context.Context, userId int64) (*UserSubscriptionAdminView, error) {
	const op = "service.subscriptioncatalog.GetUserActiveSubscription"

	sub, err := s.catalogRepository.GetUserActiveSubscriptionForAdmin(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrActiveSubscriptionNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrActiveSubscriptionNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sub, nil
}

func (s *Service) GetUserActiveSubscriptionForUser(ctx context.Context, userId int64) (*UserSubscriptionUserView, error) {
	const op = "service.subscriptioncatalog.GetUserActiveSubscriptionForUser"

	sub, err := s.catalogRepository.GetUserActiveSubscriptionForUser(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrActiveSubscriptionNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrActiveSubscriptionNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sub, nil
}

func (s *Service) GetUserActiveSubscriptionForAdmin(ctx context.Context, userId, callerId int64) (*UserSubscriptionAdminView, error) {
	const op = "service.subscriptioncatalog.GetUserActiveSubscriptionForAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	sub, err := s.catalogRepository.GetUserActiveSubscriptionForAdmin(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrActiveSubscriptionNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrActiveSubscriptionNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sub, nil
}

func (s *Service) ListUserSubscriptionsForUser(ctx context.Context, userId int64, page, limit int32) ([]UserSubscriptionUserView, int32, error) {
	const op = "service.subscriptioncatalog.ListUserSubscriptionsForUser"

	if err := validateLimit(limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	subs, total, err := s.catalogRepository.GetUserSubscriptionsForUser(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return subs, total, nil
}

func (s *Service) ListUserSubscriptionsForAdmin(ctx context.Context, userId, callerId int64, page, limit int32) ([]UserSubscriptionAdminView, int32, error) {
	const op = "service.subscriptioncatalog.ListUserSubscriptionsForAdmin"

	if err := validateLimit(limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	subs, total, err := s.catalogRepository.GetUserSubscriptionsForAdmin(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return subs, total, nil
}

func (s *Service) GetUserActiveSubscriptionInfo(ctx context.Context, userId int64) (*service.SubscriptionInfo, error) {
	const op = "service.subscriptioncatalog.GetUserActiveSubscriptionInfo"

	sub, err := s.catalogRepository.GetUserActiveSubscriptionForAdmin(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrActiveSubscriptionNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrActiveSubscriptionNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if sub.Pricing == nil || sub.Pricing.Plan == nil {
		return nil, fmt.Errorf("%s: pricing or plan nil", op)
	}

	return &service.SubscriptionInfo{
		Features: sub.Pricing.Plan.Features,
		Limits:   sub.Pricing.Plan.Limits,
		EndDate:  sub.EndDate,
	}, nil
}

func (s *Service) checkIsAdmin(ctx context.Context, userId int64) error {
	isAdmin, err := s.adminChecker.IsAdmin(ctx, userId)
	if err != nil {
		if errors.Is(err, client.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		return err
	}

	if !isAdmin {
		return service.ErrNotAdmin
	}

	return nil
}
