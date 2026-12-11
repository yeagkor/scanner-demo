package planpricing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo/postgres"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, param repo.CreatePlanPricingParam) (int64, error) {
	const op = "repo.postgres.planpricing.Create"

	subscriptionId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptionId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreatePlanPricingParam) (int64, error) {
	const op = "repo.postgres.planpricing.CreateTx"

	subscriptionId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptionId, nil
}

func (r *Repository) GetById(ctx context.Context, pricingId int64) (*entity.PlanPricing, error) {
	const op = "repo.postgres.planpricing.GetById"

	query := `
		SELECT pricing_id, plan_id, created_by, updated_by,
		type, duration_days, price_usd, original_price_usd,
		monthly_price_usd, original_monthly_price_usd,
		discount_percent, discount_amount_usd, is_discounted, is_active,
		created_at, updated_at
		FROM plan_pricing WHERE pricing_id = $1;`

	subscription, err := r.getById(ctx, r.db, query, pricingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subscription, nil
}

func (r *Repository) GetByIdTx(ctx context.Context, tx *sql.Tx, pricingId int64) (*entity.PlanPricing, error) {
	const op = "repo.postgres.planpricing.GetByIdTx"

	query := `
		SELECT pricing_id, plan_id, created_by, updated_by,
		type, duration_days, price_usd, original_price_usd,
		monthly_price_usd, original_monthly_price_usd,
		discount_percent, discount_amount_usd, is_discounted, is_active,
		created_at, updated_at
		FROM plan_pricing WHERE pricing_id = $1 FOR UPDATE;`

	subscription, err := r.getById(ctx, tx, query, pricingId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subscription, nil
}

func (r *Repository) GetByType(ctx context.Context, pricingType entity.PricingType) (*entity.PlanPricing, error) {
	const op = "repo.postgres.planpricing.GetByType"

	query := `
		SELECT pricing_id, plan_id, created_by, updated_by,
		type, duration_days, price_usd, original_price_usd,
		monthly_price_usd, original_monthly_price_usd,
		discount_percent, discount_amount_usd, is_discounted, is_active,
		created_at, updated_at
		FROM plan_pricing WHERE type = $1 LIMIT 1;`

	var planPricing entity.PlanPricing
	err := r.db.QueryRowContext(ctx, query, pricingType).Scan(
		&planPricing.PricingId, &planPricing.PlanId, &planPricing.CreatedBy, &planPricing.UpdatedBy,
		&planPricing.Type, &planPricing.DurationDays, &planPricing.PriceUSD, &planPricing.OriginalPriceUSD,
		&planPricing.MonthlyPriceUSD, &planPricing.OriginalMonthlyPriceUSD,
		&planPricing.DiscountPercent, &planPricing.DiscountAmountUSD, &planPricing.IsDiscounted, &planPricing.IsActive,
		&planPricing.CreatedAt, &planPricing.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrPricingNotFound)
		}
		return nil, err
	}

	return &planPricing, nil
}

