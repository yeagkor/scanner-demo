package referraloutbox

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

func (r *Repository) Create(ctx context.Context, param repo.CreateReferralOutboxParam) (int64, error) {
	const op = "repo.referraloutbox.Create"

	outboxId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateReferralOutboxParam) (int64, error) {
	const op = "repo.referraloutbox.CreateTx"

	outboxId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return outboxId, nil
}

func (r *Repository) GetUnprocessed(ctx context.Context, limit int) ([]entity.PaymentReferralOutbox, error) {
	const op = "repo.referraloutbox.GetUnprocessed"

	query := `
		SELECT outbox_id, payment_id, referrer_id, referred_user_id,
		payment_amount_usd, created_at, processed_at
		FROM payment_referral_outbox WHERE processed_at IS NULL
		ORDER BY created_at LIMIT $1;`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var outboxes []entity.PaymentReferralOutbox
	for rows.Next() {
		var outbox entity.PaymentReferralOutbox
		err := rows.Scan(&outbox.OutboxId, &outbox.PaymentId, &outbox.ReferrerId, &outbox.ReferredUserId,
			&outbox.PaymentAmountUSD, &outbox.CreatedAt, &outbox.ProcessedAt)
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
	const op = "repo.referraloutbox.MarkProcessedTx"

	query := `
		UPDATE payment_referral_outbox SET processed_at = now()
		WHERE outbox_id = $1 AND processed_at IS NULL`

	_, err := tx.ExecContext(ctx, query, outboxId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param repo.CreateReferralOutboxParam) (int64, error) {
	query := `
		INSERT INTO payment_referral_outbox (payment_id, referrer_id, referred_user_id, payment_amount_usd)
		VALUES ($1, $2, $3, $4) RETURNING outbox_id;`

	var outboxId int64
	err := q.QueryRowContext(ctx, query,
		param.PaymentId, param.ReferrerId, param.ReferredUserId, param.PaymentAmountUSD).Scan(&outboxId)
	if err == nil {
		return outboxId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_payment_referral_outbox_payment":
				return 0, repo.ErrPaymentNotFound
			case "fk_payment_referral_outbox_referrer":
				return 0, repo.ErrReferrerNotFound
			case "fk_payment_referral_outbox_referred":
				return 0, repo.ErrReferredUserNotFound
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			switch pgErr.Constraint {
			case "uniq_payment_referral_outbox_payment":
				return 0, repo.ErrPaymentOutboxAlreadyExists
			}
		}
	}

	return 0, err
}
