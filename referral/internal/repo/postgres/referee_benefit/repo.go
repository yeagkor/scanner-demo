package refereebenefit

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

func (r *Repository) Create(ctx context.Context, param *repo.CreateRefereeBenefitParam) (int64, error) {
	const op = "repo.postgres.refereebenefit.Create"

	benefitId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return benefitId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateRefereeBenefitParam) (int64, error) {
	const op = "repo.postgres.refereebenefit.CreateTx"

	benefitId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return benefitId, nil
}

func (r *Repository) GetById(ctx context.Context, benefitId int64) (*entity.RefereeBenifit, error) {
	const op = "repo.postgres.refereebenefit.GetById"

	query := `
		SELECT benefit_id, referrer_id, created_by, updated_by,
		discount_percent, is_active, created_at, updated_at
		FROM referral_referee_benefits WHERE benefit_id = $1`

	benefit, err := r.getById(ctx, r.db, query, benefitId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return benefit, nil
}

func (r *Repository) GetByIdTx(ctx context.Context, tx *sql.Tx, benefitId int64) (*entity.RefereeBenifit, error) {
	const op = "repo.postgres.refereebenefit.GetByIdTx"

	query := `
		SELECT benefit_id, referrer_id, created_by, updated_by,
		discount_percent, is_active, created_at, updated_at
		FROM referral_referee_benefits WHERE benefit_id = $1
		FOR UPDATE`

	benefit, err := r.getById(ctx, tx, query, benefitId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return benefit, nil
}

func (r *Repository) GetByReferrerId(ctx context.Context, referrerId int64) (*entity.RefereeBenifit, error) {
	const op = "repo.postgres.refereebenefit.GetByReferrerId"

	query := `
		SELECT benefit_id, referrer_id, created_by, updated_by,
		discount_percent, is_active, created_at, updated_at
		FROM referral_referee_benefits
		WHERE referrer_id = $1`

	benefit, err := r.getById(ctx, r.db, query, referrerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return benefit, nil
}

func (r *Repository) GetActiveByReferrerId(ctx context.Context, referrerId int64) (*entity.RefereeBenifit, error) {
	const op = "repo.postgres.refereebenefit.GetActiveByReferrerId"

	query := `
		SELECT benefit_id, referrer_id, created_by, updated_by,
		discount_percent, is_active, created_at, updated_at
		FROM referral_referee_benefits
		WHERE referrer_id = $1 AND is_active = TRUE`

	benefit, err := r.getById(ctx, r.db, query, referrerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return benefit, nil
}

func (r *Repository) Update(ctx context.Context, benefit *entity.RefereeBenifit) error {
	const op = "repo.postgres.refereebenefit.Update"

	if err := r.update(ctx, r.db, benefit); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, benefit *entity.RefereeBenifit) error {
	const op = "repo.postgres.refereebenefit.UpdateTx"

	if err := r.update(ctx, tx, benefit); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param *repo.CreateRefereeBenefitParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO referral_referee_benefits (
			referrer_id, created_by, updated_by, discount_percent, is_active
		) VALUES ($1, $2, $3, $4, $5) RETURNING benefit_id;`

	var benefitId int64
	err := q.QueryRowContext(ctx, query,
		param.ReferrerId, param.CreatedBy, param.UpdatedBy,
		param.DiscountPercent, param.IsActive,
	).Scan(&benefitId)
	if err == nil {
		return benefitId, nil
	}

	return 0, r.handleCreateError(err)
}

func (r *Repository) getById(ctx context.Context, q postgres.Querier, query string, id int64) (*entity.RefereeBenifit, error) {
	var benefit entity.RefereeBenifit

	err := q.QueryRowContext(ctx, query, id).Scan(
		&benefit.BenifitId, &benefit.ReferrerId, &benefit.CreatedBy, &benefit.UpdatedBy,
		&benefit.DiscountPercent, &benefit.IsActive, &benefit.CreatedAt, &benefit.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrBenefitNotFound
		}
		return nil, err
	}

	return &benefit, nil
}

func (r *Repository) update(ctx context.Context, q postgres.Querier, benefit *entity.RefereeBenifit) error {
	if benefit == nil {
		return errors.New("benefit is nil")
	}

	query := `
		UPDATE referral_referee_benefits SET
		discount_percent = $1, is_active = $2, updated_by = $3, updated_at = now()
		WHERE benefit_id = $4`

	res, err := q.ExecContext(ctx, query,
		benefit.DiscountPercent, benefit.IsActive, benefit.UpdatedBy, benefit.BenifitId,
	)
	if err != nil {
		return r.handleUpdateError(err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrBenefitNotFound
	}

	return nil
}

func (r *Repository) handleCreateError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		if pqErr.Code == postgres.CodeForeignKeyViolation {
			switch pqErr.Constraint {
			case "fk_referral_referee_benefits_referrer":
				return repo.ErrReferrerNotFound
			case "fk_referral_referee_benefits_created_by":
				return repo.ErrCreatedByNotFound
			case "fk_referral_referee_benefits_updated_by":
				return repo.ErrUpdatedByNotFound
			}
		} else if pqErr.Code == postgres.CodeUniqueViolation {
			switch pqErr.Constraint {
			case "uq_referral_referee_benefits_referrer":
				return repo.ErrBenefitAlreadyExists
			}
		}
	}

	return err
}

func (r *Repository) handleUpdateError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		if pqErr.Code == postgres.CodeForeignKeyViolation {
			switch pqErr.Constraint {
			case "fk_referral_referee_benefits_updated_by":
				return repo.ErrUpdatedByNotFound
			}
		} else if pqErr.Code == postgres.CodeUniqueViolation {
			switch pqErr.Constraint {
			case "uq_referral_referee_benefits_referrer":
				return repo.ErrBenefitAlreadyExists
			}
		}
	}

	return err
}
