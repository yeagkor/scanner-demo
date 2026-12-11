package entity

import "time"

type RegistrationStatus string

type CancellationReason string

const (
	RegistrationStatusPending   RegistrationStatus = "pending"
	RegistrationStatusConfirmed RegistrationStatus = "confirmed"
	RegistrationStatusCancelled RegistrationStatus = "cancelled"

	CancellationReasonExpired     CancellationReason = "expired"
	CancellationReasonMaxAttempts CancellationReason = "max_attempts"
)

type PendingRegistration struct {
	RegistrationId int64
	ReferrerId     *int64
	ReferralToken  *string

	Email    string
	Passhash []byte

	ConfirmationCode string
	CodeExpiresAt    time.Time

	Status RegistrationStatus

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
