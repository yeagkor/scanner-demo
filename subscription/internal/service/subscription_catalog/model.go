package subscriptioncatalog

import (
	"context"
	"encoding/json"
	"time"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

const (
	MaxLimit = 100
)

type CatalogRepository interface {
	GetAvailableSubscriptions(ctx context.Context) ([]AvailableSubscription, error)
	GetSubscriptionsForAdmin(ctx context.Context) ([]SubscriptionForAdmin, error)
	GetPlanPricingWithPlan(ctx context.Context, pricingId int64) (*PlanPricingAdminView, error)
	GetUserActiveSubscriptionForUser(ctx context.Context, userId int64) (*UserSubscriptionUserView, error)
	GetUserActiveSubscriptionForAdmin(ctx context.Context, userId int64) (*UserSubscriptionAdminView, error)
	GetUserSubscriptionsForUser(ctx context.Context, userId int64, limit, offset int32) ([]UserSubscriptionUserView, int32, error)
	GetUserSubscriptionsForAdmin(ctx context.Context, userId int64, limit, offset int32) ([]UserSubscriptionAdminView, int32, error)
}

type AvailableSubscription struct {
	Plan     SubscriptionPlanUserView
	Pricings []PlanPricingUserView
}

type SubscriptionForAdmin struct {
	Plan     SubscriptionPlanAdminView
	Pricings []PlanPricingAdminView
}

type SubscriptionPlanUserView struct {
	PlanId int64

	Name         string
	Description  string
	Tier         int32
	DisplayOrder int32
}

type SubscriptionPlanAdminView struct {
	PlanId    int64
	CreatedBy *int64
	UpdatedBy *int64

	Name         string
	Description  string
	Tier         int32
	DisplayOrder int32

	Features json.RawMessage
	Limits   json.RawMessage

	IsActive bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

type PlanPricingUserView struct {
	PricingId int64
	Plan      *SubscriptionPlanUserView

	DurationDays int32

	PriceUSD                float64
	OriginalPriceUSD        float64
	MonthlyPriceUSD         float64
	OriginalMonthlyPriceUSD float64

	DiscountPercent   int32
	DiscountAmountUSD float64
	IsDiscounted      bool
}

type PlanPricingAdminView struct {
	PricingId int64
	Plan      *SubscriptionPlanAdminView
	CreatedBy *int64
	UpdatedBy *int64

	Type entity.PricingType

	DurationDays int32

	PriceUSD                float64
	OriginalPriceUSD        float64
	MonthlyPriceUSD         float64
	OriginalMonthlyPriceUSD float64

	DiscountPercent   int32
	DiscountAmountUSD float64
	IsDiscounted      bool

	IsActive bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserSubscriptionUserView struct {
	SubscriptionId int64
	Pricing        *PlanPricingUserView

	Status  entity.SubscriptionStatus
	IsTrial bool

	PriceUSD float64

	CancelledAt *time.Time
	StartDate   *time.Time
	EndDate     *time.Time

	CancellationReason *string
}

type UserSubscriptionAdminView struct {
	SubscriptionId int64
	UserId         int64
	Pricing        *PlanPricingAdminView
	PaymentId      *int64
	GrantedBy      *int64
	UpdatedBy      *int64

	Status  entity.SubscriptionStatus
	IsTrial bool

	PriceUSD float64

	CreatedAt   time.Time
	UpdatedAt   time.Time
	CancelledAt *time.Time

	StartDate *time.Time
	EndDate   *time.Time

	CancellationReason *string
}

func validateLimit(limit int32) error {
	if limit > MaxLimit {
		return service.ErrInvalidLimit
	}

	return nil
}
