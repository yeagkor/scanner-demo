package entity

import "time"

type ReferralEarning struct {
	EarningId int64

	ReferrerId     int64
	ReferredUserId int64
	PaymentId      int64

	PaymentAmountUSD float64
	Percent          int
	AmountUSD        float64
	BalanceApplied   bool

	CreatedAt   time.Time
	UpdatedAt   time.Time
	AvailableAt time.Time

	Reversed   bool
	ReversedAt *time.Time
}
