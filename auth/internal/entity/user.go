package entity

import "time"

type User struct {
	UserId     int64
	ReferrerId *int64

	Email    string
	Passhash []byte

	TelegramLinked   bool
	TelegramUserId   *int64
	TelegramChatId   *int64
	TelegramUsername *string
	TelegramLinkedAt *time.Time

	TotpSecret  []byte
	TotpEnabled bool

	IsAdmin bool

	CreatedAt time.Time
	UpdatedAt time.Time
}
