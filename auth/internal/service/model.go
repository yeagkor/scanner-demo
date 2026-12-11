package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
	"unicode"

	"github.com/yeagkor/scanner-demo/auth/pkg/email"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
)

type PendingCheckResult int
type CodeCheckResult int

const (
	PendingActive PendingCheckResult = iota
	PendingExpired
)

const (
	CodeValid CodeCheckResult = iota
	CodeInvalid
	CodeMaxAttemptsExceeded
)

const (
	MaxBrowserLength = 64
	MaxOsLength      = 64

	MaxEmailLength    = 320
	MaxLocalLength    = 64
	MaxDomainLength   = 255
	MinPasswordLength = 8
	MaxPasswordLength = 72

	TokenByteslen       = 32
	ExpectedTokenStrLen = 43
)

var (
	ErrInvalidBrowser                   = errors.New("invalid browser")
	ErrInvalidOs                        = errors.New("invalid os")
	ErrInvalidEmail                     = errors.New("invalid email")
	ErrEmailExists                      = errors.New("email already exists")
	ErrInvalidPassword                  = errors.New("invalid password")
	ErrWeakPassword                     = errors.New("weak password")
	ErrRegistrationNotFound             = errors.New("registration not found")
	ErrResetNotFound                    = errors.New("reset not found")
	ErrInvalidConfirmationCode          = errors.New("invalid code")
	ErrConfirmationCodeExpired          = errors.New("code expired")
	ErrRegistrationCancelledExpired     = errors.New("registration expired")
	ErrRegistrationCancelledMaxAttempts = errors.New("registration cancelled max attempts")
	ErrResetExpired                     = errors.New("reset expired")
	ErrRegistrationAlreadyConfirmed     = errors.New("registration already confirmed")
	ErrRegistrationCancelled            = errors.New("cancelled")
	ErrResendLimitExceeded              = errors.New("resend limit exceeded")
	ErrResendTooFrequent                = errors.New("resend too frequent")
	ErrInvalidCredentials               = errors.New("invalid credentials")
	ErrInvalidToken                     = errors.New("invalid token")
	ErrTokenNotFound                    = errors.New("token not found")
	ErrTokenExpired                     = errors.New("token expired")
	ErrTokenRevoked                     = errors.New("token revoked")
	ErrTokenRevokedExpired              = errors.New("token revoked expired")
	ErrTokenRevokedRefreshed            = errors.New("token revoked refreshed")
	ErrTokenRevokedLogout               = errors.New("token revoked logout")
	ErrTokenRevokedPasswordChanged      = errors.New("token revoked password changed")
	ErrTokenRevokedSessionsLimit        = errors.New("token revoked sessions limit")
	ErrTokenRevokedByUser               = errors.New("token revoked by user")
	ErrTokenRevokedByAdmin              = errors.New("token revoked by admin")
	ErrSessionNotFound                  = errors.New("session not found")
	ErrSessionAccessDenied              = errors.New("session access denied")
	ErrInvalidOldPassword               = errors.New("invalid old password")
	ErrUserNotFound                     = errors.New("user not found")
	ErrUserAlreadyExists                = errors.New("user already exists")
	ErrPasswordSameAsOld                = errors.New("new password same as old password")
	ErrReferrerNotFound                 = errors.New("referrer not found")
	ErrNotAdmin                         = errors.New("not admin")

	ErrTotpCodeRequired                  = errors.New("totp code required")
	ErrTotpAlreadyEnabled                = errors.New("totp already enabled")
	ErrTotpNotEnabled                    = errors.New("totp not enabled")
	ErrTotpEnablingNotFound              = errors.New("totp enabling not found")
	ErrTotpEnablingConfirmed             = errors.New("totp enabling confirmed")
	ErrTotpEnablingCancelled             = errors.New("totp enabling cancelled")
	ErrTotpEnablingCancelledExpired      = errors.New("totp enabling cancelled expired")
	ErrTotpEnablingCancelledMaxAttempts  = errors.New("totp enabling cancelled max attempts")
	ErrTotpEnablingAccessDenied          = errors.New("totp enabling access denied")
	ErrTotpDisablingNotFound             = errors.New("totp disabling not found")
	ErrTotpDisablingConfirmed            = errors.New("totp disabling confirmed")
	ErrTotpDisablingCancelled            = errors.New("totp disabling cancelled")
	ErrTotpDisablingCancelledExpired     = errors.New("totp disabling cancelled expired")
	ErrTotpDisablingCancelledMaxAttempts = errors.New("totp disabling cancelled max attempts")
	ErrTotpDisablingAccessDenied         = errors.New("totp disabling access denied")
	ErrInvalidTotpCode                   = errors.New("invalid totp code")
	ErrBannedByIp                        = errors.New("banned by ip")

	ErrTelegramAlreadyLinked        = errors.New("telegram already linked")
	ErrHasActivePendingTelegramLink = errors.New("has active pending telegram link")
	ErrTelegramLinkNotFound         = errors.New("telegram link not found")
	ErrTelegramLinkConfirmed        = errors.New("telegram link confirmed")
	ErrTelegramLinkCancelled        = errors.New("telegram link cancelled")
	ErrTelegramLinkExpired          = errors.New("telegram link expired")
	ErrTelegramUserIdAlreadyExists  = errors.New("telegram user id already exists")
	ErrTelegramChatIdAlreadyExists  = errors.New("telegram chat id already exists")
	ErrTelegramNotLinked            = errors.New("telegram not linked")
)

