package refereeclaim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/repo/postgres"
)

type rowScanner interface {
	Scan(dest ...any) error
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, param *repo.CreateRefereeClaimParam) (int64, error) {
	const op = "repo.postgres.refereeclaim.Create"

	claimId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return claimId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateRefereeClaimParam) (int64, error) {
	const op = "repo.postgres.refereeclaim.CreateTx"

	claimId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return claimId, nil
}

func (r *Repository) GetById(ctx context.Context, claimId int64) (*entity.RefereeClaims, error) {
	const op = "repo.postgres.refereeclaim.GetById"

	query := `
		SELECT claim_id, referred_user_id, referrer_id, consumed_payment_id,
		referral_token, discount_percent, status, created_at, updated_at, consumed_at
		FROM referral_referee_claims WHERE claim_id = $1`

	claim, err := r.get(ctx, r.db, query, claimId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claim, nil
}

func (r *Repository) GetByIdTx(ctx context.Context, tx *sql.Tx, claimId int64) (*entity.RefereeClaims, error) {
	const op = "repo.postgres.refereeclaim.GetByIdTx"

	query := `
		SELECT claim_id, referred_user_id, referrer_id, consumed_payment_id,
		referral_token, discount_percent, status, created_at, updated_at, consumed_at
		FROM referral_referee_claims WHERE claim_id = $1
		FOR UPDATE`

	claim, err := r.get(ctx, tx, query, claimId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claim, nil
}

func (r *Repository) GetAllocatedByReferredUserId(ctx context.Context, referredUserId int64) (*entity.RefereeClaims, error) {
	const op = "repo.postgres.refereeclaim.GetAllocatedByReferredUserId"

	query := `
		SELECT claim_id, referred_user_id, referrer_id, consumed_payment_id,
		referral_token, discount_percent, status, created_at, updated_at, consumed_at
		FROM referral_referee_claims
		WHERE referred_user_id = $1 AND status = $2`

	claim, err := r.getByReferredUserId(ctx, r.db, query, referredUserId, entity.ClaimsStatusAllocated)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claim, nil
}

func (r *Repository) GetAllocatedByReferredUserIdTx(ctx context.Context, tx *sql.Tx, referredUserId int64) (*entity.RefereeClaims, error) {
	const op = "repo.postgres.refereeclaim.GetAllocatedByReferredUserIdTx"

	query := `
		SELECT claim_id, referred_user_id, referrer_id, consumed_payment_id,
		referral_token, discount_percent, status, created_at, updated_at, consumed_at
		FROM referral_referee_claims
		WHERE referred_user_id = $1 AND status = $2
		FOR UPDATE`

	claim, err := r.getByReferredUserId(ctx, tx, query, referredUserId, entity.ClaimsStatusAllocated)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claim, nil
}

func (r *Repository) GetByReferredUserId(ctx context.Context, referredUserId int64) (*entity.RefereeClaims, error) {
	const op = "repo.postgres.refereeclaim.GetByReferredUserId"

	query := `
		SELECT claim_id, referred_user_id, referrer_id, consumed_payment_id,
		referral_token, discount_percent, status, created_at, updated_at, consumed_at
		FROM referral_referee_claims
		WHERE referred_user_id = $1`

	claim, err := r.getByReferredUserIdOnly(ctx, r.db, query, referredUserId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claim, nil
}

func (r *Repository) GetByReferredUserIdTx(ctx context.Context, tx *sql.Tx, referredUserId int64) (*entity.RefereeClaims, error) {
	const op = "repo.postgres.refereeclaim.GetByReferredUserIdTx"

	query := `
		SELECT claim_id, referred_user_id, referrer_id, consumed_payment_id,
		referral_token, discount_percent, status, created_at, updated_at, consumed_at
		FROM referral_referee_claims
		WHERE referred_user_id = $1
		FOR UPDATE`

	claim, err := r.getByReferredUserIdOnly(ctx, tx, query, referredUserId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claim, nil
}

func (r *Repository) ListByReferrerId(ctx context.Context, referrerId int64, limit, offset int) ([]entity.RefereeClaims, int32, error) {
	const op = "repo.postgres.refereeclaim.ListByReferrerId"

	query := `
		SELECT claim_id, referred_user_id, referrer_id, consumed_payment_id,
		referral_token, discount_percent, status, created_at, updated_at, consumed_at,
		COUNT(*) OVER () AS total
		FROM referral_referee_claims
		WHERE referrer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, referrerId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		claims []entity.RefereeClaims
		total  int32
	)

	for rows.Next() {
		claim, err := r.scan(rows, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		claims = append(claims, *claim)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return claims, total, nil
}

func (r *Repository) MarkConsumedTx(ctx context.Context, tx *sql.Tx, param *repo.MarkRefereeClaimConsumedParam) error {
	const op = "repo.postgres.refereeclaim.MarkConsumedTx"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	query := `
		UPDATE referral_referee_claims SET
		status = $1, consumed_payment_id = $2, consumed_at = now(), updated_at = now()
		WHERE claim_id = $3 AND status = $4`

	res, err := tx.ExecContext(ctx, query,
		entity.ClaimsStatusConsumed, param.PaymentId, param.ClaimId, entity.ClaimsStatusAllocated,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, r.handleMarkConsumedError(err))
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		exists, err := r.isExistsTx(ctx, tx, param.ClaimId)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		if !exists {
			return fmt.Errorf("%s: %w", op, repo.ErrClaimNotFound)
		}

		return fmt.Errorf("%s: %w", op, repo.ErrClaimNotAllocated)
	}

	return nil
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param *repo.CreateRefereeClaimParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO referral_referee_claims (
			referred_user_id, referrer_id, referral_token, discount_percent, status
		) VALUES ($1, $2, $3, $4, $5) RETURNING claim_id;`

	var claimId int64
	err := q.QueryRowContext(ctx, query,
		param.ReferredUserId, param.ReferrerId, param.ReferralToken,
		param.DiscountPercent, entity.ClaimsStatusAllocated,
	).Scan(&claimId)
	if err == nil {
		return claimId, nil
	}

	return 0, r.handleCreateError(err)
}

func (r *Repository) get(ctx context.Context, q postgres.Querier, query string, claimId int64) (*entity.RefereeClaims, error) {
	row := q.QueryRowContext(ctx, query, claimId)

	claim, err := r.scan(row, nil)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrClaimNotFound
		}
		return nil, err
	}

	return claim, nil
}

func (r *Repository) getByReferredUserIdOnly(ctx context.Context, q postgres.Querier, query string, referredUserId int64) (*entity.RefereeClaims, error) {
	row := q.QueryRowContext(ctx, query, referredUserId)

	claim, err := r.scan(row, nil)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrClaimNotFound
		}
		return nil, err
	}

	return claim, nil
}

