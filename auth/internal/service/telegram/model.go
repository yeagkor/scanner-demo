package telegram

import (
	"context"
	"database/sql"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
)

type PendingCheckResult int

const (
	PendingActive PendingCheckResult = iota
	PendingExpired
)

type Repository interface {
	Create(ctx context.Context, param *repo.CreateTelegramLinkParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateTelegramLinkParam) (int64, error)
	GetById(ctx context.Context, linkId int64) (*entity.PendingTelegramLink, error)
	GetByIdTx(ctx context.Context, tx *sql.Tx, linkId int64) (*entity.PendingTelegramLink, error)
	GetUserPendingTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.PendingTelegramLink, error)
	GetByTokenHashTx(ctx context.Context, tx *sql.Tx, tokenHash []byte) (*entity.PendingTelegramLink, error)
	Update(ctx context.Context, link *entity.PendingTelegramLink) error
	UpdateTx(ctx context.Context, tx *sql.Tx, link *entity.PendingTelegramLink) error
}

type UserRepository interface {
	GetByID(ctx context.Context, userId int64) (*entity.User, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.User, error)
	GetByTelegramIDTx(ctx context.Context, tx *sql.Tx, telegramUserId int64) (*entity.User, error)
	LinkTelegramTx(ctx context.Context, tx *sql.Tx, param *repo.LinkTelegramParam) error
	UnlinkTelegramByIdTx(ctx context.Context, tx *sql.Tx, userId int64) error
	UnlinkTelegramByTelegramIdTx(ctx context.Context, tx *sql.Tx, telegramUserId int64) error
	GetTelegramLinked(ctx context.Context) ([]*UserWithTelegramLink, error)
	UpdateTelegramUsernames(ctx context.Context, users []*UserWithTelegramLink) error
}

type UserService interface {
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

type TelegramOutboxService interface {
	CreateOutboxTx(ctx context.Context, tx *sql.Tx, userId int64) error
}

type ConfirmTelegramLinkParam struct {
	LinkToken        string
	TelegramUserId   int64
	TelegramChatId   int64
	TelegramUsername string
}

type UserWithTelegramLink struct {
	UserId           int64
	TelegramUserId   int64
	TelegramChatId   int64
	TelegramUsername string
}

func mapPendingResultToError(result PendingCheckResult) error {
	return service.ErrTelegramLinkExpired
}
