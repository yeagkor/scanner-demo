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
	"github.com/yeagkor/scanner-demo/auth/internal/service/session"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func (r *SessionRepository) Create(ctx context.Context, param *repo.CreateSessionParam) (int64, error) {
	const op = "repo.postgres.session.Create"

	sessionId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return sessionId, nil
}

func (r *SessionRepository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateSessionParam) (int64, error) {
	const op = "repo.postgres.session.CreateTx"

	sessionId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return sessionId, nil
}

func (r *SessionRepository) GetByID(ctx context.Context, sessionId int64) (*entity.Session, error) {
	const op = "repo.postgres.session.GetByID"

	query := `
		SELECT session_id, user_id, created_ip, last_ip, browser, os,
		revoked_at, revoked_reason, created_at, updated_at
		FROM sessions WHERE session_id = $1;`

	ses, err := r.getById(ctx, r.db, query, sessionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return ses, nil
}

func (r *SessionRepository) GetByIDTx(ctx context.Context, tx *sql.Tx, sessionId int64) (*entity.Session, error) {
	const op = "repo.postgres.session.GetByIDTx"

	query := `
		SELECT session_id, user_id, created_ip, last_ip, browser, os,
		revoked_at, revoked_reason, created_at, updated_at
		FROM sessions WHERE session_id = $1 FOR UPDATE;`

	ses, err := r.getById(ctx, tx, query, sessionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return ses, nil
}

func (r *SessionRepository) GetUserActiveSessions(ctx context.Context, userId int64) ([]session.ActiveSessionView, error) {
	const op = "repo.postgres.session.GetUserActiveSessions"

	query := `
		SELECT s.session_id, s.user_id, s.created_ip, s.last_ip,
		       s.browser, s.os, s.created_at, s.updated_at
		FROM sessions s WHERE s.user_id = $1 AND s.revoked_at IS NULL
		AND EXISTS (
			SELECT 1
			FROM refresh_tokens rt
			WHERE rt.session_id = s.session_id
			AND rt.revoked_at IS NULL
			AND rt.expires_at > now()
		  )
		ORDER BY s.created_at DESC;`

	rows, err := r.db.QueryContext(ctx, query, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	defer rows.Close()

	var sessions []session.ActiveSessionView

	for rows.Next() {
		var ses session.ActiveSessionView
		err := rows.Scan(&ses.SessionId, &ses.UserId, &ses.CreatedIp, &ses.LastIp,
			&ses.Browser, &ses.Os, &ses.CreatedAt, &ses.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		sessions = append(sessions, ses)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sessions, nil
}

func (r *SessionRepository) CountActiveByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64) (int, error) {
	const op = "repo.postgres.session.CountActiveByUserIdTx"

	query := `
        SELECT COUNT(*) FROM sessions s
        WHERE s.user_id = $1 AND s.revoked_at IS NULL
		AND EXISTS (
			SELECT 1 FROM refresh_tokens rt
			WHERE rt.session_id = s.session_id
			AND rt.revoked_at IS NULL
			AND rt.expires_at > now());`

	var count int
	if err := tx.QueryRowContext(ctx, query, userId).Scan(&count); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (r *SessionRepository) RevokeByID(ctx context.Context, sessionId int64, reason entity.RevokedReason) error {
	const op = "repo.postgres.session.RevokeByID"

	if err := r.revokeById(ctx, r.db, sessionId, reason); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *SessionRepository) RevokeByIDTx(ctx context.Context, tx *sql.Tx, sessionId int64, reason entity.RevokedReason) error {
	const op = "repo.postgres.session.RevokeByIDTx"

	if err := r.revokeById(ctx, tx, sessionId, reason); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *SessionRepository) RevokeByUserID(ctx context.Context, userId int64, reason entity.RevokedReason) ([]int64, error) {
	const op = "repo.postgres.session.RevokeByUserID"

	ids, err := r.revokeByUserId(ctx, r.db, userId, reason)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return ids, nil
}

func (r *SessionRepository) RevokeByUserIDTx(ctx context.Context, tx *sql.Tx, userId int64, reason entity.RevokedReason) ([]int64, error) {
	const op = "repo.postgres.session.RevokeByUserIDTx"

	ids, err := r.revokeByUserId(ctx, tx, userId, reason)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return ids, nil
}

func (r *SessionRepository) RevokeByUserIdWithoutTx(ctx context.Context, tx *sql.Tx, userId, sessionId int64, reason entity.RevokedReason) ([]int64, error) {
	const op = "repo.postgres.session.RevokeByUserIdWithoutTx"

	query := `
		UPDATE sessions SET
		revoked_at = now(), revoked_reason = $1, updated_at = now()
		WHERE user_id = $2 AND revoked_at IS NULL AND session_id != $3 RETURNING session_id;`

	rows, err := tx.QueryContext(ctx, query, reason, userId, sessionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return ids, nil
}

func (r *SessionRepository) RevokeOldestSessionsByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64, limit int, reason entity.RevokedReason) ([]int64, error) {
	const op = "repo.postgres.session.RevokeOldestActiveByUserIdTx"

	query := `
        WITH oldest AS (
            SELECT s.session_id
            FROM sessions s
            INNER JOIN refresh_tokens rt ON s.session_id = rt.session_id
            WHERE s.user_id = $1 AND s.revoked_at IS NULL
            AND rt.revoked_at IS NULL AND rt.expires_at > now()
            ORDER BY s.created_at ASC LIMIT $2
            FOR UPDATE SKIP LOCKED)
        UPDATE sessions s SET
        revoked_at = now(), revoked_reason = $3, updated_at = now()
        FROM oldest
        WHERE s.session_id = oldest.session_id RETURNING oldest.session_id;`

	rows, err := tx.QueryContext(ctx, query, userId, limit, reason)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return ids, nil
}

func (r *SessionRepository) UpdateTx(ctx context.Context, tx *sql.Tx, session *entity.Session) error {
	const op = "repo.postgres.session.UpdateLastIp"

	query := `
		UPDATE sessions SET
		last_ip = $1, browser = $2, os = $3, revoked_at = $4, revoked_reason = $5, updated_at = now()
		WHERE session_id = $6;`

	res, err := tx.ExecContext(ctx, query,
		session.LastIp, session.Browser, session.Os, session.RevokedAt, session.RevokedReason, session.SessionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repo.ErrSessionNotFound)
	}

	return nil
}

func (r *SessionRepository) SetRevoked(ctx context.Context, sessionIds []int64) (int64, error) {
	const op = "repo.postgres.session.SetRevoked"

	query := `
		UPDATE sessions SET
		revoked_at = now(), revoked_reason = $1
		WHERE session_id = ANY($2) AND revoked_at IS NULL`

	result, err := r.db.ExecContext(ctx, query, entity.RevokedReasonExpired, pq.Array(sessionIds))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return rowsAffected, nil
}

func (r *SessionRepository) DeleteOldAndRevoked(ctx context.Context, maxAge time.Duration) (int64, error) {
	const op = "repo.postgres.session.DeleteOldAndRevoked"

	query := `
		DELETE FROM sessions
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

func (r *SessionRepository) create(ctx context.Context, q Querier, param *repo.CreateSessionParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO sessions(user_id, created_ip, last_ip, browser, os)
		VALUES ($1, $2, $3, $4, $5) RETURNING session_id;`

	var sessionId int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.ClientIp, param.ClientIp, param.Browser, param.Os).Scan(&sessionId)
	if err != nil {
		return 0, err
	}

	return sessionId, nil
}

func (r *SessionRepository) getById(ctx context.Context, q Querier, query string, sessionId int64) (*entity.Session, error) {
	var ses entity.Session
	err := q.QueryRowContext(ctx, query, sessionId).Scan(
		&ses.SessionId, &ses.UserId, &ses.CreatedIp, &ses.LastIp, &ses.Browser, &ses.Os,
		&ses.RevokedAt, &ses.RevokedReason, &ses.CreatedAt, &ses.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrSessionNotFound
		}
		return nil, err
	}

	return &ses, nil
}

func (r *SessionRepository) revokeById(ctx context.Context, q Querier, sessionId int64, reason entity.RevokedReason) error {
	query := `
		UPDATE sessions SET
		revoked_at = now(), revoked_reason = $1, updated_at = now()
		WHERE session_id = $2 AND revoked_at IS NULL;`

	res, err := q.ExecContext(ctx, query, reason, sessionId)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrSessionNotFound
	}

	return nil
}

func (r *SessionRepository) revokeByUserId(ctx context.Context, q Querier, userId int64, reason entity.RevokedReason) ([]int64, error) {
	query := `
		UPDATE sessions SET
		revoked_at = now(), revoked_reason = $1, updated_at = now()
		WHERE user_id = $2 AND revoked_at IS NULL RETURNING session_id;`

	rows, err := q.QueryContext(ctx, query, reason, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}
