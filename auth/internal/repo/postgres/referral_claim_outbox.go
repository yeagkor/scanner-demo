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

type ReferralClaimOutboxRepository struct {
	db *sql.DB
}

func NewReferralClaimOutboxRepository(db *sql.DB) *ReferralClaimOutboxRepository {
	return &ReferralClaimOutboxRepository{db: db}
}

func (r *ReferralClaimOutboxRepository) CreateTx(ctx context.Context, tx *sql.Tx, userId int64, referralToken string) (int64, error) {
	const op = "repo.referralclaimoutbox.CreateTx"

	outboxId, err := r.create(ctx, tx, userId, referralToken)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *ReferralClaimOutboxRepository) GetUnprocessed(ctx context.Context, limit int) ([]*entity.ReferralClaimOutbox, error) {
	const op = "repo.referralclaimoutbox.GetUnprocessed"

	query := `
		SELECT outbox_id, user_id, referral_token, retry_count, last_error,
		       created_at, last_retry_at, processed_at
		FROM referral_claim_outbox WHERE processed_at IS NULL
		ORDER BY created_at LIMIT $1;`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var outboxes []*entity.ReferralClaimOutbox
	for rows.Next() {
		var outbox entity.ReferralClaimOutbox
		err := rows.Scan(&outbox.OutboxId, &outbox.UserId, &outbox.ReferralToken, &outbox.RetryCount, &outbox.LastError,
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

func (r *ReferralClaimOutboxRepository) MarkProcessed(ctx context.Context, outboxId int64) error {
	const op = "repo.referralclaimoutbox.MarkProcessed"

	query := `
		UPDATE referral_claim_outbox SET processed_at = now()
		WHERE outbox_id = $1 AND processed_at IS NULL`

	_, err := r.db.ExecContext(ctx, query, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *ReferralClaimOutboxRepository) MarkFailed(ctx context.Context, outboxId int64, errMsg string) error {
	const op = "repo.referralclaimoutbox.MarkFailed"

	query := `
		UPDATE referral_claim_outbox SET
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

func (r *ReferralClaimOutboxRepository) create(ctx context.Context, q Querier, userId int64, referralToken string) (int64, error) {
	query := `
		INSERT INTO referral_claim_outbox (user_id, referral_token)
		VALUES ($1, $2) RETURNING outbox_id;`

	var outboxId int64
	err := q.QueryRowContext(ctx, query, userId, referralToken).Scan(&outboxId)
	if err == nil {
		return outboxId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_referral_claim_outbox_user":
				return 0, repo.ErrUserNotFound
			}
		}
	}

	return 0, err
}