type UserRepository interface {
	Create(ctx context.Context, email string, passwordHash []byte) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, email string, passwordHash []byte) (int64, error)
	IsEmailExists(ctx context.Context, email string) (bool, error)
	UpdatePassword(ctx context.Context, userId int64, passwordHash []byte) error
	GetPasswordHash(ctx context.Context, userId int64) ([]byte, error)
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

type PendingRepository interface {
	Create(ctx context.Context, param repo.CreateRegistrationParam) (int64, error)
	GetByID(ctx context.Context, registrationId int64) (*entity.PendingRegistration, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, registrationId int64) (*entity.PendingRegistration, error)
	GetByEmail(ctx context.Context, email string) (*entity.PendingRegistration, error)
	Update(ctx context.Context, pr *entity.PendingRegistration) error
	UpdateTx(ctx context.Context, tx *sql.Tx, pr *entity.PendingRegistration) error
}

type HashWorker interface {
	MakeHash(password string) ([]byte, error)
	CompareHashAndPassword(hash []byte, password string) error
}

type EmailWorker interface {
	SendConfirmationCode(ctx context.Context, email, code string, purpose email.CodePurpose) error
}

type TwoFaService interface {
	ValidateTotpCode(ctx context.Context, totpSecretEncrypted []byte, totpCode string) error
}

type FailsLimiter interface {
	IsBanned(clientIp string) (bool, time.Duration)
	OnSuccess(clientIp string)
	OnFailure(clientIp string)
}

type ChangePasswordParam struct {
	UserId      int64
	OldPassword string
	NewPassword string
}

func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return fmt.Errorf("%w: password must be min %d characters", ErrWeakPassword, MinPasswordLength)
	}

	if len(password) > MaxPasswordLength {
		return fmt.Errorf("%w: password must be max %d characters", ErrWeakPassword, MaxPasswordLength)
	}

	var (
		hasLetter bool
		hasDigit  bool
		hasUpper  bool
	)

	for _, char := range password {
		switch {
		case unicode.IsSpace(char):
			return fmt.Errorf("%w: password must not contain spaces", ErrWeakPassword)
		case unicode.IsUpper(char):
			hasUpper = true
			hasLetter = true
		case unicode.IsLetter(char):
			hasLetter = true
		case unicode.IsDigit(char):
			hasDigit = true
		}
	}

	if !hasLetter {
		return fmt.Errorf("%w: password must contain min 1 letter", ErrWeakPassword)
	}

	if !hasUpper {
		return fmt.Errorf("%w: password must contain min 1 upper letter", ErrWeakPassword)
	}

	if !hasDigit {
		return fmt.Errorf("%w: password must contain min 1 digit", ErrWeakPassword)
	}

	return nil
}

func ValidateEmail(email string) (string, error) {
	email = strings.ToLower(email)

	if strings.Contains(email, " ") {
		return "", ErrInvalidCredentials
	}

	if len(email) > MaxEmailLength {
		return "", ErrInvalidCredentials
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return "", ErrInvalidCredentials
	}

	return email, nil
}

func ValidateBrowserAndOs(browser, os string) error {
	if len(browser) == 0 || len(browser) > MaxBrowserLength {
		return ErrInvalidBrowser
	}
	if len(os) == 0 || len(os) > MaxOsLength {
		return ErrInvalidOs
	}

	return nil
}

func GenerateConfirmationCode(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length <= 0: %d", length)
	}

	code, err := rand.Int(rand.Reader, big.NewInt(int64(math.Pow10(length))))
	if err != nil {
		return "", err
	}

	format := fmt.Sprintf("%%0%dd", length)

	return fmt.Sprintf(format, code), nil
}

func ValidateConfirmationCode(confirmationCode string, length int) error {
	if len(confirmationCode) != length {
		return fmt.Errorf("%w: code length must be %d characters", ErrInvalidConfirmationCode, length)
	}

	for _, char := range confirmationCode {
		if !unicode.IsDigit(char) {
			return fmt.Errorf("%w: code must contain only digits", ErrInvalidConfirmationCode)
		}
	}

	return nil
}

func GenerateToken() (string, []byte, error) {
	b := make([]byte, TokenByteslen)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}

	token := base64.RawURLEncoding.EncodeToString(b)
	if len(token) != ExpectedTokenStrLen {
		return "", nil, fmt.Errorf("token len after encoding must be %d, not %d", ExpectedTokenStrLen, len(token))
	}

	hash := sha256.Sum256([]byte(token))

	return token, hash[:], nil
}

func HashToken(token string) ([]byte, error) {
	if len(token) != ExpectedTokenStrLen {
		return nil, ErrInvalidToken
	}

	sum := sha256.Sum256([]byte(token))
	return sum[:], nil
}
