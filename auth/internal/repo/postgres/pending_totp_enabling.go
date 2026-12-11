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

type PendingTotpEnablingRepository struct {
	db *sql.DB
}

func NewPendingTotpEnablingRepository(db *sql.DB) *PendingTotpEnablingRepository {
	return &PendingTotpEnablingRepository{
		db: db,
	}
}

func (r *PendingTotpEnablingRepository) Create(ctx context.Context, param *repo.CreateTotpEnablingParam) (int64, error) {
	const op = "repo.postgres.pendingTotpEnabling.Create"

	enablingId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return enablingId, nil
}

func (r *PendingTotpEnablingRepository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateTotpEnablingParam) (int64, error) {
	const op = "repo.postgres.pendingTotpEnabling.CreateTx"

	enablingId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return enablingId, nil
}

func (r *PendingTotpEnablingRepository) GetByID(ctx context.Context, enablingId int64) (*entity.PendingTotpEnabling, error) {
	const op = "repo.postgres.pendingTotpEnabling.GetByID"

	query := `
		SELECT enabling_id, user_id, totp_secret,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_enablings WHERE enabling_id = $1;`

	totpEnabling, err := r.getById(ctx, r.db, query, enablingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return totpEnabling, nil
}

func (r *PendingTotpEnablingRepository) GetByIDTx(ctx context.Context, tx *sql.Tx, enablingId int64) (*entity.PendingTotpEnabling, error) {
	const op = "repo.postgres.pendingTotpEnabling.GetByIDTx"

	query := `
		SELECT enabling_id, user_id, totp_secret,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_enablings WHERE enabling_id = $1
		FOR UPDATE;`

	totpEnabling, err := r.getById(ctx, tx, query, enablingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return totpEnabling, nil
}

func (r *PendingTotpEnablingRepository) GetUserActive(ctx context.Context, userId int64) (*entity.PendingTotpEnabling, error) {
	const op = "repo.postgres.pendingTotpEnabling.GetUserActive"

	query := `
		SELECT enabling_id, user_id, totp_secret,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_enablings
		WHERE user_id = $1 AND status = 'pending';`

	var totpEnabling entity.PendingTotpEnabling
	err := r.db.QueryRowContext(ctx, query, userId).Scan(
		&totpEnabling.EnablingId, &totpEnabling.UserId, &totpEnabling.TotpSecret,
		&totpEnabling.ConfirmationCode, &totpEnabling.CodeExpiresAt,
		&totpEnabling.Status, &totpEnabling.FailedAttempts, &totpEnabling.ResendCount,
		&totpEnabling.LastAttemptAt, &totpEnabling.LastResendAt,
		&totpEnabling.CreatedAt, &totpEnabling.ExpiresAt, &totpEnabling.ConfirmedAt,
		&totpEnabling.CancelledAt, &totpEnabling.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrPendingNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &totpEnabling, nil
}

func (r *PendingTotpEnablingRepository) GetUserActiveTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.PendingTotpEnabling, error) {
	const op = "repo.postgres.pendingTotpEnabling.GetUserActiveTx"

	query := `
		SELECT enabling_id, user_id, totp_secret,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_enablings
		WHERE user_id = $1 AND status = 'pending' FOR UPDATE;`

	var totpEnabling entity.PendingTotpEnabling
	err := tx.QueryRowContext(ctx, query, userId).Scan(
		&totpEnabling.EnablingId, &totpEnabling.UserId, &totpEnabling.TotpSecret,
		&totpEnabling.ConfirmationCode, &totpEnabling.CodeExpiresAt,
		&totpEnabling.Status, &totpEnabling.FailedAttempts, &totpEnabling.ResendCount,
		&totpEnabling.LastAttemptAt, &totpEnabling.LastResendAt,
		&totpEnabling.CreatedAt, &totpEnabling.ExpiresAt, &totpEnabling.ConfirmedAt,
		&totpEnabling.CancelledAt, &totpEnabling.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrPendingNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &totpEnabling, nil
}

func (r *PendingTotpEnablingRepository) Update(ctx context.Context, totpEnabling *entity.PendingTotpEnabling) error {
	const op = "repo.postgres.pendingTotpEnabling.Update"

	if err := r.update(ctx, r.db, totpEnabling); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingTotpEnablingRepository) UpdateTx(ctx context.Context, tx *sql.Tx, totpEnabling *entity.PendingTotpEnabling) error {
	const op = "repo.postgres.pendingTotpEnabling.UpdateTx"

	if err := r.update(ctx, tx, totpEnabling); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingTotpEnablingRepository) create(ctx context.Context, q Querier, param *repo.CreateTotpEnablingParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO pending_totp_enablings
	(user_id, totp_secret, confirmation_code, code_expires_at,
	 status, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING enabling_id;`

	var enablingId int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.TotpSecret, param.ConfirmationCode, param.CodeExpiresAt,
		entity.TotpEnablingStatusPending, param.ExpiresAt).Scan(&enablingId)

	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == CodeForeignKeyViolation {
				switch pgErr.Constraint {
				case "fk_pending_totp_enablings_user":
					return 0, repo.ErrUserNotFound
				}
			} else if pgErr.Code == CodeUniqueViolation {
				switch pgErr.Constraint {
				case "uq_pending_totp_enablings_for_user":
					return 0, repo.ErrUserHasActiveTotpEnabling
				}
			}
		}

		return 0, err
	}

	return enablingId, nil
}

func (r *PendingTotpEnablingRepository) getById(ctx context.Context, q Querier, query string, enablingId int64) (*entity.PendingTotpEnabling, error) {
	var totpEnabling entity.PendingTotpEnabling
	err := q.QueryRowContext(ctx, query, enablingId).Scan(
		&totpEnabling.EnablingId, &totpEnabling.UserId, &totpEnabling.TotpSecret,
		&totpEnabling.ConfirmationCode, &totpEnabling.CodeExpiresAt,
		&totpEnabling.Status, &totpEnabling.FailedAttempts, &totpEnabling.ResendCount,
		&totpEnabling.LastAttemptAt, &totpEnabling.LastResendAt,
		&totpEnabling.CreatedAt, &totpEnabling.ExpiresAt, &totpEnabling.ConfirmedAt,
		&totpEnabling.CancelledAt, &totpEnabling.CancellationReason,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPendingNotFound
		}
		return nil, err
	}

	return &totpEnabling, nil
}

func (r *PendingTotpEnablingRepository) update(ctx context.Context, q Querier, totpEnabling *entity.PendingTotpEnabling) error {
	query := `
		UPDATE pending_totp_enablings
		SET confirmation_code = $1, code_expires_at = $2,
		    status = $3, failed_attempts = $4, resend_count = $5,
		    last_attempt_at = $6, last_resend_at = $7,
		    confirmed_at = $8, cancelled_at = $9,
		    cancellation_reason = $10
		WHERE enabling_id = $11 AND status NOT IN ('confirmed', 'cancelled');`

	res, err := q.ExecContext(ctx, query,
		totpEnabling.ConfirmationCode, totpEnabling.CodeExpiresAt,
		totpEnabling.Status, totpEnabling.FailedAttempts, totpEnabling.ResendCount,
		totpEnabling.LastAttemptAt, totpEnabling.LastResendAt,
		totpEnabling.ConfirmedAt, totpEnabling.CancelledAt,
		totpEnabling.CancellationReason,
		totpEnabling.EnablingId)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return r.handleUpdateError(ctx, q, totpEnabling.EnablingId)
	}

	return nil
}

func (r *PendingTotpEnablingRepository) handleUpdateError(ctx context.Context, q Querier, enablingId int64) error {
	query := `SELECT status FROM pending_totp_enablings WHERE enabling_id = $1;`

	var status entity.TotpEnablingStatus
	err := q.QueryRowContext(ctx, query, enablingId).Scan(&status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrPendingNotFound
		}
		return err
	}

	if status == entity.TotpEnablingStatusConfirmed {
		return repo.ErrPendingConfirmed
	}
	if status == entity.TotpEnablingStatusCancelled {
		return repo.ErrPendingCancelled
	}

	return fmt.Errorf("unexpected error: unexpected pending status: %s", status)
}
