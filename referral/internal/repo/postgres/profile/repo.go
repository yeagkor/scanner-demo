package profile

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

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, param *repo.CreateProfileParam) error {
	const op = "repo.postgres.profile.Create"

	if err := r.create(ctx, r.db, param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateProfileParam) error {
	const op = "repo.postgres.profile.CreateTx"

	if err := r.create(ctx, tx, param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) GetReferrerIdByToken(ctx context.Context, referralToken string) (int64, error) {
	const op = "repo.postgres.profile.GetReferrerIdByToken"

	query := `SELECT referrer_id FROM referral_profiles WHERE referral_token = $1;`

	var referrerId int64
	err := r.db.QueryRowContext(ctx, query, referralToken).Scan(&referrerId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w", op, repo.ErrProfileNotFound)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return referrerId, nil
}

func (r *Repository) UpdateReferralToken(ctx context.Context, referrerId int64, referralToken string) error {
	const op = "repo.postgres.profile.UpdateReferralToken"

	if err := r.updateReferralToken(ctx, r.db, referrerId, referralToken); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateReferralTokenTx(ctx context.Context, tx *sql.Tx, referrerId int64, referralToken string) error {
	const op = "repo.postgres.profile.UpdateReferralTokenTx"

	if err := r.updateReferralToken(ctx, tx, referrerId, referralToken); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) updateReferralToken(ctx context.Context, q postgres.Querier, referrerId int64, referralToken string) error {
	query := `
		UPDATE referral_profiles SET
		referral_token = $1, updated_at = now()
		WHERE referrer_id = $2`

	res, err := q.ExecContext(ctx, query, referralToken, referrerId)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == postgres.CodeUniqueViolation {
				switch pqErr.Constraint {
				case "uq_referral_profiles_token":
					return repo.ErrReferralTokenAlreadyExists
				}
			}
		}

		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrProfileNotFound
	}

	return nil
}

func (r *Repository) GetUserProfile(ctx context.Context, referrerId int64) (*entity.ReferralProfile, error) {
	const op = "repo.postgres.profile.GetUserProfile"

	query := `
		SELECT referrer_id, referral_token, status,
		available_usd, total_earned_usd, total_withdrawn_usd,
		created_at, updated_at
		FROM referral_profiles WHERE referrer_id = $1`

	var profile entity.ReferralProfile
	err := r.db.QueryRowContext(ctx, query, referrerId).Scan(
		&profile.ReferrerId, &profile.ReferralToken, &profile.Status,
		&profile.AvailableUSD, &profile.TotalEarnedUSD, &profile.TotalWithdrawnUSD,
		&profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrProfileNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &profile, nil
}

func (r *Repository) IncreaseBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "repo.postgres.profile.IncreaseBalanceTx"

	query := `
		UPDATE referral_profiles SET
		available_usd = available_usd + $1,
		total_earned_usd = total_earned_usd + $1
		WHERE referrer_id = $2`

	res, err := tx.ExecContext(ctx, query, amountUSD, referrerId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repo.ErrProfileNotFound)
	}

	return nil
}

func (r *Repository) RefundBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "repo.postgres.profile.RefundBalanceTx"

	query := `
		UPDATE referral_profiles SET
		available_usd = available_usd + $1
		WHERE referrer_id = $2`

	res, err := tx.ExecContext(ctx, query, amountUSD, referrerId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repo.ErrProfileNotFound)
	}

	return nil
}

func (r *Repository) DeductBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "repo.postgres.profile.DeductBalanceTx"

	query := `
		UPDATE referral_profiles SET
		available_usd = available_usd - $1
		WHERE referrer_id = $2 AND available_usd >= $1;`

	res, err := tx.ExecContext(ctx, query, amountUSD, referrerId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		exists, err := r.isExistsTx(ctx, tx, referrerId)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		if !exists {
			return fmt.Errorf("%s: %w", op, repo.ErrProfileNotFound)
		}
		return fmt.Errorf("%s: %w", op, repo.ErrNotEnoughBalance)
	}

	return nil
}

func (r *Repository) IncreaseTotalWithdrawn(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "repo.postgres.profile.IncreaseTotalWithdrawn"

	query := `
		UPDATE referral_profiles SET
		total_withdrawn_usd = total_withdrawn_usd + $1
		WHERE referrer_id = $2`

	res, err := tx.ExecContext(ctx, query, amountUSD, referrerId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repo.ErrProfileNotFound)
	}

	return nil
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param *repo.CreateProfileParam) error {
	if param == nil {
		return errors.New("param is nil")
	}

	query := `
		INSERT INTO referral_profiles (referrer_id, referral_token, status)
		VALUES ($1, $2, $3)`

	_, err := q.ExecContext(ctx, query, param.ReferrerId, param.ReferralToken, entity.ProfileStatusActive)
	if err == nil {
		return nil
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		if pqErr.Code == postgres.CodeForeignKeyViolation {
			switch pqErr.Constraint {
			case "fk_referral_profiles_referrer":
				return repo.ErrUserNotFound
			}
		} else if pqErr.Code == postgres.CodeUniqueViolation {
			switch pqErr.Constraint {
			case "referral_profiles_pkey":
				return repo.ErrProfileAlreadyExists
			case "uq_referral_profiles_token":
				return repo.ErrReferralTokenAlreadyExists
			}
		}
	}

	return err
}

func (r *Repository) isExistsTx(ctx context.Context, tx *sql.Tx, referrerId int64) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM referral_profiles WHERE referrer_id = $1)`

	var exists bool
	err := tx.QueryRowContext(ctx, query, referrerId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
