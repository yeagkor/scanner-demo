package user

import (
	"context"
	"strings"
	"time"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
)

type UserView struct {
	UserId           int64
	Email            string
	TelegramLinked   bool
	TelegramUserId   *int64
	TelegramChatId   *int64
	TelegramUsername *string
	TotpEnabled      bool
	IsAdmin          bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Repository interface {
	GetByID(ctx context.Context, userId int64) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetReferrerIdByID(ctx context.Context, userId int64) (*int64, error)
	GetUserReferralsCount(ctx context.Context, userId int64) (int32, error)
	GetUsersCount(ctx context.Context) (int64, error)
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

func validateEmail(email string) (string, error) {
	email = strings.ToLower(email)

	if strings.Contains(email, " ") {
		return "", service.ErrInvalidEmail
	}

	if len(email) > service.MaxEmailLength {
		return "", service.ErrInvalidEmail
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return "", service.ErrInvalidEmail
	}

	return email, nil
}
