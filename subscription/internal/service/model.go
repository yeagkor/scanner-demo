package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrSubscriptionNotFound       = errors.New("subscription not found")
	ErrUserNotFound               = errors.New("user not found")
	ErrPlanNotFound               = errors.New("plan not found")
	ErrPricingNotFound            = errors.New("pricing not found")
	ErrPaymentNotFound            = errors.New("payment not found")
	ErrGrantByNotFound            = errors.New("grant by not found")
	ErrCreatedByNotFound          = errors.New("created by not found")
	ErrUpdatedByNotFound          = errors.New("updated by not found")
	ErrActiveSubscriptionNotFound = errors.New("active subscription not found")

	ErrPlanHasPricings         = errors.New("plan has pricings")
	ErrPricingHasSubscriptions = errors.New("pricing has subscriptions")

	ErrSubscriptionApplied             = errors.New("subscription applied")
	ErrSubscriptionUpgraded            = errors.New("subscription upgraded")
	ErrSubscriptionAlreadyActive       = errors.New("subscription already active")
	ErrSubscriptionCancelled           = errors.New("subscription cancelled")
	ErrSubscriptionExpired             = errors.New("subscription expired")
	ErrSubscriptionPaymentFailed       = errors.New("subscription payment failed")
	ErrSubscriptionNotActive           = errors.New("subscription not active")
	ErrAlreadyHasPendingSubscription   = errors.New("already has pending subscription")
	ErrAlreadyHasActiveSubscription    = errors.New("already has active subscription")
	ErrSubscriptionDowngradeNotAllowed = errors.New("subscription downgrade not allowed")
	ErrSubscriptionPending             = errors.New("subscription pending")
	ErrSubscriptionWaitingForPayment   = errors.New("subscription waiting for payment")
	ErrSubscriptionNotPending          = errors.New("subscription not pending")
	ErrUnexpectedSubscriptionState     = errors.New("unexpected subscription state")

	ErrCancellationReasonIsRequired = errors.New("cancellation reason is required")

	ErrInvalidPlanPricingType    = errors.New("invalid plan pricing type")
	ErrInvalidSubscriptionStatus = errors.New("invalid subscription status")
	ErrInvalidEndDate            = errors.New("invalid end date")
	ErrInvalidParam              = errors.New("invalid param")
	ErrInvalidLimit              = errors.New("invalid limit")

	ErrNotAdmin = errors.New("not admin")

	ErrPlanNameAlreadyExists = errors.New("plan name already exists")
)

type AdminChecker interface {
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

type PaymentClient interface {
	HasPaymentForSubscription(ctx context.Context, subscriptionId int64) (bool, error)
}

type ArbitrageClient interface {
	OnUserSubscriptionUpdate(ctx context.Context, userId int64) error
}

type SubscriptionInfo struct {
	Features json.RawMessage
	Limits   json.RawMessage
	EndDate  *time.Time
}
