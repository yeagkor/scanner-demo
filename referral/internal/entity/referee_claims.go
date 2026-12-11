package entity

import "time"

type ClaimsStatus string

const (
	ClaimsStatusAllocated ClaimsStatus = "allocated"
	ClaimsStatusConsumed  ClaimsStatus = "consumed"
)

type RefereeClaims struct {
	ClaimId           int64
	ReferredUserId    int64
	ReferrerId        int64
	ComsumedPaymentId *int64

	ReferralToken string

	DiscountPercent int
	Status          ClaimsStatus

	CreatedAt  time.Time
	UpdatedAt  time.Time
	ConsumedAt *time.Time
}
