package credentials

import (
	"context"
	"database/sql"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/auth/internal/service/session"
)

type PendingCheckResult int

const (
	PendingActive PendingCheckResult = iota
	PendingExpired
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByID(ctx context.Context, userId int64) (*entity.User, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.User, error)
	GetPasswordHashTx(ctx context.Context, tx *sql.Tx, userId int64) ([]byte, error)
	UpdateTx(ctx context.Context, tx *sql.Tx, user *entity.User) error
	UpdatePasswordTx(ctx context.Context, tx *sql.Tx, userId int64, passwordHash []byte) error
}

type PendingRepository interface {
	Create(ctx context.Context, param *repo.CreateResetParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateResetParam) (int64, error)
	GetByTokenHash(ctx context.Context, tokenHash []byte) (*entity.PendingReset, error)
	GetByTokenHashTx(ctx context.Context, tx *sql.Tx, tokenHash []byte) (*entity.PendingReset, error)
	Update(ctx context.Context, pendingRes *entity.PendingReset) error
	UpdateTx(ctx context.Context, tx *sql.Tx, pendingRes *entity.PendingReset) error
}

type HashWorker interface {
	MakeHash(password string) ([]byte, error)
	CompareHashAndPassword(hash []byte, password string) error
}

type SessionService interface {
	OnPasswordChanged(ctx context.Context, tx *sql.Tx, userId int64) ([]int64, error)
	CreateSession(ctx context.Context, tx *sql.Tx, user *entity.User, clientIp, browser, os string) (*session.LoginResp, error)
}

type EmailWorker interface {
	SendResetURL(ctx context.Context, email, url string) error
}

type ChangePasswordParam struct {
	ClientIp string
	Browser  string
	Os       string

	UserId      int64
	OldPassword string
	NewPassword string
	TotpCode    *string
}

type ChangePasswordResp struct {
	AccessToken  string
	RefreshToken string
	RevokedIds   []int64
}

func mapPendingResultToError(result PendingCheckResult) error {
	return service.ErrResetExpired
}
