package eventoutbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo/postgres"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, param *repo.CreateEventOutboxParam) (int64, error) {
	const op = "repo.eventoutbox.Create"

	outboxId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateEventOutboxParam) (int64, error) {
	const op = "repo.eventoutbox.CreateTx"

	outboxId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *Repository) GetUnprocessed(ctx context.Context, limit int) ([]*entity.EventOutbox, error) {
	const op = "repo.eventoutbox.GetUnprocessed"

	query := `
		SELECT outbox_id, subscription_id, user_id, event, start_date, end_date,
		retry_count, last_error, created_at, last_retry_at, processed_at
		FROM subscription_event_outbox WHERE processed_at IS NULL
		ORDER BY created_at LIMIT $1;`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var outboxes []*entity.EventOutbox
	for rows.Next() {
		var outbox entity.EventOutbox
		err := rows.Scan(&outbox.OutboxId, &outbox.SubscriptionId, &outbox.UserId, &outbox.Event, &outbox.StartDate, &outbox.EndDate,
			&outbox.RetryCount, &outbox.LastError, &outbox.CreatedAt, &outbox.LastRetryAt, &outbox.ProcessedAt)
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

func (r *Repository) MarkProcessed(ctx context.Context, outboxId int64) error {
	const op = "repo.eventoutbox.MarkProcessed"

	query := `
		UPDATE subscription_event_outbox SET processed_at = now()
		WHERE outbox_id = $1 AND processed_at IS NULL`

	_, err := r.db.ExecContext(ctx, query, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) MarkProcessedTx(ctx context.Context, tx *sql.Tx, outboxId int64) error {
	const op = "repo.eventoutbox.MarkProcessedTx"

	query := `
		UPDATE subscription_event_outbox SET processed_at = now()
		WHERE outbox_id = $1 AND processed_at IS NULL`

	_, err := tx.ExecContext(ctx, query, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) MarkFailed(ctx context.Context, outboxId int64, errMsg string) error {
	const op = "repo.eventoutbox.MarkFailed"

	query := `
		UPDATE subscription_event_outbox SET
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

func (r *Repository) MarkFailedTx(ctx context.Context, tx *sql.Tx, outboxId int64, errMsg string) error {
	const op = "repo.eventoutbox.MarkFailedTx"

	query := `
		UPDATE subscription_event_outbox SET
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

func (r *Repository) create(ctx context.Context, q postgres.Querier, param *repo.CreateEventOutboxParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO subscription_event_outbox (subscription_id, user_id, event, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5) RETURNING outbox_id;`

	var outboxId int64
	err := q.QueryRowContext(ctx, query,
		param.SubscriptionId, param.UserId, param.Event, param.StartDate, param.EndDate).Scan(&outboxId)
	if err == nil {
		return outboxId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_subscription_event_outbox_subscription":
				return 0, repo.ErrSubscriptionNotFound
			case "fk_subscription_event_outbox_user":
				return 0, repo.ErrUserNotFound
			}
		}
	}

	return 0, err
}
