package entity

import "time"

type RefreshToken struct {
	TokenId   int64
	SessionId int64
	UserId    int64

	ExpiresAt time.Time
	RevokedAt *time.Time

	RevokedReason *RevokedReason

	CreatedAt time.Time
}
