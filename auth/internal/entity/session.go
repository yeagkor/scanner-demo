package entity

import "time"

type RevokedReason string

const (
	RevokedReasonExpired         RevokedReason = "expired"
	RevokedReasonRefreshed       RevokedReason = "refreshed"
	RevokedReasonLogout          RevokedReason = "logout"
	RevokedReasonPasswordChanged RevokedReason = "password_changed"
	RevokedReasonSessionsLimit   RevokedReason = "sessions_limit"
	RevokedReasonRevokedByUser   RevokedReason = "revoked_by_user"
	RevokedReasonRevokedByAdmin  RevokedReason = "revoked_by_admin"
)

type Session struct {
	SessionId int64
	UserId    int64

	CreatedIp string
	LastIp    string
	Browser   string
	Os        string

	RevokedAt *time.Time

	RevokedReason *RevokedReason

	CreatedAt time.Time
	UpdatedAt time.Time
}
