package subscriptionplan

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

func (r *Repository) Create(ctx context.Context, param repo.CreateSubscriptionPlanParam) (int64, error) {
	const op = "repo.postgres.subscriptionplan.Create"

	planId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return planId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateSubscriptionPlanParam) (int64, error) {
	const op = "repo.postgres.subscriptionplan.CreateTx"

	planId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return planId, nil
}

func (r *Repository) GetById(ctx context.Context, planId int64) (*entity.SubscriptionPlan, error) {
	const op = "repo.postgres.subscriptionplan.GetById"

	query := `
		SELECT plan_id, created_by, updated_by,
		name, description, tier, display_order,
		features, limits, is_active, created_at, updated_at
		FROM subscription_plans WHERE plan_id = $1;`

	plan, err := r.getById(ctx, r.db, query, planId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return plan, nil
}

func (r *Repository) GetByIdTx(ctx context.Context, tx *sql.Tx, planId int64) (*entity.SubscriptionPlan, error) {
	const op = "repo.postgres.subscriptionplan.GetByIdTx"

	query := `
		SELECT plan_id, created_by, updated_by,
		name, description, tier, display_order,
		features, limits, is_active, created_at, updated_at
		FROM subscription_plans WHERE plan_id = $1 FOR UPDATE;`

	plan, err := r.getById(ctx, tx, query, planId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return plan, nil
}

func (r *Repository) GetAll(ctx context.Context) ([]entity.SubscriptionPlan, error) {
	const op = "repo.postgres.subscriptionplan.GetAll"

	query := `
		SELECT plan_id, created_by, updated_by,
		name, description, tier, display_order,
		features, limits, is_active, created_at, updated_at
		FROM subscription_plans
		ORDER BY display_order;`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var plans []entity.SubscriptionPlan
	for rows.Next() {
		var plan entity.SubscriptionPlan

		err := rows.Scan(&plan.PlanId, &plan.CreatedBy, &plan.UpdatedBy,
			&plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
			&plan.Features, &plan.Limits, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		plans = append(plans, plan)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return plans, nil
}

func (r *Repository) Update(ctx context.Context, plan *entity.SubscriptionPlan) error {
	const op = "repo.postgres.subscriptionplan.Update"

	if err := r.update(ctx, r.db, plan); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, plan *entity.SubscriptionPlan) error {
	const op = "repo.postgres.subscriptionplan.UpdateTx"

	if err := r.update(ctx, tx, plan); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, planId int64) error {
	const op = "repo.postgres.subscriptionplan.Delete"

	query := `DELETE from subscription_plans WHERE plan_id = $1;`

	res, err := r.db.ExecContext(ctx, query, planId)
	if err == nil {
		rowsAffected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		if rowsAffected == 0 {
			return fmt.Errorf("%s: %w", op, repo.ErrPlanNotFound)
		}

		return nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeRestrictViolation {
			switch pgErr.Constraint {
			case "fk_plan_pricing_plan":
				return fmt.Errorf("%s: %w", op, repo.ErrPlanHasPricings)
			}
		}
	}

	return fmt.Errorf("%s: %w", op, err)
}

func (r *Repository) create(ctx context.Context, q postgres.Querier,
	param repo.CreateSubscriptionPlanParam) (int64, error) {

	query := `
		INSERT INTO subscription_plans(created_by, updated_by,
			name, description, tier, display_order,
		    features, limits, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING plan_id;`

	var planId int64
	err := q.QueryRowContext(ctx, query, param.CreatedBy, param.UpdatedBy,
		param.Name, param.Description, param.Tier, param.DisplayOrder,
		param.Features, param.Limits, param.IsActive).Scan(&planId)
	if err == nil {
		return planId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_subscription_plans_created_by":
				return 0, repo.ErrCreatedByNotFound
			case "fk_subscription_plans_updated_by":
				return 0, repo.ErrUpdatedByNotFound
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			switch pgErr.Constraint {
			case "uq_subscription_plans_name":
				return 0, repo.ErrPlanNameAlreadyExists
			}
		}
	}

	return 0, err
}

func (r *Repository) getById(ctx context.Context, q postgres.Querier, query string, planId int64) (*entity.SubscriptionPlan, error) {
	var plan entity.SubscriptionPlan
	err := q.QueryRowContext(ctx, query, planId).Scan(
		&plan.PlanId, &plan.CreatedBy, &plan.UpdatedBy,
		&plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
		&plan.Features, &plan.Limits, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt)
	if err == nil {
		return &plan, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, repo.ErrPlanNotFound
	}

	return nil, err
}

func (r *Repository) update(ctx context.Context, q postgres.Querier, plan *entity.SubscriptionPlan) error {
	query := `
		UPDATE subscription_plans SET
		updated_by = $1, name = $2, description = $3, tier = $4, display_order = $5,
		features = $6, limits = $7, is_active = $8, updated_at = now()
		WHERE plan_id = $9;`

	res, err := q.ExecContext(ctx, query,
		plan.UpdatedBy, plan.Name, plan.Description, plan.Tier, plan.DisplayOrder,
		plan.Features, plan.Limits, plan.IsActive, plan.PlanId)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == postgres.CodeForeignKeyViolation {
				switch pgErr.Constraint {
				case "fk_subscription_plans_updated_by":
					return repo.ErrUpdatedByNotFound
				}
			} else if pgErr.Code == postgres.CodeUniqueViolation {
				switch pgErr.Constraint {
				case "uq_subscription_plans_name":
					return repo.ErrPlanNameAlreadyExists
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
		return repo.ErrPlanNotFound
	}

	return nil
}
