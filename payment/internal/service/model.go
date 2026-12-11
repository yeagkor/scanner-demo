package service

import (
	"context"
	"errors"

	"github.com/yeagkor/scanner-demo/payment/internal/client"
)

var (
	ErrInvalidPaymentType        = errors.New("invalid payment type")
	ErrInvalidProvider           = errors.New("invalid provider")
	ErrInvalidPaymentStatus      = errors.New("invalid payment status")
	ErrInvalidPaymentOutboxEvent = errors.New("invalid payment outbox event")
	ErrInvalidToken              = errors.New("invalid token")
	ErrInvalidLimit              = errors.New("invalid limit")

	ErrPaymentNotFound      = errors.New("payment not found")
	ErrUserNotFound         = errors.New("user not found")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrReferrerNotFound     = errors.New("referrer not found")
	ErrReferredUserNotFound = errors.New("referrer user not found")

	ErrPaymentAlreadyPaid = errors.New("payment already paid")
	ErrPaymentCancelled   = errors.New("payment cancelled")
	ErrPaymentNotPending  = errors.New("payment not pending")

	ErrPaymentOutboxAlreadyExists = errors.New("payment outbox already exists")

	ErrPaymentAccessDenied = errors.New("payment access denied")
	ErrNotAdmin            = errors.New("not admin")

	ErrUserHasActivePayment = errors.New("user has active payment")

	ErrCreatePaymentTooFrequently = errors.New("create payment too frequently")
)

type AuthClient interface {
	GetReferrerId(ctx context.Context, userId int64) (*int64, error)
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

type SubscriptionClient interface {
	CreatePendingSubscription(ctx context.Context, userId, pricingId int64) (int64, float64, error)
	ConfirmPendingSubscription(ctx context.Context, subscriptionId int64) error
	CancelPendingSubscription(ctx context.Context, subscriptionId int64) error
	OnPaymentSucceeded(ctx context.Context, subscriptionId, paymentId int64) error
	OnPaymentFailed(ctx context.Context, subscriptionId, paymentId int64) error
}

type ReferralClient interface {
	CreateReferralEarning(ctx context.Context, param client.CreateReferralEarningParam) error
	GetAllocatedRefereeClaim(ctx context.Context, userId int64) (*client.ClaimView, error)
	ConsumeRefereeClaim(ctx context.Context, referredUserId, paymentId int64) error
}

type PaymentMethod struct {
	PaymentType string
	Provider    string
}
