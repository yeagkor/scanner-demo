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

type PendingRegistrationRepository struct {
	db *sql.DB
}

func NewPendingRegistrationRepository(db *sql.DB) *PendingRegistrationRepository {
	return &PendingRegistrationRepository{
		db: db,
	}
}

func (r *PendingRegistrationRepository) Create(ctx context.Context, param *repo.CreateRegistrationParam) (int64, error) {
	const op = "repo.postgres.pendingRegistration.Create"

	if param == nil {
		return 0, fmt.Errorf("%s: param is nil", op)
	}

	query := `
		INSERT INTO pending_registrations
	(referrer_id, referral_token, email, passhash, confirmation_code,
	 status, code_expires_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING registration_id;`

	var registrationId int64
	err := r.db.QueryRowContext(ctx, query,
		param.ReferrerId, param.ReferralToken, param.Email, param.Passhash, param.ConfirmationCode,
		entity.RegistrationStatusPending, param.CodeExpiresAt, param.ExpiresAt).Scan(&registrationId)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == CodeForeignKeyViolation {
				switch pqErr.Constraint {
				case "fk_pending_registrations_referrer":
					return 0, fmt.Errorf("%s: %w", op, repo.ErrReferrerNotFound)
				}
			}
		}

		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return registrationId, nil
}

func (r *PendingRegistrationRepository) GetByID(ctx context.Context, registrationId int64) (*entity.PendingRegistration, error) {
	const op = "repo.postgres.pendingRegistration.GetByID"

	query := `
		SELECT registration_id, referrer_id, referral_token, email, passhash,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_registrations WHERE registration_id = $1;`

	pending, err := r.getById(ctx, r.db, query, registrationId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pending, nil
}

func (r *PendingRegistrationRepository) GetByIDTx(ctx context.Context, tx *sql.Tx, registrationId int64) (*entity.PendingRegistration, error) {
	const op = "repo.postgres.pendingRegistration.GetByIDTx"

	query := `
		SELECT registration_id, referrer_id, referral_token, email, passhash,
		confirmation_code, code_expires_at,
		status, failed_attempts, resend_count,
		last_attempt_at, last_resend_at,
		created_at, expires_at, confirmed_at,
		cancelled_at, cancellation_reason
		FROM pending_registrations WHERE registration_id = $1
		FOR UPDATE;`

	pending, err := r.getById(ctx, tx, query, registrationId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pending, nil
}

func (r *PendingRegistrationRepository) Update(ctx context.Context, pendingReg *entity.PendingRegistration) error {
	const op = "repo.postgres.pendingRegistration.Update"

	if err := r.update(ctx, r.db, pendingReg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingRegistrationRepository) UpdateTx(ctx context.Context, tx *sql.Tx, pendingReg *entity.PendingRegistration) error {
	const op = "repo.postgres.pendingRegistration.UpdateTx"

	if err := r.update(ctx, tx, pendingReg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingRegistrationRepository) getById(ctx context.Context, q Querier, query string, registrationId int64) (*entity.PendingRegistration, error) {
	var pendingReg entity.PendingRegistration
	err := q.QueryRowContext(ctx, query, registrationId).Scan(
		&pendingReg.RegistrationId, &pendingReg.ReferrerId, &pendingReg.ReferralToken, &pendingReg.Email, &pendingReg.Passhash,
		&pendingReg.ConfirmationCode, &pendingReg.CodeExpiresAt,
		&pendingReg.Status, &pendingReg.FailedAttempts, &pendingReg.ResendCount,
		&pendingReg.LastAttemptAt, &pendingReg.LastResendAt,
		&pendingReg.CreatedAt, &pendingReg.ExpiresAt, &pendingReg.ConfirmedAt,
		&pendingReg.CancelledAt, &pendingReg.CancellationReason,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPendingNotFound
		}
		return nil, err
	}

	return &pendingReg, nil
}

func (r *PendingRegistrationRepository) update(ctx context.Context, q Querier, pendingReg *entity.PendingRegistration) error {
	query := `
		UPDATE pending_registrations
		SET confirmation_code = $1, code_expires_at = $2,
		    status = $3, failed_attempts = $4, resend_count = $5,
		    last_attempt_at = $6, last_resend_at = $7,
		    confirmed_at = $8, cancelled_at = $9,
		    cancellation_reason = $10
		WHERE registration_id = $11;`

	res, err := q.ExecContext(ctx, query,
		pendingReg.ConfirmationCode, pendingReg.CodeExpiresAt,
		pendingReg.Status, pendingReg.FailedAttempts, pendingReg.ResendCount,
		pendingReg.LastAttemptAt, pendingReg.LastResendAt,
		pendingReg.ConfirmedAt, pendingReg.CancelledAt,
		pendingReg.CancellationReason,
		pendingReg.RegistrationId)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrPendingNotFound
	}

	return nil
}
