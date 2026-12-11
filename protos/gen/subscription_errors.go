package gen

const (
	ErrInvalidParam            = "INVALID_PARAM"
	ErrInvalidName             = "INVALID_NAME"
	ErrInvalidDescription      = "INVALID_DESCRIPTION"
	ErrInvalidTier             = "INVALID_TIER"
	ErrInvalidDisplayOrder     = "INVALID_DISPLAY_ORDER"
	ErrInvalidFeatures         = "INVALID_FEATURES"
	ErrInvalidLimits           = "INVALID_LIMITS"
	ErrInvalidType             = "INVALID_TYPE"
	ErrInvalidDurationDays     = "INVALID_DURATION_DAYS"
	ErrInvalidPriceUSD         = "INVALID_PRICE_USD"
	ErrInvalidOriginalPriceUSD = "INVALID_ORIGINAL_PRICE_USD"
	ErrInvalidEndDate          = "INVALID_END_DATE"

	ErrInvalidSubscriptionId     = "INVALID_SUBSCRIPTION_ID"
	ErrInvalidPlanId             = "INVALID_PLAN_ID"
	ErrInvalidPricingId          = "INVALID_PRICING_ID"
	ErrInvalidCancellationReason = "INVALID_CANCELLATION_REASON"

	ErrPlanNotFound               = "PLAN_NOT_FOUND"
	ErrPricingNotFound            = "PRICING_NOT_FOUND"
	ErrGrantByNotFound            = "GRANT_BY_NOT_FOUND"
	ErrCreatedByNotFound          = "CREATED_BY_NOT_FOUND"
	ErrUpdatedByNotFound          = "UPDATED_BY_NOT_FOUND"
	ErrActiveSubscriptionNotFound = "ACTIVE_SUBSCRIPTION_NOT_FOUND"

	ErrPlanNameAlreadyExists = "PLAN_NAME_ALREADY_EXISTS"

	ErrPlanHasPricings         = "PLAN_HAS_PRICINGS"
	ErrPricingHasSubscriptions = "PRICING_HAS_SUBSCRIPTIONS"

	ErrSubscriptionNotActive           = "SUBSCRIPTION_NOT_ACTIVE"
	ErrSubscriptionDowngradeNotAllowed = "SUBSCRIPTION_DOWNGRADE_NOT_ALLOWED"
	ErrAlreadyHasPendingSubscription   = "ALREADY_HAS_PENDING_SUBSCRIPTION"
	ErrAlreadyHasActiveSubscription    = "ALREADY_HAS_ACTIVE_SUBSCRIPTION"
	ErrSubscriptionAlreadyActive       = "SUBSCRIPTION_ALREADY_ACTIVE"
	ErrSubscriptionCancelled           = "SUBSCRIPTION_CANCELLED"
	ErrSubscriptionExpired             = "SUBSCRIPTION_EXPIRED"
	ErrSubscriptionPaymentFailed       = "SUBSCRIPTION_PAYMENT_FAILED"
	ErrSubscriptionPending             = "SUBSCRIPTION_PENDING"
	ErrSubscriptionWaitingForPayment   = "SUBSCRIPTION_WAITING_FOR_PAYMENT"
	ErrSubscriptionNotPending          = "SUBSCRIPTION_NOT_PENDING"
	ErrUnexpectedSubscriptionState     = "UNEXPECTED_SUBSCRIPTION_STATE"

	ErrInvalidPlanPricingType    = "INVALID_PLAN_PRICING_TYPE"
	ErrInvalidSubscriptionStatus = "INVALID_SUBSCRIPTION_STATUS"
)
