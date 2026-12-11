package subscriptionplan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/subscription/config"
	"github.com/yeagkor/scanner-demo/subscription/internal/client"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

type Service struct {
	cfg            *config.Config
	log            *logger.Logger
	db             *sql.DB
	planRepository PlanRepository
	adminChecker   service.AdminChecker
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	planRepository PlanRepository, adminChecker service.AdminChecker) *Service {
	return &Service{
		cfg:            cfg,
		log:            log,
		db:             db,
		planRepository: planRepository,
		adminChecker:   adminChecker,
	}
}

func (s *Service) Create(ctx context.Context, param CreateParam) (int64, error) {
	const op = "service.subscriptionplan.Create"

	if err := s.checkIsAdmin(ctx, param.CreatedBy); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	planId, err := s.planRepository.Create(ctx, repo.CreateSubscriptionPlanParam{
		CreatedBy:    param.CreatedBy,
		UpdatedBy:    param.CreatedBy,
		Name:         param.Name,
		Description:  param.Description,
		Tier:         param.Tier,
		DisplayOrder: param.DisplayOrder,
		Features:     param.Features,
		Limits:       param.Limits,
		IsActive:     param.IsActive,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return planId, nil
}

func (s *Service) Get(ctx context.Context, planId, callerId int64) (*entity.SubscriptionPlan, error) {
	const op = "service.subscriptionplan.Get"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	plan, err := s.planRepository.GetById(ctx, planId)
	if err == nil {
		return plan, nil
	}

	return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
}

func (s *Service) ListAll(ctx context.Context, callerId int64) ([]entity.SubscriptionPlan, error) {
	const op = "service.subscriptionplan.ListAll"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	plans, err := s.planRepository.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return plans, nil
}

func (s *Service) Update(ctx context.Context, param UpdateParam) error {
	const op = "service.subscriptionplan.Update"

	if err := s.checkIsAdmin(ctx, param.UpdatedBy); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	plan, err := s.loadPlan(ctx, tx, param.PlanId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.updatePlanByParam(ctx, tx, plan, param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, callerId, planId int64) error {
	const op = "service.subscriptionplan.Delete"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.planRepository.Delete(ctx, planId); err != nil {
		return fmt.Errorf("%s: %w", op, handleDeleteError(err))
	}

	return nil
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

func (s *Service) loadPlan(ctx context.Context, tx *sql.Tx, planId int64) (*entity.SubscriptionPlan, error) {
	plan, err := s.planRepository.GetByIdTx(ctx, tx, planId)
	if err != nil {
		return nil, handleGetError(err)
	}

	return plan, nil
}

func (s *Service) updatePlanByParam(ctx context.Context, tx *sql.Tx, plan *entity.SubscriptionPlan, param UpdateParam) error {
	plan.UpdatedBy = &param.UpdatedBy

	if param.Name != nil {
		plan.Name = *param.Name
	}
	if param.Description != nil {
		plan.Description = *param.Description
	}
	if param.Tier != nil {
		plan.Tier = *param.Tier
	}
	if param.DisplayOrder != nil {
		plan.DisplayOrder = *param.DisplayOrder
	}
	if param.Features != nil {
		plan.Features = *param.Features
	}
	if param.Limits != nil {
		plan.Limits = *param.Limits
	}
	if param.IsActive != nil {
		plan.IsActive = *param.IsActive
	}

	return s.updatePlan(ctx, tx, plan)
}

func (s *Service) updatePlan(ctx context.Context, tx *sql.Tx, plan *entity.SubscriptionPlan) error {
	if err := s.planRepository.UpdateTx(ctx, tx, plan); err != nil {
		return handleUpdateError(err)
	}

	return nil
}
