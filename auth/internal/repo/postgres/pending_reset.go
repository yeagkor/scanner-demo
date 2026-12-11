package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
)

type PendingResetRepository struct {
	db *sql.DB
}

func NewPendingResetRepository(db *sql.DB) *PendingResetRepository {
	return &PendingResetRepository{
		db: db,
	}
}

func (r *PendingResetRepository) Create(ctx context.Context, param *repo.CreateResetParam) (int64, error) {
	const op = "repo.postgres.pendingReset.Create"

	pendingId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return pendingId, nil
}

func (r *PendingResetRepository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateResetParam) (int64, error) {
	const op = "repo.postgres.pendingReset.CreateTx"

	pendingId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return pendingId, nil
}

func (r *PendingResetRepository) GetByTokenHash(ctx context.Context, tokenHash []byte) (*entity.PendingReset, error) {
	const op = "repo.postgres.pendingReset.GetByTokenHash"

	query := `
		SELECT reset_id, user_id, token_hash,
		status, created_at, expires_at,
		confirmed_at, cancelled_at, cancellation_reason
		FROM pending_resets WHERE token_hash = $1;`

	pending, err := r.getByTokenHash(ctx, r.db, query, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pending, nil
}

func (r *PendingResetRepository) GetByTokenHashTx(ctx context.Context, tx *sql.Tx, tokenHash []byte) (*entity.PendingReset, error) {
	const op = "repo.postgres.pendingReset.GetByTokenHashTx"

	query := `
		SELECT reset_id, user_id, token_hash,
		status, created_at, expires_at,
		confirmed_at, cancelled_at, cancellation_reason
		FROM pending_resets WHERE token_hash = $1
		FOR UPDATE;`

	pending, err := r.getByTokenHash(ctx, tx, query, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pending, nil
}

func (r *PendingResetRepository) Update(ctx context.Context, pendingRes *entity.PendingReset) error {
	const op = "repo.postgres.pendingReset.Update"

	query := `
		UPDATE pending_resets
		SET status = $1, confirmed_at = $2,
		    cancelled_at = $3, cancellation_reason = $4
		WHERE reset_id = $5;`

	res, err := r.db.ExecContext(ctx, query,
		pendingRes.Status, pendingRes.ConfirmedAt,
		pendingRes.CancelledAt, pendingRes.CancellationReason,
		pendingRes.ResetId)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repo.ErrPendingNotFound)
	}

	return nil
}

func (r *PendingResetRepository) UpdateTx(ctx context.Context, tx *sql.Tx, pendingRes *entity.PendingReset) error {
	const op = "repo.postgres.pendingReset.UpdateTx"

	query := `
		UPDATE pending_resets
		SET status = $1, confirmed_at = $2,
		    cancelled_at = $3, cancellation_reason = $4
		WHERE reset_id = $5;`

	res, err := tx.ExecContext(ctx, query,
		pendingRes.Status, pendingRes.ConfirmedAt,
		pendingRes.CancelledAt, pendingRes.CancellationReason,
		pendingRes.ResetId)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repo.ErrPendingNotFound)
	}

	return nil
}

func (r *PendingResetRepository) create(ctx context.Context, q Querier, param *repo.CreateResetParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO pending_resets
	(user_id, token_hash, expires_at)
		VALUES ($1, $2, $3) RETURNING reset_id;`

	var id int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.TokenHash, param.ExpiresAt).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *PendingResetRepository) getByTokenHash(ctx context.Context, q Querier, query string, tokenHash []byte) (*entity.PendingReset, error) {
	var pendingRes entity.PendingReset
	err := q.QueryRowContext(ctx, query, tokenHash).Scan(
		&pendingRes.ResetId, &pendingRes.UserId, &pendingRes.TokenHash,
		&pendingRes.Status, &pendingRes.CreatedAt, &pendingRes.ExpiresAt,
		&pendingRes.ConfirmedAt, &pendingRes.CancelledAt, &pendingRes.CancellationReason,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPendingNotFound
		}
		return nil, err
	}

	return &pendingRes, nil
}
