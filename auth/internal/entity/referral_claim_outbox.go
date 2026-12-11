package entity

import "time"

type ReferralClaimOutbox struct {
	OutboxId int64
	UserId   int64

	ReferralToken string

	RetryCount int64
	LastError  *string

	CreatedAt   time.Time
	LastRetryAt *time.Time
	ProcessedAt *time.Time
}
