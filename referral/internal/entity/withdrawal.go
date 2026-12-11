package entity

import "time"

type WithdrawalStatus string

type WithdrawalMethod string

const (
	WithdrawalStatusCreated    WithdrawalStatus = "created"
	WithdrawalStatusProcessing WithdrawalStatus = "processing"
	WithdrawalStatusCompleted  WithdrawalStatus = "completed"
	WithdrawalStatusCancelled  WithdrawalStatus = "cancelled"

	WithdrawalMethodCrypto WithdrawalMethod = "crypto"
)

type Withdrawal struct {
	WithdrawalId int64
	ReferrerId   int64
	ProcessedBy  *int64

	AmountUSD float64

	Status WithdrawalStatus
	Method WithdrawalMethod

	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	CancelledAt *time.Time

	CancellationReason *string
}
