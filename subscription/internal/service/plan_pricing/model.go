package planpricing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

var (
	validPricingTypes = map[entity.PricingType]struct{}{
		entity.PricingTypeRegular: {},
		entity.PricingTypeTrial:   {},
		entity.PricingTypePromo:   {},
	}
)

type PricingRepository interface {
	Create(ctx context.Context, param repo.CreatePlanPricingParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreatePlanPricingParam) (int64, error)
	GetById(ctx context.Context, pricingId int64) (*entity.PlanPricing, error)
	GetByIdTx(ctx context.Context, tx *sql.Tx, pricingId int64) (*entity.PlanPricing, error)
	GetByType(ctx context.Context, pricingType entity.PricingType) (*entity.PlanPricing, error)
	GetAll(ctx context.Context) ([]entity.PlanPricing, error)
	Update(ctx context.Context, pricing *entity.PlanPricing) error
	UpdateTx(ctx context.Context, tx *sql.Tx, pricing *entity.PlanPricing) error
	Delete(ctx context.Context, pricingId int64) error
}

type calculatedParam struct {
	MonthlyPriceUSD         float64
	OriginalMonthlyPriceUSD float64

	DiscountPercent   int32
	DiscountAmountUSD float64
	IsDiscounted      bool
}
type CreateParam struct {
	PlanId    int64
	CreatedBy int64

	Type string

	DurationDays int32

	PriceUSD         float64
	OriginalPriceUSD float64

	IsActive bool
}

type UpdateParam struct {
	PricingId int64
	UpdatedBy int64

	Type *string

	DurationDays *int32

	PriceUSD         *float64
	OriginalPriceUSD *float64

	IsActive *bool
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrPricingNotFound) {
		return service.ErrPricingNotFound
	}

	return err
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrPricingNotFound) {
		return service.ErrPricingNotFound
	}

	return handleViolationError(err)
}

func handleDeleteError(err error) error {
	if errors.Is(err, repo.ErrPricingNotFound) {
		return service.ErrPricingNotFound
	}
	if errors.Is(err, repo.ErrPricingHasSubscriptions) {
		return service.ErrPricingHasSubscriptions
	}

	return err
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrPlanNotFound) {
		return service.ErrPlanNotFound
	}
	if errors.Is(err, repo.ErrCreatedByNotFound) {
		return service.ErrCreatedByNotFound
	}
	if errors.Is(err, repo.ErrUpdatedByNotFound) {
		return service.ErrUpdatedByNotFound
	}
	if errors.Is(err, repo.ErrInvalidPlanPricingType) {
		return service.ErrInvalidPlanPricingType
	}

	return err
}

func validateCreateParam(param CreateParam) error {
	if _, exists := validPricingTypes[entity.PricingType(param.Type)]; !exists {
		return fmt.Errorf("%w: %s", service.ErrInvalidPlanPricingType, param.Type)
	}

	if param.DurationDays <= 0 {
		return service.ErrInvalidParam
	}
	if param.PriceUSD < 0 || param.OriginalPriceUSD < 0 {
		return service.ErrInvalidParam
	}
	if param.PriceUSD > param.OriginalPriceUSD {
		return service.ErrInvalidParam
	}

	return nil
}

func validateUpdateParam(param UpdateParam) error {
	if param.Type != nil {
		if _, exists := validPricingTypes[entity.PricingType(*param.Type)]; !exists {
			return fmt.Errorf("%w: %s", service.ErrInvalidPlanPricingType, *param.Type)
		}
	}
	if param.DurationDays != nil {
		if *param.DurationDays <= 0 {
			return service.ErrInvalidParam
		}
	}
	if param.PriceUSD != nil {
		if *param.PriceUSD < 0 {
			return service.ErrInvalidParam
		}
	}
	if param.OriginalPriceUSD != nil {
		if *param.OriginalPriceUSD < 0 {
			return service.ErrInvalidParam
		}
	}
	if param.PriceUSD != nil && param.OriginalPriceUSD != nil {
		if *param.PriceUSD > *param.OriginalPriceUSD {
			return service.ErrInvalidParam
		}
	}

	return nil
}

func makeCreateParam(param CreateParam) repo.CreatePlanPricingParam {
	calcParam := calculateParam(param.PriceUSD, param.OriginalPriceUSD, param.DurationDays)

	return repo.CreatePlanPricingParam{
		PlanId:                  param.PlanId,
		CreatedBy:               param.CreatedBy,
		UpdatedBy:               param.CreatedBy,
		Type:                    entity.PricingType(param.Type),
		DurationDays:            param.DurationDays,
		PriceUSD:                param.PriceUSD,
		OriginalPriceUSD:        param.OriginalPriceUSD,
		MonthlyPriceUSD:         calcParam.MonthlyPriceUSD,
		OriginalMonthlyPriceUSD: calcParam.OriginalMonthlyPriceUSD,
		DiscountPercent:         calcParam.DiscountPercent,
		DiscountAmountUSD:       calcParam.DiscountAmountUSD,
		IsDiscounted:            calcParam.IsDiscounted,
		IsActive:                param.IsActive,
	}
}

func calculateParam(priceUSD, originalPriceUSD float64, durationDays int32) calculatedParam {
	if priceUSD == 0 && originalPriceUSD == 0 {
		return calculatedParam{
			MonthlyPriceUSD:         0,
			OriginalMonthlyPriceUSD: 0,
			DiscountPercent:         0,
			DiscountAmountUSD:       0,
			IsDiscounted:            false,
		}
	}

	durationMonths := durationDays / 30

	monthlyPriceUSD := round2(priceUSD / float64(durationMonths))
	originalMonthlyPriceUSD := round2(originalPriceUSD / float64(durationMonths))

	discountAmountUSD := round2(originalPriceUSD - priceUSD)

	discountPercent := int32(math.Round(discountAmountUSD / originalPriceUSD * 100))

	return calculatedParam{
		MonthlyPriceUSD:         monthlyPriceUSD,
		OriginalMonthlyPriceUSD: originalMonthlyPriceUSD,
		DiscountPercent:         discountPercent,
		DiscountAmountUSD:       discountAmountUSD,
		IsDiscounted:            discountAmountUSD > 0,
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
