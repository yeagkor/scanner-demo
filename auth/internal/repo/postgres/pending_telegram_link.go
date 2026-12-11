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

type PendingTelegramLinkRepository struct {
	db *sql.DB
}

func NewPendingTelegramLinkRepository(db *sql.DB) *PendingTelegramLinkRepository {
	return &PendingTelegramLinkRepository{db: db}
}

func (r *PendingTelegramLinkRepository) Create(ctx context.Context, param *repo.CreateTelegramLinkParam) (int64, error) {
	const op = "repo.postgres.telegramlink.Create"

	linkId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return linkId, nil
}

func (r *PendingTelegramLinkRepository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateTelegramLinkParam) (int64, error) {
	const op = "repo.postgres.telegramlink.CreateTx"

	linkId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return linkId, nil
}

func (r *PendingTelegramLinkRepository) GetById(ctx context.Context, linkId int64) (*entity.PendingTelegramLink, error) {
	const op = "repo.postgres.telegramlink.GetById"

	query := `
		SELECT link_id, user_id, token_hash, status,
		created_at, expires_at, confirmed_at, cancelled_at
		FROM pending_telegram_links WHERE link_id = $1`

	link, err := r.getById(ctx, r.db, query, linkId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return link, nil
}

func (r *PendingTelegramLinkRepository) GetByIdTx(ctx context.Context, tx *sql.Tx, linkId int64) (*entity.PendingTelegramLink, error) {
	const op = "repo.postgres.telegramlink.GetByIdTx"

	query := `
		SELECT link_id, user_id, token_hash, status,
		created_at, expires_at, confirmed_at, cancelled_at
		FROM pending_telegram_links WHERE link_id = $1 FOR UPDATE`

	link, err := r.getById(ctx, tx, query, linkId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return link, nil
}

func (r *PendingTelegramLinkRepository) GetUserPendingTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.PendingTelegramLink, error) {
	const op = "repo.postgres.telegramlink.GetUserPendingTx"

	query := `
		SELECT link_id, user_id, token_hash, status,
		created_at, expires_at, confirmed_at, cancelled_at
		FROM pending_telegram_links
		WHERE user_id = $1 AND status = 'pending' LIMIT 1 FOR UPDATE`

	var link entity.PendingTelegramLink
	err := tx.QueryRowContext(ctx, query, userId).Scan(
		&link.LinkId, &link.UserId, &link.TokenHash, &link.Status,
		&link.CreatedAt, &link.ExpiresAt, &link.ConfirmedAt, &link.CancelledAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrTelegramLinkNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &link, nil
}

func (r *PendingTelegramLinkRepository) GetByTokenHashTx(ctx context.Context, tx *sql.Tx, tokenHash []byte) (*entity.PendingTelegramLink, error) {
	const op = "repo.postgres.telegramlink.GetByTokenHashTx"

	query := `
		SELECT link_id, user_id, token_hash, status,
		created_at, expires_at, confirmed_at, cancelled_at
		FROM pending_telegram_links
		WHERE token_hash = $1 LIMIT 1 FOR UPDATE`

	var link entity.PendingTelegramLink
	err := tx.QueryRowContext(ctx, query, tokenHash).Scan(
		&link.LinkId, &link.UserId, &link.TokenHash, &link.Status,
		&link.CreatedAt, &link.ExpiresAt, &link.ConfirmedAt, &link.CancelledAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrTelegramLinkNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &link, nil
}

func (r *PendingTelegramLinkRepository) Update(ctx context.Context, link *entity.PendingTelegramLink) error {
	const op = "repo.postgres.telegramlink.Update"

	if err := r.update(ctx, r.db, link); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingTelegramLinkRepository) UpdateTx(ctx context.Context, tx *sql.Tx, link *entity.PendingTelegramLink) error {
	const op = "repo.postgres.telegramlink.UpdateTx"

	if err := r.update(ctx, tx, link); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *PendingTelegramLinkRepository) create(ctx context.Context, q Querier, param *repo.CreateTelegramLinkParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO pending_telegram_links (user_id, token_hash, status, expires_at)
		VALUES ($1, $2, $3, $4) RETURNING link_id;`

	var linkId int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.TokenHash, entity.LinkStatusPending, param.ExpiresAt).Scan(&linkId)
	if err == nil {
		return linkId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_pending_telegram_links_user":
				return 0, repo.ErrUserNotFound
			}
		} else if pgErr.Code == CodeUniqueViolation {
			switch pgErr.Constraint {
			case "uq_pending_telegram_links_user_pending":
				return 0, repo.ErrHasActivePendingTelegramLink
			}
		}
	}

	return 0, err
}

func (r *PendingTelegramLinkRepository) getById(ctx context.Context, q Querier, query string, linkId int64) (*entity.PendingTelegramLink, error) {
	var link entity.PendingTelegramLink
	err := q.QueryRowContext(ctx, query, linkId).Scan(
		&link.LinkId, &link.UserId, &link.TokenHash, &link.Status,
		&link.CreatedAt, &link.ExpiresAt, &link.ConfirmedAt, &link.CancelledAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrTelegramLinkNotFound
		}
		return nil, err
	}

	return &link, nil
}

func (r *PendingTelegramLinkRepository) update(ctx context.Context, q Querier, link *entity.PendingTelegramLink) error {
	query := `
		UPDATE pending_telegram_links SET
		token_hash = $1, status = $2, expires_at = $3, confirmed_at = $4, cancelled_at = $5
		WHERE link_id = $6 AND status NOT IN ('confirmed', 'cancelled')`

	row, err := q.ExecContext(ctx, query, link.TokenHash, link.Status,
		link.ExpiresAt, link.ConfirmedAt, link.CancelledAt, link.LinkId)
	if err != nil {
		return err
	}

	rowsAffected, err := row.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return r.handleUpdateError(ctx, q, link.LinkId)
	}

	return nil
}

func (r *PendingTelegramLinkRepository) handleUpdateError(ctx context.Context, q Querier, linkId int64) error {
	query := `SELECT status FROM pending_telegram_links WHERE link_id = $1;`

	var status entity.LinkStatus
	err := q.QueryRowContext(ctx, query, linkId).Scan(&status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrTelegramLinkNotFound
		}
		return err
	}

	if status == entity.LinkStatusConfirmed {
		return repo.ErrPendingConfirmed
	}
	if status == entity.LinkStatusCancelled {
		return repo.ErrPendingCancelled
	}

	return fmt.Errorf("unexpected error: unexpected pending status: %s", status)
}
