package entity

import "time"

type PaymentEvent string

const (
	PaymentEventSucceeded PaymentEvent = "succeeded"
	PaymentEventFailed    PaymentEvent = "failed"
)

type PaymentSubscriptionOutbox struct {
	OutboxId       int64
	PaymentId      int64
	SubscriptionId int64

	Event PaymentEvent

	RetryCount int64
	LastError  *string

	CreatedAt   time.Time
	LastRetryAt *time.Time
	ProcessedAt *time.Time
}
