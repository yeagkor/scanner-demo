package repo

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
)

var (
	ErrSubscriptionNotFound       = errors.New("subscription not found")
	ErrUserNotFound               = errors.New("user not found")
	ErrPlanNotFound               = errors.New("plan not found")
	ErrPricingNotFound            = errors.New("pricing not found")
	ErrPaymentNotFound            = errors.New("payment not found")
	ErrGrantedByNotFound          = errors.New("granted by not found")
	ErrCreatedByNotFound          = errors.New("created by not found")
	ErrUpdatedByNotFound          = errors.New("updated by not found")
	ErrActiveSubscriptionNotFound = errors.New("active subscription not found")

	ErrPlanHasPricings         = errors.New("plan has pricings")
	ErrPricingHasSubscriptions = errors.New("pricing has subscriptions")

	ErrInvalidSubscriptionStatus = errors.New("invalid subscription status")
	ErrInvalidPlanPricingType    = errors.New("invalid plan pricing type")

	ErrTrialAlreadyActivatedByUser     = errors.New("trial already activated by user")
	ErrTrialAlreadyActivatedByTelegram = errors.New("trial already activated by telegram")

	ErrPlanNameAlreadyExists         = errors.New("plan name already exists")
	ErrAlreadyHasPendingSubscription = errors.New("already has pending subscription")
	ErrAlreadyHasActiveSubscription  = errors.New("already has active subscription")
)

type CreateSubscriptionPlanParam struct {
	CreatedBy int64
	UpdatedBy int64

	Name         string
	Description  string
	Tier         int32
	DisplayOrder int32

	Features json.RawMessage
	Limits   json.RawMessage

	IsActive bool
}

type CreatePlanPricingParam struct {
	PlanId    int64
	CreatedBy int64
	UpdatedBy int64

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
}

type CreateSubscriptionParam struct {
	UserId    int64
	PricingId int64
	GrantedBy *int64
	UpdatedBy *int64

	IsTrial bool

	PriceUSD float64

	StartDate time.Time
	EndDate   time.Time
}

type CreatePendingSubscriptionParam struct {
	UserId    int64
	PricingId int64

	PriceUSD float64
}

type CreateTrialActivationParam struct {
	UserId         int64
	SubscriptionId int64

	Email            string
	TelegramUserId   int64
	TelegramUsername string
}

type CreateEventOutboxParam struct {
	SubscriptionId int64
	UserId         int64

	Event entity.OutboxEvent

	StartDate *time.Time
	EndDate   *time.Time
}
