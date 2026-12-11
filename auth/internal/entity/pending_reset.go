package entity

import "time"

type ResetStatus string

const (
	ResetStatusPending   ResetStatus = "pending"
	ResetStatusConfirmed ResetStatus = "confirmed"
	ResetStatusCancelled ResetStatus = "cancelled"
)

type PendingReset struct {
	ResetId int64
	UserId  int64

	TokenHash []byte

	Status ResetStatus

	CreatedAt   time.Time
	ExpiresAt   time.Time
	ConfirmedAt *time.Time
	CancelledAt *time.Time

	CancellationReason *CancellationReason
}
