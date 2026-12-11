package entity

import "time"

type PaymentStatus string

type PaymentType string

const (
	PaymentStatusPending     PaymentStatus = "pending"
	PaymentStatusPartialPaid PaymentStatus = "partial_paid"
	PaymentStatusPaid        PaymentStatus = "paid"
	PaymentStatusCancelled   PaymentStatus = "cancelled"

	PaymentTypeCrypto PaymentType = "crypto"
)

type Payment struct {
	PaymentId      int64
	UserId         int64
	SubscriptionId int64

	Status PaymentStatus

	Type     PaymentType
	Provider string

	Amount   float64
	Currency string

	ReferralDiscountPercent *int

	CreatedAt   time.Time
	UpdatedAt   time.Time
	NextCheckAt time.Time
	PaidAt      *time.Time
	CancelledAt *time.Time

	ProviderCreatedAt *time.Time
	ProviderExpiresAt *time.Time

	CancellationReason *string
}
