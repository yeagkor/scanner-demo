package entity

import "time"

type SubscriptionStatus string

const (
	SubscriptionStatusPending           SubscriptionStatus = "pending"
	SubscriptionStatusPaymentNotCreated SubscriptionStatus = "payment_not_created"
	SubscriptionStatusWaitingForPayment SubscriptionStatus = "waiting_for_payment"
	SubscriptionStatusApplied           SubscriptionStatus = "applied"
	SubscriptionStatusUpgraded          SubscriptionStatus = "upgraded"
	SubscriptionStatusActive            SubscriptionStatus = "active"
	SubscriptionStatusCancelled         SubscriptionStatus = "cancelled"
	SubscriptionStatusExpired           SubscriptionStatus = "expired"
	SubscriptionStatusPaymentFailed     SubscriptionStatus = "payment_failed"
)

type UserSubscription struct {
	SubscriptionId int64
	UserId         int64
	PricingId      int64
	PaymentId      *int64
	GrantedBy      *int64
	UpdatedBy      *int64

	Status SubscriptionStatus

	IsTrial bool

	PriceUSD float64

	CreatedAt   time.Time
	UpdatedAt   time.Time
	CancelledAt *time.Time

	StartDate *time.Time
	EndDate   *time.Time

	CancellationReason *string
}
