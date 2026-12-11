package profile

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
)

var referralTokenPattern = regexp.MustCompile(referralTokenAllowedFmt)

type CreateProfileParam struct {
	ReferrerId int64
}

type CreateProfileResult struct {
	ReferralToken string
	ReferralURL   string
}

type UpdateReferralTokenForAdminParam struct {
	ReferrerId    int64
	ReferralToken string
	UpdatedBy     int64
}

const (
	MinReferralTokenLen     = 4
	MaxReferralTokenLen     = 32
	AutoReferralTokenLen    = 8
	referralTokenAllowedFmt = `^[a-zA-Z0-9_-]+$`
)

type Repository interface {
	Create(ctx context.Context, param *repo.CreateProfileParam) error
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateProfileParam) error
	GetReferrerIdByToken(ctx context.Context, referralToken string) (int64, error)
	GetUserProfile(ctx context.Context, referrerId int64) (*entity.ReferralProfile, error)
	UpdateReferralToken(ctx context.Context, referrerId int64, referralToken string) error
	UpdateReferralTokenTx(ctx context.Context, tx *sql.Tx, referrerId int64, referralToken string) error
	IncreaseBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
	RefundBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
	DeductBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
	IncreaseTotalWithdrawn(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error
}

type ProfileUserView struct {
	ReferralURL   string
	ReferralToken string

	Status entity.ProfileStatus

	AvailableUSD      float64
	TotalEarnedUSD    float64
	TotalWithdrawnUSD float64
}

type ProfileAdminView struct {
	ReferrerId int64

	ReferralURL   string
	ReferralToken string

	Status entity.ProfileStatus

	AvailableUSD      float64
	TotalEarnedUSD    float64
	TotalWithdrawnUSD float64

	CreatedAt time.Time
	UpdatedAt time.Time
}

func generateReferralToken() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

	b := make([]byte, AutoReferralTokenLen)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[n.Int64()]
	}

	return string(b), nil
}

func NormalizeReferralToken(token string) string {
	return strings.TrimSpace(token)
}

func ValidateReferralToken(token string) error {
	token = NormalizeReferralToken(token)
	if token == "" {
		return service.ErrInvalidReferralToken
	}
	if len(token) < MinReferralTokenLen || len(token) > MaxReferralTokenLen {
		return service.ErrInvalidReferralToken
	}
	if !referralTokenPattern.MatchString(token) {
		return service.ErrInvalidReferralToken
	}

	return nil
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrProfileNotFound) {
		return service.ErrProfileNotFound
	}

	return err
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrProfileNotFound) {
		return service.ErrProfileNotFound
	}

	return handleViolationError(err)
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}
	if errors.Is(err, repo.ErrProfileAlreadyExists) {
		return service.ErrProfileAlreadyExists
	}
	if errors.Is(err, repo.ErrReferralTokenAlreadyExists) {
		return service.ErrReferralTokenAlreadyExists
	}
	if errors.Is(err, repo.ErrNotEnoughBalance) {
		return service.ErrNotEnoughBalance
	}

	return err
}