func (r *Repository) getByReferredUserId(ctx context.Context, q postgres.Querier, query string,
	referredUserId int64, status entity.ClaimsStatus) (*entity.RefereeClaims, error) {

	row := q.QueryRowContext(ctx, query, referredUserId, status)

	claim, err := r.scan(row, nil)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrClaimNotFound
		}
		return nil, err
	}

	return claim, nil
}

func (r *Repository) scan(scanner rowScanner, total *int32) (*entity.RefereeClaims, error) {
	var claim entity.RefereeClaims

	dest := []any{
		&claim.ClaimId, &claim.ReferredUserId, &claim.ReferrerId, &claim.ComsumedPaymentId,
		&claim.ReferralToken, &claim.DiscountPercent, &claim.Status,
		&claim.CreatedAt, &claim.UpdatedAt, &claim.ConsumedAt,
	}
	if total != nil {
		dest = append(dest, total)
	}

	if err := scanner.Scan(dest...); err != nil {
		return nil, err
	}

	return &claim, nil
}

func (r *Repository) isExistsTx(ctx context.Context, tx *sql.Tx, claimId int64) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM referral_referee_claims WHERE claim_id = $1)`

	var exists bool
	err := tx.QueryRowContext(ctx, query, claimId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *Repository) handleCreateError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		if pqErr.Code == postgres.CodeForeignKeyViolation {
			switch pqErr.Constraint {
			case "fk_referral_referee_claims_referred":
				return repo.ErrReferredUserNotFound
			case "fk_referral_referee_claims_referrer":
				return repo.ErrReferrerNotFound
			}
		} else if pqErr.Code == postgres.CodeUniqueViolation {
			switch pqErr.Constraint {
			case "uq_referral_referee_claims_referred_user",
				"uq_referral_referee_claims_one_open_per_user":
				return repo.ErrClaimAlreadyExists
			}
		}
	}

	return err
}

func (r *Repository) handleMarkConsumedError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		if pqErr.Code == postgres.CodeForeignKeyViolation {
			switch pqErr.Constraint {
			case "fk_referral_referee_claims_payment":
				return repo.ErrPaymentNotFound
			}
		} else if pqErr.Code == postgres.CodeUniqueViolation {
			switch pqErr.Constraint {
			case "uq_referral_referee_claims_consumed_payment":
				return repo.ErrClaimAlreadyExists
			}
		} else if pqErr.Code == postgres.CodeCheckViolation {
			switch pqErr.Constraint {
			case "chk_referral_referee_claims_consumed":
				return repo.ErrClaimNotAllocated
			}
		}
	}

	return err
}
