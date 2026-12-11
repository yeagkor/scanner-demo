package twofa

import (
	"context"
	"database/sql"
	"errors"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/auth/pkg/email"
)

type TotpEnablingRepository interface {
	Create(ctx context.Context, param *repo.CreateTotpEnablingParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateTotpEnablingParam) (int64, error)
	GetByID(ctx context.Context, enablingId int64) (*entity.PendingTotpEnabling, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, enablingId int64) (*entity.PendingTotpEnabling, error)
	Update(ctx context.Context, totpEnabling *entity.PendingTotpEnabling) error
	UpdateTx(ctx context.Context, tx *sql.Tx, totpEnabling *entity.PendingTotpEnabling) error
	GetUserActiveTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.PendingTotpEnabling, error)
}

type TotpDisablingRepository interface {
	Create(ctx context.Context, param *repo.CreateTotpDisablingParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateTotpDisablingParam) (int64, error)
	GetByID(ctx context.Context, disablingId int64) (*entity.PendingTotpDisabling, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, disablingId int64) (*entity.PendingTotpDisabling, error)
	Update(ctx context.Context, totpDisabling *entity.PendingTotpDisabling) error
	UpdateTx(ctx context.Context, tx *sql.Tx, totpDisabling *entity.PendingTotpDisabling) error
	GetUserActiveTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.PendingTotpDisabling, error)
}

type UserRepository interface {
	GetByID(ctx context.Context, userId int64) (*entity.User, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.User, error)
	EnableTotpTx(ctx context.Context, tx *sql.Tx, userId int64, totpSecret []byte) error
	DisableTotpTx(ctx context.Context, tx *sql.Tx, userId int64) error
}

type TotpWorker interface {
	GenerateSecret(issuer, email string) (string, string, error)
	GenerateURLFromSecret(issuer, email, secret string) (string, error)
	ValidateCode(code, secret string) error
}

type EncryptWorker interface {
	Encrypt(plaintext string) ([]byte, error)
	Decrypt(ciphertext []byte) ([]byte, error)
}

type EmailWorker interface {
	SendConfirmationCode(ctx context.Context, email, code string, purpose email.CodePurpose) error
}

type UserService interface {
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

type StartEnableTotpResp struct {
	EnablingId int64
	TotpSecret string
	TotpURL    string
}

type ConfirmEnableTotpParam struct {
	EnablingId       int64
	UserId           int64
	ConfirmationCode string
	TotpCode         string
}

type ConfirmDisableTotpParam struct {
	DisablingId      int64
	UserId           int64
	ConfirmationCode string
	TotpCode         string
}

func handleEnableCreateError(err error) error {
	return handleEnableViolationError(err)
}

func handleEnableGetError(err error) error {
	if errors.Is(err, repo.ErrPendingNotFound) {
		return service.ErrTotpEnablingNotFound
	}

	return err
}

func handleEnableUpdateError(err error) error {
	if errors.Is(err, repo.ErrPendingNotFound) {
		return service.ErrTotpEnablingNotFound
	}

	return handleEnableViolationError(err)
}

func handleEnableViolationError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}
	if errors.Is(err, repo.ErrPendingConfirmed) {
		return service.ErrTotpEnablingConfirmed
	}
	if errors.Is(err, repo.ErrPendingCancelled) {
		return service.ErrTotpEnablingCancelled
	}

	return err
}

func handleDisableCreateError(err error) error {
	return handleDisableViolationError(err)
}

func handleDisableGetError(err error) error {
	if errors.Is(err, repo.ErrPendingNotFound) {
		return service.ErrTotpDisablingNotFound
	}

	return err
}

func handleDisableUpdateError(err error) error {
	if errors.Is(err, repo.ErrPendingNotFound) {
		return service.ErrTotpDisablingNotFound
	}

	return handleDisableViolationError(err)
}

func handleDisableViolationError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}
	if errors.Is(err, repo.ErrPendingConfirmed) {
		return service.ErrTotpDisablingConfirmed
	}
	if errors.Is(err, repo.ErrPendingCancelled) {
		return service.ErrTotpDisablingCancelled
	}

	return err
}

func mapPendingEnablingResultToError(result service.PendingCheckResult) error {
	return service.ErrTotpEnablingCancelledExpired
}

func mapPendingDisablingResultToError(result service.PendingCheckResult) error {
	return service.ErrTotpDisablingCancelledExpired
}

func mapCodeResultToError(result service.CodeCheckResult) error {
	return service.ErrInvalidConfirmationCode
}
