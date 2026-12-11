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

type PendingTotpDisablingRepository struct {
	db *sql.DB
}

func NewPendingTotpDisablingRepository(db *sql.DB) *PendingTotpDisablingRepository {
	return &PendingTotpDisablingRepository{
		db: db,
	}
}

func (r *PendingTotpDisablingRepository) Create(ctx context.Context, param *repo.CreateTotpDisablingParam) (int64, error) {
	const op = "repo.postgres.pendingTotpDisabling.Create"

	disablingId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return disablingId, nil
}

func (r *PendingTotpDisablingRepository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateTotpDisablingParam) (int64, error) {
	const op = "repo.postgres.pendingTotpDisabling.CreateTx"

	disablingId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return disablingId, nil
}

func (r *PendingTotpDisablingRepository) GetByID(ctx context.Context, disablingId int64) (*entity.PendingTotpDisabling, error) {
	const op = "repo.postgres.pendingTotpDisabling.GetByID"

	query := `
		SELECT disabling_id, user_id,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_disablings WHERE disabling_id = $1;`

	totpDisabling, err := r.getById(ctx, r.db, query, disablingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return totpDisabling, nil
}

func (r *PendingTotpDisablingRepository) GetByIDTx(ctx context.Context, tx *sql.Tx, disablingId int64) (*entity.PendingTotpDisabling, error) {
	const op = "repo.postgres.pendingTotpDisabling.GetByIDTx"

	query := `
		SELECT disabling_id, user_id,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_disablings WHERE disabling_id = $1
		FOR UPDATE;`

	totpDisabling, err := r.getById(ctx, tx, query, disablingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return totpDisabling, nil
}

func (r *PendingTotpDisablingRepository) GetUserActive(ctx context.Context, userId int64) (*entity.PendingTotpDisabling, error) {
	const op = "repo.postgres.pendingTotpDisabling.GetUserActive"

	query := `
		SELECT disabling_id, user_id,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_disablings
		WHERE user_id = $1 AND status = 'pending';`

	var totpEnabling entity.PendingTotpDisabling
	err := r.db.QueryRowContext(ctx, query, userId).Scan(
		&totpEnabling.DisablingId, &totpEnabling.UserId,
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

func (r *PendingTotpDisablingRepository) GetUserActiveTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.PendingTotpDisabling, error) {
	const op = "repo.postgres.pendingTotpDisabling.GetUserActiveTx"

	query := `
		SELECT disabling_id, user_id,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_totp_disablings
		WHERE user_id = $1 AND status = 'pending' FOR UPDATE;`

	var totpDisabling entity.PendingTotpDisabling
	err := tx.QueryRowContext(ctx, query, userId).Scan(
		&totpDisabling.DisablingId, &totpDisabling.UserId,
		&totpDisabling.ConfirmationCode, &totpDisabling.CodeExpiresAt,
		&totpDisabling.Status, &totpDisabling.FailedAttempts, &totpDisabling.ResendCount,
		&totpDisabling.LastAttemptAt, &totpDisabling.LastResendAt,
		&totpDisabling.CreatedAt, &totpDisabling.ExpiresAt, &totpDisabling.ConfirmedAt,
		&totpDisabling.CancelledAt, &totpDisabling.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrPendingNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &totpDisabling, nil
}

func (r *PendingTotpDisablingRepository) Update(ctx context.Context, totpDisabling *entity.PendingTotpDisabling) error {
	const op = "repo.postgres.pendingTotpDisabling.Update"

	if err := r.update(ctx, r.db, totpDisabling); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingTotpDisablingRepository) UpdateTx(ctx context.Context, tx *sql.Tx, totpDisabling *entity.PendingTotpDisabling) error {
	const op = "repo.postgres.pendingTotpDisabling.UpdateTx"

	if err := r.update(ctx, tx, totpDisabling); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingTotpDisablingRepository) create(ctx context.Context, q Querier, param *repo.CreateTotpDisablingParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO pending_totp_disablings
	(user_id, confirmation_code, code_expires_at,
	 status, expires_at)
		VALUES ($1, $2, $3, $4, $5) RETURNING disabling_id;`

	var disablingId int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.ConfirmationCode, param.CodeExpiresAt,
		entity.TotpDisablingStatusPending, param.ExpiresAt).Scan(&disablingId)

	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == CodeForeignKeyViolation {
				switch pgErr.Constraint {
				case "fk_pending_totp_disablings_user":
					return 0, repo.ErrUserNotFound
				}
			} else if pgErr.Code == CodeUniqueViolation {
				switch pgErr.Constraint {
				case "uq_pending_totp_disablings_for_user":
					return 0, repo.ErrUserHasActiveTotpDisabling
				}
			}
		}

		return 0, err
	}

	return disablingId, nil
}

func (r *PendingTotpDisablingRepository) getById(ctx context.Context, q Querier, query string, disablingId int64) (*entity.PendingTotpDisabling, error) {
	var totpDisabling entity.PendingTotpDisabling
	err := q.QueryRowContext(ctx, query, disablingId).Scan(
		&totpDisabling.DisablingId, &totpDisabling.UserId,
		&totpDisabling.ConfirmationCode, &totpDisabling.CodeExpiresAt,
		&totpDisabling.Status, &totpDisabling.FailedAttempts, &totpDisabling.ResendCount,
		&totpDisabling.LastAttemptAt, &totpDisabling.LastResendAt,
		&totpDisabling.CreatedAt, &totpDisabling.ExpiresAt, &totpDisabling.ConfirmedAt,
		&totpDisabling.CancelledAt, &totpDisabling.CancellationReason,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPendingNotFound
		}
		return nil, err
	}

	return &totpDisabling, nil
}

func (r *PendingTotpDisablingRepository) update(ctx context.Context, q Querier, totpDisabling *entity.PendingTotpDisabling) error {
	query := `
		UPDATE pending_totp_disablings
		SET confirmation_code = $1, code_expires_at = $2,
		    status = $3, failed_attempts = $4, resend_count = $5,
		    last_attempt_at = $6, last_resend_at = $7,
		    confirmed_at = $8, cancelled_at = $9,
		    cancellation_reason = $10
		WHERE disabling_id = $11 AND status NOT IN ('confirmed', 'cancelled');`

	res, err := q.ExecContext(ctx, query,
		totpDisabling.ConfirmationCode, totpDisabling.CodeExpiresAt,
		totpDisabling.Status, totpDisabling.FailedAttempts, totpDisabling.ResendCount,
		totpDisabling.LastAttemptAt, totpDisabling.LastResendAt,
		totpDisabling.ConfirmedAt, totpDisabling.CancelledAt,
		totpDisabling.CancellationReason,
		totpDisabling.DisablingId)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return r.handleUpdateError(ctx, q, totpDisabling.DisablingId)
	}

	return nil
}

func (r *PendingTotpDisablingRepository) handleUpdateError(ctx context.Context, q Querier, disablingId int64) error {
	query := `SELECT status FROM pending_totp_disablings WHERE disabling_id = $1;`

	var status entity.TotpDisablingStatus
	err := q.QueryRowContext(ctx, query, disablingId).Scan(&status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrPendingNotFound
		}
		return err
	}

	if status == entity.TotpDisablingStatusConfirmed {
		return repo.ErrPendingConfirmed
	}
	if status == entity.TotpDisablingStatusCancelled {
		return repo.ErrPendingCancelled
	}

	return fmt.Errorf("unexpected error: unexpected pending status: %s", status)
}
