package planpricing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/subscription/config"
	"github.com/yeagkor/scanner-demo/subscription/internal/client"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

type Service struct {
	cfg          *config.Config
	log          *logger.Logger
	db           *sql.DB
	pricingRepo  PricingRepository
	adminChecker service.AdminChecker
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	pricingRepo PricingRepository, adminChecker service.AdminChecker) *Service {
	return &Service{
		cfg:          cfg,
		log:          log,
		db:           db,
		pricingRepo:  pricingRepo,
		adminChecker: adminChecker,
	}
}

func (s *Service) Create(ctx context.Context, param CreateParam) (int64, error) {
	const op = "service.planpricing.Create"

	if err := validateCreateParam(param); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, param.CreatedBy); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	repoParam := makeCreateParam(param)

	pricingId, err := s.pricingRepo.Create(ctx, repoParam)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return pricingId, nil
}

func (s *Service) Get(ctx context.Context, pricingId, callerId int64) (*entity.PlanPricing, error) {
	const op = "service.planpricing.Get"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	planPricing, err := s.pricingRepo.GetById(ctx, pricingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return planPricing, nil
}

func (s *Service) GetWithoutCheck(ctx context.Context, pricingId int64) (*entity.PlanPricing, error) {
	const op = "service.planpricing.GetWithoutCheck"

	planPricing, err := s.pricingRepo.GetById(ctx, pricingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return planPricing, nil
}

func (s *Service) GetTrialPlanPricing(ctx context.Context) (*entity.PlanPricing, error) {
	const op = "service.planpricing.GetTrialPlanPricing"

	planPricing, err := s.pricingRepo.GetByType(ctx, entity.PricingTypeTrial)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return planPricing, nil
}

func (s *Service) ListAll(ctx context.Context, callerId int64) ([]entity.PlanPricing, error) {
	const op = "service.planpricing.ListAll"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	pricings, err := s.pricingRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pricings, nil
}

func (s *Service) Update(ctx context.Context, param UpdateParam) error {
	const op = "service.planpricing.Update"

	if err := validateUpdateParam(param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, param.UpdatedBy); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	pricing, err := s.loadPricing(ctx, tx, param.PricingId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.updatePricingByParam(ctx, tx, pricing, param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, callerId, pricingId int64) error {
	const op = "service.planpricing.Delete"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.pricingRepo.Delete(ctx, pricingId); err != nil {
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

func (s *Service) loadPricing(ctx context.Context, tx *sql.Tx, pricingId int64) (*entity.PlanPricing, error) {
	pricing, err := s.pricingRepo.GetByIdTx(ctx, tx, pricingId)
	if err != nil {
		return nil, handleGetError(err)
	}

	return pricing, nil
}

func (s *Service) updatePricingByParam(ctx context.Context, tx *sql.Tx, pricing *entity.PlanPricing, param UpdateParam) error {
	pricing.UpdatedBy = &param.UpdatedBy

	if param.Type != nil {
		pricing.Type = entity.PricingType(*param.Type)
	}
	if param.IsActive != nil {
		pricing.IsActive = *param.IsActive
	}
	newDurationDays := pricing.DurationDays
	newPriceUSD := pricing.PriceUSD
	newOriginalPriceUSD := pricing.OriginalPriceUSD

	if param.DurationDays != nil {
		newDurationDays = *param.DurationDays
	}
	if param.PriceUSD != nil {
		newPriceUSD = *param.PriceUSD
	}
	if param.OriginalPriceUSD != nil {
		newOriginalPriceUSD = *param.OriginalPriceUSD
	}

	if newPriceUSD > newOriginalPriceUSD {
		return service.ErrInvalidParam
	}

	calcParam := calculateParam(newPriceUSD, newOriginalPriceUSD, newDurationDays)

	pricing.DurationDays = newDurationDays
	pricing.PriceUSD = newPriceUSD
	pricing.OriginalPriceUSD = newOriginalPriceUSD

	pricing.MonthlyPriceUSD = calcParam.MonthlyPriceUSD
	pricing.OriginalMonthlyPriceUSD = calcParam.OriginalMonthlyPriceUSD
	pricing.DiscountPercent = calcParam.DiscountPercent
	pricing.DiscountAmountUSD = calcParam.DiscountAmountUSD
	pricing.IsDiscounted = calcParam.IsDiscounted

	return s.updatePricing(ctx, tx, pricing)
}

func (s *Service) updatePricing(ctx context.Context, tx *sql.Tx, pricing *entity.PlanPricing) error {
	if err := s.pricingRepo.UpdateTx(ctx, tx, pricing); err != nil {
		return handleUpdateError(err)
	}

	return nil
}
