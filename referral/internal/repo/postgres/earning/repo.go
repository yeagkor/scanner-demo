package earning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/repo/postgres"
	"github.com/yeagkor/scanner-demo/referral/internal/service/earning"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, param *repo.CreateEarningParam) (int64, error) {
	const op = "repo.postgres.earning.Create"

	earningId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return earningId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateEarningParam) (int64, error) {
	const op = "repo.postgres.earning.CreateTx"

	earningId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return earningId, nil
}

func (r *Repository) GetUserEarningsStats(ctx context.Context, userId int64) (*earning.EarningsStats, error) {
	const op = "repo.postgres.earning.GetUserEarningsStats"

	query := `
		SELECT
		COALESCE(SUM(amount_usd) FILTER (WHERE NOT balance_applied AND NOT reversed), 0) AS pending_amount_usd,
		COUNT(*) AS total_earnings,
		COALESCE(SUM(amount_usd) FILTER (
		    WHERE balance_applied AND NOT reversed
		    AND created_at >= now() - INTERVAL '30 days'), 0) AS earned_last_30days
		FROM referral_earnings
		WHERE referrer_id = $1;`

	var stats earning.EarningsStats

	err := r.db.QueryRowContext(ctx, query, userId).Scan(&stats.PendingUSD, &stats.EarningsCount, &stats.EarnedLast30Days)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &stats, nil
}

func (r *Repository) ListUserEarningsUser(ctx context.Context, userId int64, limit, offset int) ([]earning.EarningUserView, int32, error) {
	const op = "repo.postgres.earning.ListUserEarningsUser"

	query := `
		SELECT earning_id, referred_user_id, payment_amount_usd, percent,
		amount_usd, balance_applied, available_at, reversed, COUNT(*) OVER () AS total
		FROM referral_earnings WHERE referrer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		earnings []earning.EarningUserView
		total    int32
	)

	for rows.Next() {
		var e earning.EarningUserView
		err := rows.Scan(&e.EarningId, &e.ReferredUserId, &e.PaymentAmountUSD, &e.Percent,
			&e.AmountUSD, &e.BalanceApplied, &e.AvailableAt, &e.Reversed, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		earnings = append(earnings, e)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return earnings, total, nil
}

func (r *Repository) ListUserEarningsAdmin(ctx context.Context, userId int64, limit, offset int) ([]earning.EarningAdminView, int32, error) {
	const op = "repo.postgres.earning.ListUserEarningsAdmin"

	query := `
		SELECT earning_id, referrer_id, referred_user_id, payment_id,
		payment_amount_usd, percent, amount_usd, balance_applied,
		created_at, updated_at, available_at, reversed, reversed_at, COUNT(*) OVER () AS total
		FROM referral_earnings WHERE referrer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		earnings []earning.EarningAdminView
		total    int32
	)

	for rows.Next() {
		var e earning.EarningAdminView
		err := rows.Scan(&e.EarningId, &e.ReferrerId, &e.ReferredUserId, &e.PaymentId,
			&e.PaymentAmountUSD, &e.Percent, &e.AmountUSD, &e.BalanceApplied,
			&e.CreatedAt, &e.UpdatedAt, &e.AvailableAt, &e.Reversed, &e.ReversedAt, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		earnings = append(earnings, e)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return earnings, total, nil
}

func (r *Repository) ListReadyToApply(ctx context.Context, limit int) ([]entity.ReferralEarning, error) {
	const op = "repo.postgres.earning.ListReadyToApply"

	query := `
		SELECT earning_id, referrer_id, referred_user_id, payment_id,
		payment_amount_usd, percent, amount_usd, balance_applied,
		created_at, updated_at, available_at, reversed, reversed_at
		FROM referral_earnings
		WHERE NOT balance_applied AND NOT reversed AND available_at <= now()
		ORDER BY available_at LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var earnings []entity.ReferralEarning

	for rows.Next() {
		var e entity.ReferralEarning
		err := rows.Scan(&e.EarningId, &e.ReferrerId, &e.ReferredUserId, &e.PaymentId,
			&e.PaymentAmountUSD, &e.Percent, &e.AmountUSD, &e.BalanceApplied,
			&e.CreatedAt, &e.UpdatedAt, &e.AvailableAt, &e.Reversed, &e.ReversedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		earnings = append(earnings, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return earnings, nil
}

func (r *Repository) Update(ctx context.Context, earning *entity.ReferralEarning) error {
	const op = "repo.postgres.earning.Update"

	if err := r.update(ctx, r.db, earning); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, earning *entity.ReferralEarning) error {
	const op = "repo.postgres.earning.UpdateTx"

	if err := r.update(ctx, tx, earning); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) MarkAppliedTx(ctx context.Context, tx *sql.Tx, earningId int64) error {
	const op = "repo.postgres.earning.MarkAppliedTx"

	query := `
		UPDATE referral_earnings SET balance_applied = true, updated_at = now()
		WHERE earning_id = $1 AND NOT balance_applied;`

	res, err := tx.ExecContext(ctx, query, earningId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		exists, err := r.isExistsTx(ctx, tx, earningId)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		if !exists {
			return fmt.Errorf("%s: %w", op, repo.ErrEarningNotFound)
		}
		return fmt.Errorf("%s: %w", op, repo.ErrEarningAlreadyApplied)
	}

	return nil
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param *repo.CreateEarningParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO referral_earnings (referrer_id, referred_user_id, payment_id,
		payment_amount_usd, percent, amount_usd, available_at)
		VALUES ($1, $2, $3, $4, $5, $6, now() + make_interval(secs => $7)) RETURNING earning_id;`

	var earningId int64
	err := q.QueryRowContext(ctx, query,
		param.ReferrerId, param.ReferredUserId, param.PaymentId,
		param.PaymentAmountUSD, param.Percent, param.AmountUSD, param.AvailableAfter.Seconds()).Scan(&earningId)
	if err == nil {
		return earningId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_referral_earnings_referrer":
				return 0, repo.ErrReferrerNotFound
			case "fk_referral_earnings_referred":
				return 0, repo.ErrReferredUserNotFound
			case "fk_referral_earnings_payment":
				return 0, repo.ErrPaymentNotFound
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			switch pgErr.Constraint {
			case "uq_referral_earnings_payment":
				return 0, repo.ErrEarningAlreadyExists
			}
		}
	}

	return 0, err
}

func (r *Repository) update(ctx context.Context, q postgres.Querier, earning *entity.ReferralEarning) error {
	query := `
		UPDATE referral_earnings SET
		balance_applied = $1, updated_at = now(), reversed = $2, reversed_at = $3
		WHERE earning_id = $4`

	res, err := q.ExecContext(ctx, query,
		earning.BalanceApplied, earning.Reversed, earning.ReversedAt, earning.EarningId)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrEarningNotFound
	}

	return nil
}

func (r *Repository) isExistsTx(ctx context.Context, tx *sql.Tx, earningId int64) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM referral_earnings WHERE earning_id = $1)`

	var exists bool
	err := tx.QueryRowContext(ctx, query, earningId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
