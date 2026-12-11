package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
)

type TelegramUnlinkOutboxRepository struct {
	db *sql.DB
}

func NewTelegramUnlinkOutboxRepository(db *sql.DB) *TelegramUnlinkOutboxRepository {
	return &TelegramUnlinkOutboxRepository{db: db}
}

func (r *TelegramUnlinkOutboxRepository) Create(ctx context.Context, userId int64) (int64, error) {
	const op = "repo.telegramoutbox.Create"

	outboxId, err := r.create(ctx, r.db, userId)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *TelegramUnlinkOutboxRepository) CreateTx(ctx context.Context, tx *sql.Tx, userId int64) (int64, error) {
	const op = "repo.telegramoutbox.CreateTx"

	outboxId, err := r.create(ctx, tx, userId)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *TelegramUnlinkOutboxRepository) GetUnprocessed(ctx context.Context, limit int) ([]*entity.TelegramUnlinkOutbox, error) {
	const op = "repo.telegramoutbox.GetUnprocessed"

	query := `
		SELECT outbox_id, user_id, retry_count, last_error, created_at, last_retry_at, processed_at
		FROM telegram_unlink_outbox WHERE processed_at IS NULL
		ORDER BY created_at LIMIT $1;`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var outboxes []*entity.TelegramUnlinkOutbox
	for rows.Next() {
		var outbox entity.TelegramUnlinkOutbox
		err := rows.Scan(&outbox.OutboxId, &outbox.UserId, &outbox.RetryCount, &outbox.LastError,
			&outbox.CreatedAt, &outbox.LastRetryAt, &outbox.ProcessedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		outboxes = append(outboxes, &outbox)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return outboxes, nil
}

func (r *TelegramUnlinkOutboxRepository) MarkProcessed(ctx context.Context, outboxId int64) error {
	const op = "repo.telegramoutbox.MarkProcessed"

	query := `
		UPDATE telegram_unlink_outbox SET processed_at = now()
		WHERE outbox_id = $1 AND processed_at IS NULL`

	_, err := r.db.ExecContext(ctx, query, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *TelegramUnlinkOutboxRepository) MarkProcessedTx(ctx context.Context, tx *sql.Tx, outboxId int64) error {
	const op = "repo.telegramoutbox.MarkProcessedTx"

	query := `
		UPDATE telegram_unlink_outbox SET processed_at = now()
		WHERE outbox_id = $1 AND processed_at IS NULL`

	_, err := tx.ExecContext(ctx, query, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *TelegramUnlinkOutboxRepository) MarkFailed(ctx context.Context, outboxId int64, errMsg string) error {
	const op = "repo.telegramoutbox.MarkFailed"

	query := `
		UPDATE telegram_unlink_outbox SET
		retry_count = retry_count + 1,
		last_error = $1,
		last_retry_at = now()
		WHERE outbox_id = $2 AND processed_at IS NULL`

	_, err := r.db.ExecContext(ctx, query, errMsg, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *TelegramUnlinkOutboxRepository) MarkFailedTx(ctx context.Context, tx *sql.Tx, outboxId int64, errMsg string) error {
	const op = "repo.telegramoutbox.MarkFailedTx"

	query := `
		UPDATE telegram_unlink_outbox SET
		retry_count = retry_count + 1,
		last_error = $1,
		last_retry_at = now()
		WHERE outbox_id = $2 AND processed_at IS NULL`

	_, err := tx.ExecContext(ctx, query, errMsg, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *TelegramUnlinkOutboxRepository) create(ctx context.Context, q Querier, userId int64) (int64, error) {
	query := `
		INSERT INTO telegram_unlink_outbox (user_id)
		VALUES ($1) RETURNING outbox_id;`

	var outboxId int64
	err := q.QueryRowContext(ctx, query, userId).Scan(&outboxId)
	if err == nil {
		return outboxId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_telegram_unlink_outbox_user":
				return 0, repo.ErrUserNotFound
			}
		}
	}

	return 0, err
}