func (r *Repository) GetAll(ctx context.Context) ([]entity.PlanPricing, error) {
	const op = "repo.postgres.planpricing.GetAll"

	query := `
		SELECT pricing_id, plan_id, created_by, updated_by,
		type, duration_days, price_usd, original_price_usd,
		monthly_price_usd, original_monthly_price_usd,
		discount_percent, discount_amount_usd, is_discounted,
		is_active, created_at, updated_at
		FROM plan_pricing ORDER BY plan_id, duration_days`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var pricings []entity.PlanPricing
	for rows.Next() {
		var pricing entity.PlanPricing

		err := rows.Scan(&pricing.PricingId, &pricing.PlanId, &pricing.CreatedBy, &pricing.UpdatedBy,
			&pricing.Type, &pricing.DurationDays, &pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted,
			&pricing.IsActive, &pricing.CreatedAt, &pricing.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		pricings = append(pricings, pricing)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pricings, nil
}

func (r *Repository) Update(ctx context.Context, pricing *entity.PlanPricing) error {
	const op = "repo.postgres.planpricing.Update"

	if err := r.update(ctx, r.db, pricing); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, pricing *entity.PlanPricing) error {
	const op = "repo.postgres.planpricing.UpdateTx"

	if err := r.update(ctx, tx, pricing); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, pricingId int64) error {
	const op = "repo.postgres.planpricing.Delete"

	query := `DELETE from plan_pricing WHERE pricing_id = $1;`

	res, err := r.db.ExecContext(ctx, query, pricingId)
	if err == nil {
		rowsAffected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		if rowsAffected == 0 {
			return fmt.Errorf("%s: %w", op, repo.ErrPricingNotFound)
		}

		return nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeRestrictViolation {
			switch pgErr.Constraint {
			case "fk_user_subscriptions_pricing":
				return fmt.Errorf("%s: %w", op, repo.ErrPricingHasSubscriptions)
			}
		}
	}

	return fmt.Errorf("%s: %w", op, err)
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param repo.CreatePlanPricingParam) (int64, error) {
	query := `
		INSERT INTO plan_pricing (plan_id, created_by, updated_by,
		    type, duration_days, price_usd, original_price_usd,
		    monthly_price_usd, original_monthly_price_usd,
		    discount_percent, discount_amount_usd, is_discounted, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING pricing_id;`

	var pricingId int64
	err := q.QueryRowContext(ctx, query,
		param.PlanId, param.CreatedBy, param.UpdatedBy,
		param.Type, param.DurationDays, param.PriceUSD, param.OriginalPriceUSD,
		param.MonthlyPriceUSD, param.OriginalMonthlyPriceUSD,
		param.DiscountPercent, param.DiscountAmountUSD, param.IsDiscounted, param.IsActive).
		Scan(&pricingId)

	if err == nil {
		return pricingId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_plan_pricing_plan":
				return 0, repo.ErrPlanNotFound
			case "fk_plan_pricing_created_by":
				return 0, repo.ErrCreatedByNotFound
			case "fk_plan_pricing_updated_by":
				return 0, repo.ErrUpdatedByNotFound
			}
		} else if pgErr.Code == postgres.CodeCheckViolation {
			switch pgErr.Constraint {
			case "chk_plan_pricing_type":
				return 0, repo.ErrInvalidPlanPricingType
			}
		}
	}

	return 0, err
}

func (r *Repository) getById(ctx context.Context, q postgres.Querier, query string, pricingId int64) (*entity.PlanPricing, error) {
	var planPricing entity.PlanPricing
	err := q.QueryRowContext(ctx, query, pricingId).Scan(
		&planPricing.PricingId, &planPricing.PlanId, &planPricing.CreatedBy, &planPricing.UpdatedBy,
		&planPricing.Type, &planPricing.DurationDays, &planPricing.PriceUSD, &planPricing.OriginalPriceUSD,
		&planPricing.MonthlyPriceUSD, &planPricing.OriginalMonthlyPriceUSD,
		&planPricing.DiscountPercent, &planPricing.DiscountAmountUSD, &planPricing.IsDiscounted, &planPricing.IsActive,
		&planPricing.CreatedAt, &planPricing.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPricingNotFound
		}
		return nil, err
	}

	return &planPricing, nil
}

func (r *Repository) update(ctx context.Context, q postgres.Querier, pricing *entity.PlanPricing) error {
	query := `
		UPDATE plan_pricing SET
		updated_by = $1, type = $2, duration_days = $3,
		price_usd = $4, original_price_usd = $5, monthly_price_usd = $6, original_monthly_price_usd = $7,
		discount_percent = $8, discount_amount_usd = $9, is_discounted = $10, is_active = $11, updated_at = now()
		WHERE pricing_id = $12;`

	res, err := q.ExecContext(ctx, query,
		pricing.UpdatedBy, pricing.Type, pricing.DurationDays,
		pricing.PriceUSD, pricing.OriginalPriceUSD, pricing.MonthlyPriceUSD, pricing.OriginalMonthlyPriceUSD,
		pricing.DiscountPercent, pricing.DiscountAmountUSD, pricing.IsDiscounted, pricing.IsActive,
		pricing.PricingId)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == postgres.CodeForeignKeyViolation {
				switch pgErr.Constraint {
				case "fk_plan_pricing_plan":
					return repo.ErrPlanNotFound
				case "fk_plan_pricing_created_by":
					return repo.ErrCreatedByNotFound
				case "fk_plan_pricing_updated_by":
					return repo.ErrUpdatedByNotFound
				}
			} else if pgErr.Code == postgres.CodeCheckViolation {
				switch pgErr.Constraint {
				case "chk_plan_pricing_type":
					return repo.ErrInvalidPlanPricingType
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
		return repo.ErrPricingNotFound
	}

	return nil
}
