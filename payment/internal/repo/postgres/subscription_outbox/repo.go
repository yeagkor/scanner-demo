package subscriptionoutbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/repo"
	"github.com/yeagkor/scanner-demo/payment/internal/repo/postgres"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, param repo.CreateSubscriptionOutboxParam) (int64, error) {
	const op = "repo.subscriptionoutbox.Create"

	outboxId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateSubscriptionOutboxParam) (int64, error) {
	const op = "repo.subscriptionoutbox.CreateTx"

	outboxId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *Repository) GetUnprocessed(ctx context.Context, limit int) ([]entity.PaymentSubscriptionOutbox, error) {
	const op = "repo.subscriptionoutbox.GetUnprocessed"

	query := `
		SELECT outbox_id, payment_id, subscription_id, event,
		retry_count, last_error, created_at, last_retry_at, processed_at
		FROM payment_subscription_outbox WHERE processed_at IS NULL
		ORDER BY created_at LIMIT $1;`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var outboxes []entity.PaymentSubscriptionOutbox
	for rows.Next() {
		var outbox entity.PaymentSubscriptionOutbox
		err := rows.Scan(&outbox.OutboxId, &outbox.PaymentId, &outbox.SubscriptionId, &outbox.Event,
			&outbox.RetryCount, &outbox.LastError, &outbox.CreatedAt, &outbox.LastRetryAt, &outbox.ProcessedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		outboxes = append(outboxes, outbox)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return outboxes, nil
}

func (r *Repository) MarkProcessedTx(ctx context.Context, tx *sql.Tx, outboxId int64) error {
	const op = "repo.subscriptionoutbox.MarkProcessedTx"

	query := `
		UPDATE payment_subscription_outbox SET processed_at = now()
		WHERE outbox_id = $1 AND processed_at IS NULL`

	_, err := tx.ExecContext(ctx, query, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) MarkFailedTx(ctx context.Context, tx *sql.Tx, outboxId int64, errMsg string) error {
	const op = "repo.subscriptionoutbox.MarkFailedTx"

	query := `
		UPDATE payment_subscription_outbox SET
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

func (r *Repository) create(ctx context.Context, q postgres.Querier, param repo.CreateSubscriptionOutboxParam) (int64, error) {
	query := `
		INSERT INTO payment_subscription_outbox (payment_id, subscription_id, event)
		VALUES ($1, $2, $3) RETURNING outbox_id;`

	var outboxId int64
	err := q.QueryRowContext(ctx, query, param.PaymentId, param.SubscriptionId, param.Event).Scan(&outboxId)
	if err == nil {
		return outboxId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_payment_subscription_outbox_payment":
				return 0, repo.ErrPaymentNotFound
			case "fk_payment_subscription_outbox_subscription":
				return 0, repo.ErrSubscriptionNotFound
			}
		} else if pgErr.Code == postgres.CodeCheckViolation {
			switch pgErr.Constraint {
			case "chk_payment_subscription_outbox_event":
				return 0, repo.ErrInvalidPaymentOutboxEvent
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			switch pgErr.Constraint {
			case "uniq_payment_subscription_outbox_event":
				return 0, repo.ErrPaymentOutboxAlreadyExists
			}
		}
	}

	return 0, err
}
