package repo

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/payment/internal/entity"
)

var (
	ErrPaymentNotFound      = errors.New("payment not found")
	ErrUserNotFound         = errors.New("user not found")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrReferrerNotFound     = errors.New("referrer not found")
	ErrReferredUserNotFound = errors.New("referred user not found")

	ErrInvalidPaymentStatus      = errors.New("invalid payment status")
	ErrInvalidPaymentType        = errors.New("invalid payment type")
	ErrInvalidPaymentOutboxEvent = errors.New("invalid payment outbox event")

	ErrPaymentAlreadyPaid         = errors.New("payment already paid")
	ErrPaymentCancelled           = errors.New("payment cancelled")
	ErrPaymentOutboxAlreadyExists = errors.New("payment outbox already exists")

	ErrPaymentNotPending = errors.New("payment not pending")
	ErrPaymentNotCrypto  = errors.New("payment not crypto")

	ErrUserHasActivePayment = errors.New("user has active payment")
)

type CreateCryptoPaymentParam struct {
	UserId         int64
	SubscriptionId int64

	Provider string

	Amount   float64
	Currency string

	ReferralDiscountPercent int

	ProviderCreatedAt time.Time
	ProviderExpiresAt time.Time

	Uuid      string
	ToAddress string
	Link      string

	AmountUSD  float64
	AmountFiat float64
	Fiat       string

	FeeUSD        float64
	ServiceFeeUSD float64

	ProviderData json.RawMessage
}

type CreateSubscriptionOutboxParam struct {
	PaymentId      int64
	SubscriptionId int64
	Event          entity.PaymentEvent
}

type CreateReferralOutboxParam struct {
	PaymentId        int64
	ReferrerId       int64
	ReferredUserId   int64
	PaymentAmountUSD float64
}
