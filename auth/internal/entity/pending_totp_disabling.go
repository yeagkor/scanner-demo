package entity

import "time"

type TotpDisablingStatus string

const (
	TotpDisablingStatusPending   TotpDisablingStatus = "pending"
	TotpDisablingStatusConfirmed TotpDisablingStatus = "confirmed"
	TotpDisablingStatusCancelled TotpDisablingStatus = "cancelled"
)

type PendingTotpDisabling struct {
	DisablingId int64

	UserId int64

	ConfirmationCode string
	CodeExpiresAt    time.Time

	Status TotpDisablingStatus

	FailedAttempts int
	ResendCount    int
	LastAttemptAt  *time.Time
	LastResendAt   *time.Time

	CreatedAt   time.Time
	ExpiresAt   time.Time
	ConfirmedAt *time.Time
	CancelledAt *time.Time

	CancellationReason *CancellationReason
}
