package entity

import "time"

type LinkStatus string

const (
	LinkStatusPending   LinkStatus = "pending"
	LinkStatusConfirmed LinkStatus = "confirmed"
	LinkStatusCancelled LinkStatus = "cancelled"
)

type PendingTelegramLink struct {
	LinkId int64
	UserId int64

	TokenHash []byte
	Status    LinkStatus

	CreatedAt   time.Time
	ExpiresAt   time.Time
	ConfirmedAt *time.Time
	CancelledAt *time.Time
}
