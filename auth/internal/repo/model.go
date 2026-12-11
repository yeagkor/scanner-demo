package repo

import (
	"errors"
	"time"
)

var (
	ErrEmailExists      = errors.New("email already exists")
	ErrUserNotFound     = errors.New("user not found")
	ErrReferrerNotFound = errors.New("referrer not found")
	ErrPendingNotFound  = errors.New("pending not found")
	ErrSessionNotFound  = errors.New("token not found")
	ErrTokenNotFound    = errors.New("token not found")

	ErrPendingConfirmed = errors.New("pending confirmed")
	ErrPendingCancelled = errors.New("pending cancelled")

	ErrTotpAlreadyEnabled = errors.New("totp already enabled")
	ErrTotpNotEnabled     = errors.New("totp not enabled")

	ErrUserHasActiveTotpEnabling  = errors.New("user has active totp enabling")
	ErrUserHasActiveTotpDisabling = errors.New("user has active totp disabling")

	ErrHasActivePendingTelegramLink = errors.New("user has active telegram link")
	ErrTelegramLinkNotFound         = errors.New("telegram link not found")
	ErrTelegramAlreadyLinked        = errors.New("telegram already linked")
	ErrTelegramUserIdAlreadyExists  = errors.New("telegram user id already exists")
	ErrTelegramChatIdAlreadyExists  = errors.New("telegram chat id already exists")
	ErrTelegramNotLinked            = errors.New("telegram not linked")
)

type CreateUserParam struct {
	ReferrerId   *int64
	Email        string
	PasswordHash []byte
}

type CreateRegistrationParam struct {
	ReferrerId       *int64
	ReferralToken    *string
	Email            string
	Passhash         []byte
	ConfirmationCode string
	CodeExpiresAt    time.Time
	ExpiresAt        time.Time
}

type CreateResetParam struct {
	UserId    int64
	TokenHash []byte
	ExpiresAt time.Time
}

type CreateRefreshTokenParam struct {
	SessionId int64
	UserId    int64
	ExpiresAt time.Time
}

type CreateSessionParam struct {
	UserId   int64
	ClientIp string
	Browser  string
	Os       string
}

type CreateTotpEnablingParam struct {
	UserId           int64
	TotpSecret       []byte
	ConfirmationCode string
	CodeExpiresAt    time.Time
	ExpiresAt        time.Time
}

type CreateTotpDisablingParam struct {
	UserId           int64
	ConfirmationCode string
	CodeExpiresAt    time.Time
	ExpiresAt        time.Time
}

type CreateTelegramLinkParam struct {
	UserId    int64
	TokenHash []byte
	ExpiresAt time.Time
}

type LinkTelegramParam struct {
	UserId           int64
	TelegramUserId   int64
	TelegramChatId   int64
	TelegramUsername string
}
