package entity

import "time"

type OutboxEvent string

const (
	OutboxEventCreated   OutboxEvent = "created"
	OutboxEventCancelled OutboxEvent = "cancelled"
	OutboxEventExpired   OutboxEvent = "expired"
	OutboxEventUpdated   OutboxEvent = "updated"
)

type EventOutbox struct {
	OutboxId       int64
	SubscriptionId int64
	UserId         int64

	Event OutboxEvent

	StartDate *time.Time
	EndDate   *time.Time

	RetryCount int64
	LastError  *string

	CreatedAt   time.Time
	LastRetryAt *time.Time
	ProcessedAt *time.Time
}
