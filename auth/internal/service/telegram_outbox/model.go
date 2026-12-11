package telegramoutbox

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
)

const (
	ProcessOutboxInterval = time.Second
	OutboxesLimit         = 100
)

type Repository interface {
	Create(ctx context.Context, userId int64) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, userId int64) (int64, error)
	GetUnprocessed(ctx context.Context, limit int) ([]*entity.TelegramUnlinkOutbox, error)
	MarkProcessed(ctx context.Context, outboxId int64) error
	MarkProcessedTx(ctx context.Context, tx *sql.Tx, outboxId int64) error
	MarkFailed(ctx context.Context, outboxId int64, errMsg string) error
	MarkFailedTx(ctx context.Context, tx *sql.Tx, outboxId int64, errMsg string) error
}

type GatewayClient interface {
	OnTelegramUnlinked(parent context.Context, userId int64) error
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}

	return err
}
