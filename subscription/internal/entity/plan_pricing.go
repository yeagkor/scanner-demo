package entity

import "time"

type PricingType string

const (
	PricingTypeRegular PricingType = "regular"
	PricingTypeTrial   PricingType = "trial"
	PricingTypePromo   PricingType = "promo"
)

type PlanPricing struct {
	PricingId int64
	PlanId    int64
	CreatedBy *int64
	UpdatedBy *int64

	Type PricingType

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
