package entity

import "time"

type TotpEnablingStatus string

const (
	TotpEnablingStatusPending   TotpEnablingStatus = "pending"
	TotpEnablingStatusConfirmed TotpEnablingStatus = "confirmed"
	TotpEnablingStatusCancelled TotpEnablingStatus = "cancelled"
)

type PendingTotpEnabling struct {
	EnablingId int64

	UserId     int64
	TotpSecret []byte

	ConfirmationCode string
	CodeExpiresAt    time.Time

	Status TotpEnablingStatus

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
