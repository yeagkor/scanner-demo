package entity

import "time"

type PaymentReferralOutbox struct {
	OutboxId int64

	PaymentId      int64
	ReferrerId     int64
	ReferredUserId int64

	PaymentAmountUSD float64

	CreatedAt   time.Time
	ProcessedAt *time.Time
}
