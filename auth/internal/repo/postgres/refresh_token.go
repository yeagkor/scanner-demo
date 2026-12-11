package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		db: db,
	}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, param *repo.CreateRefreshTokenParam) (int64, error) {
	const op = "repo.postgres.token.Create"

	tokenId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return tokenId, nil
}

func (r *RefreshTokenRepository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateRefreshTokenParam) (int64, error) {
	const op = "repo.postgres.token.CreateTx"

	tokenId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return tokenId, nil
}

func (r *RefreshTokenRepository) GetById(ctx context.Context, tokenId int64) (*entity.RefreshToken, error) {
	const op = "repo.postgres.token.GetById"

	query := `
		SELECT token_id, session_id, user_id,
		expires_at, revoked_at, revoked_reason, created_at
		FROM refresh_tokens WHERE token_id = $1`

	token, err := r.getById(ctx, r.db, query, tokenId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return token, nil
}

func (r *RefreshTokenRepository) GetByIdTx(ctx context.Context, tx *sql.Tx, tokenId int64) (*entity.RefreshToken, error) {
	const op = "repo.postgres.token.GetByIdTx"

	query := `
		SELECT token_id, session_id, user_id,
		expires_at, revoked_at, revoked_reason, created_at
		FROM refresh_tokens WHERE token_id = $1 FOR UPDATE`

	token, err := r.getById(ctx, tx, query, tokenId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return token, nil
}

func (r *RefreshTokenRepository) RevokeByIdTx(ctx context.Context, tx *sql.Tx, tokenId int64, reason entity.RevokedReason) error {
	const op = "repo.postgres.token.RevokeByIdTx"

	query := `
		UPDATE refresh_tokens SET
		revoked_at = now(), revoked_reason = $1
		WHERE token_id = $2 AND revoked_at IS NULL`

	res, err := tx.ExecContext(ctx, query, reason, tokenId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repo.ErrTokenNotFound)
	}

	return nil
}

func (r *RefreshTokenRepository) RevokeBySessionIdTx(ctx context.Context, tx *sql.Tx, sessionId int64, reason entity.RevokedReason) error {
	const op = "repo.postgres.token.RevokeBySessionIdTx"

	query := `
		UPDATE refresh_tokens SET
		revoked_at = now(), revoked_reason = $1
		WHERE session_id = $2 AND revoked_at IS NULL`

	_, err := tx.ExecContext(ctx, query, reason, sessionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *RefreshTokenRepository) RevokeBySessionIdsTx(ctx context.Context, tx *sql.Tx, sessionIds []int64, reason entity.RevokedReason) error {
	const op = "repo.postgres.token.RevokeBySessionIdsTx"

	if len(sessionIds) == 0 {
		return nil
	}

	query := `
		UPDATE refresh_tokens SET
		revoked_at = now(), revoked_reason = $1
		WHERE session_id = ANY($2) AND revoked_at IS NULL`

	_, err := tx.ExecContext(ctx, query, reason, pq.Array(sessionIds))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *RefreshTokenRepository) RevokeByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64, reason entity.RevokedReason) error {
	const op = "repo.postgres.token.RevokeByUserIdTx"

	query := `
		UPDATE refresh_tokens SET
		revoked_at = now(), revoked_reason = $1
		WHERE user_id = $2 AND revoked_at IS NULL`

	_, err := tx.ExecContext(ctx, query, reason, userId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *RefreshTokenRepository) SetRevoked(ctx context.Context) ([]int64, error) {
	const op = "repo.postgres.token.SetRevoked"

	query := `
		UPDATE refresh_tokens SET
		revoked_at = now(), revoked_reason = $1
		WHERE now() > expires_at AND revoked_at IS NULL RETURNING session_id`

	rows, err := r.db.QueryContext(ctx, query, entity.RevokedReasonExpired)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	sessionIdsMap := make(map[int64]struct{})
	for rows.Next() {
		var sessionId int64
		if err = rows.Scan(&sessionId); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		sessionIdsMap[sessionId] = struct{}{}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	sessionIds := make([]int64, 0, len(sessionIdsMap))
	for sessionId := range sessionIdsMap {
		sessionIds = append(sessionIds, sessionId)
	}

	return sessionIds, nil
}

func (r *RefreshTokenRepository) DeleteOldAndRevoked(ctx context.Context, maxAge time.Duration) (int64, error) {
	const op = "repo.postgres.token.DeleteOldAndRevoked"

	query := `
		DELETE FROM refresh_tokens
		WHERE revoked_at IS NOT NULL AND revoked_at < now() - ($1 * INTERVAL '1 second')`

	result, err := r.db.ExecContext(ctx, query, int64(maxAge.Seconds()))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return rowsAffected, nil
}

func (r *RefreshTokenRepository) create(ctx context.Context, q Querier, param *repo.CreateRefreshTokenParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO refresh_tokens (session_id, user_id, expires_at)
		VALUES ($1, $2, $3) RETURNING token_id;`

	var tokenId int64
	err := q.QueryRowContext(ctx, query, param.SessionId, param.UserId, param.ExpiresAt).Scan(&tokenId)
	if err != nil {
		return 0, err
	}

	return tokenId, nil
}

func (r *RefreshTokenRepository) getById(ctx context.Context, q Querier, query string, tokenId int64) (*entity.RefreshToken, error) {
	var token entity.RefreshToken
	err := q.QueryRowContext(ctx, query, tokenId).Scan(
		&token.TokenId, &token.SessionId, &token.UserId,
		&token.ExpiresAt, &token.RevokedAt, &token.RevokedReason, &token.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrTokenNotFound
		}
		return nil, err
	}

	return &token, nil
}
