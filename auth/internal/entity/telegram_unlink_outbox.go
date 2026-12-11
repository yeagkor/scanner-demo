package entity

import "time"

type TelegramUnlinkOutbox struct {
	OutboxId int64
	UserId   int64

	RetryCount int64
	LastError  *string

	CreatedAt   time.Time
	LastRetryAt *time.Time
	ProcessedAt *time.Time
}
