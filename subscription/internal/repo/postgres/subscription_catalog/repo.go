package subscriptioncatalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	subcatalog "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_catalog"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetAvailableSubscriptions(ctx context.Context) ([]subcatalog.AvailableSubscription, error) {
	const op = "repo.postgres.subscriptioncatalog.GetAvailableSubscriptions"

	query := `
		SELECT sp.plan_id, sp.name, sp.description,
	sp.tier, sp.display_order, pp.pricing_id, pp.duration_days,
	pp.price_usd, pp.original_price_usd,
	pp.monthly_price_usd, pp.original_monthly_price_usd,
	pp.discount_percent, pp.discount_amount_usd, pp.is_discounted
		FROM subscription_plans sp
		JOIN plan_pricing pp ON pp.plan_id = sp.plan_id
		WHERE sp.is_active = TRUE AND pp.is_active = TRUE
		ORDER BY sp.display_order, pp.duration_days;`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	plans := make(map[int64]*subcatalog.AvailableSubscription)
	var order []int64

	for rows.Next() {
		var (
			planId  int64
			plan    subcatalog.SubscriptionPlanUserView
			pricing subcatalog.PlanPricingUserView
		)

		err := rows.Scan(&planId, &plan.Name, &plan.Description,
			&plan.Tier, &plan.DisplayOrder, &pricing.PricingId, &pricing.DurationDays,
			&pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		plan.PlanId = planId

		sub, exists := plans[planId]
		if !exists {
			sub = &subcatalog.AvailableSubscription{
				Plan:     plan,
				Pricings: make([]subcatalog.PlanPricingUserView, 0, 4),
			}
			plans[planId] = sub
			order = append(order, planId)
		}
		sub.Pricings = append(sub.Pricings, pricing)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := make([]subcatalog.AvailableSubscription, len(order))
	for i, planId := range order {
		result[i] = *plans[planId]
	}

	return result, nil
}

func (r *Repository) GetSubscriptionsForAdmin(ctx context.Context) ([]subcatalog.SubscriptionForAdmin, error) {
	const op = "repo.postgres.subscriptioncatalog.GetSubscriptionsForAdmin"

	query := `
		SELECT sp.plan_id, sp.created_by, sp.updated_by,
		sp.name, sp.description, sp.tier, sp.display_order,
		sp.features, sp.limits, sp.is_active, sp.created_at, sp.updated_at,
	pp.pricing_id, pp.created_by, pp.updated_by, pp.type,
	pp.duration_days, pp.price_usd, pp.original_price_usd,
	pp.monthly_price_usd, pp.original_monthly_price_usd,
	pp.discount_percent, pp.discount_amount_usd, pp.is_discounted,
		pp.is_active, pp.created_at, pp.updated_at
		FROM subscription_plans sp
		JOIN plan_pricing pp ON pp.plan_id = sp.plan_id
		ORDER BY sp.display_order, pp.duration_days;`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	plans := make(map[int64]*subcatalog.SubscriptionForAdmin)
	var order []int64

	for rows.Next() {
		var (
			planId  int64
			plan    subcatalog.SubscriptionPlanAdminView
			pricing subcatalog.PlanPricingAdminView
		)

		err := rows.Scan(&planId, &plan.CreatedBy, &plan.UpdatedBy,
			&plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
			&plan.Features, &plan.Limits, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt,
			&pricing.PricingId, &pricing.CreatedBy, &pricing.UpdatedBy, &pricing.Type,
			&pricing.DurationDays, &pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted,
			&pricing.IsActive, &pricing.CreatedAt, &pricing.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		plan.PlanId = planId

		sub, exists := plans[planId]
		if !exists {
			sub = &subcatalog.SubscriptionForAdmin{
				Plan:     plan,
				Pricings: make([]subcatalog.PlanPricingAdminView, 0, 4),
			}
			plans[planId] = sub
			order = append(order, planId)
		}
		sub.Pricings = append(sub.Pricings, pricing)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := make([]subcatalog.SubscriptionForAdmin, len(order))
	for i, planId := range order {
		result[i] = *plans[planId]
	}

	return result, nil
}

func (r *Repository) GetPlanPricingWithPlan(ctx context.Context, pricingId int64) (*subcatalog.PlanPricingAdminView, error) {
	const op = "service.subscriptionplan.GetPlanPricingWithPlan"

	query := `
		SELECT sp.plan_id, sp.created_by, sp.updated_by,
		sp.name, sp.description, sp.tier, sp.display_order,
		sp.features, sp.limits, sp.is_active, sp.created_at, sp.updated_at,
		pp.pricing_id, pp.created_by, pp.updated_by, pp.type,
		pp.duration_days, pp.price_usd, pp.original_price_usd,
		pp.monthly_price_usd, pp.original_monthly_price_usd,
		pp.discount_percent, pp.discount_amount_usd, pp.is_discounted,
		pp.is_active, pp.created_at, pp.updated_at
		FROM plan_pricing pp
		JOIN subscription_plans sp ON sp.plan_id = pp.plan_id
		WHERE pp.pricing_id = $1;`

	var (
		plan    subcatalog.SubscriptionPlanAdminView
		pricing subcatalog.PlanPricingAdminView
	)
	err := r.db.QueryRowContext(ctx, query, pricingId).
		Scan(&plan.PlanId, &plan.CreatedBy, &plan.UpdatedBy,
			&plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
			&plan.Features, &plan.Limits, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt,
			&pricing.PricingId, &pricing.CreatedBy, &pricing.UpdatedBy, &pricing.Type,
			&pricing.DurationDays, &pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted,
			&pricing.IsActive, &pricing.CreatedAt, &pricing.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrPricingNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	pricing.Plan = &plan

	return &pricing, nil
}

func (r *Repository) GetUserActiveSubscriptionForUser(ctx context.Context, userId int64) (*subcatalog.UserSubscriptionUserView, error) {
	const op = "repo.postgres.subscriptioncatalog.GetUserActiveSubscriptionForUser"

	query := `
		SELECT sp.plan_id, sp.name, sp.description, sp.tier, sp.display_order,
		pp.pricing_id, pp.duration_days, pp.price_usd, pp.original_price_usd,
		pp.monthly_price_usd, pp.original_monthly_price_usd,
		pp.discount_percent, pp.discount_amount_usd, pp.is_discounted,
		us.subscription_id, us.status, us.is_trial, us.price_usd,
		us.cancelled_at, us.start_date, us.end_date, us.cancellation_reason
		FROM user_subscriptions us
		JOIN plan_pricing pp ON pp.pricing_id = us.pricing_id
		JOIN subscription_plans sp ON sp.plan_id = pp.plan_id
		WHERE us.user_id = $1 AND us.status = $2
		ORDER BY us.start_date DESC LIMIT 1;`

	var (
		plan    subcatalog.SubscriptionPlanUserView
		pricing subcatalog.PlanPricingUserView
		sub     subcatalog.UserSubscriptionUserView
	)
	err := r.db.QueryRowContext(ctx, query, userId, entity.SubscriptionStatusActive).
		Scan(&plan.PlanId, &plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
			&pricing.PricingId, &pricing.DurationDays, &pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted,
			&sub.SubscriptionId, &sub.Status, &sub.IsTrial, &sub.PriceUSD,
			&sub.CancelledAt, &sub.StartDate, &sub.EndDate, &sub.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrActiveSubscriptionNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	pricing.Plan = &plan
	sub.Pricing = &pricing

	return &sub, nil
}

func (r *Repository) GetUserActiveSubscriptionForAdmin(ctx context.Context, userId int64) (*subcatalog.UserSubscriptionAdminView, error) {
	const op = "repo.postgres.subscriptioncatalog.GetUserActiveSubscriptionForAdmin"

	query := `
		SELECT sp.plan_id, sp.created_by, sp.updated_by,
		sp.name, sp.description, sp.tier, sp.display_order,
		sp.features, sp.limits, sp.is_active, sp.created_at, sp.updated_at,
		pp.pricing_id, pp.created_by, pp.updated_by, pp.type,
		pp.duration_days, pp.price_usd, pp.original_price_usd,
		pp.monthly_price_usd, pp.original_monthly_price_usd,
		pp.discount_percent, pp.discount_amount_usd, pp.is_discounted,
		pp.is_active, pp.created_at, pp.updated_at,
		us.subscription_id, us.user_id, us.payment_id, us.granted_by, us.updated_by,
		us.status, us.is_trial, us.price_usd, us.created_at, us.updated_at,
		us.cancelled_at, us.start_date, us.end_date, us.cancellation_reason
		FROM user_subscriptions us
		JOIN plan_pricing pp ON pp.pricing_id = us.pricing_id
		JOIN subscription_plans sp ON sp.plan_id = pp.plan_id
		WHERE us.user_id = $1 AND us.status = $2
		ORDER BY us.start_date DESC LIMIT 1;`

	var (
		plan    subcatalog.SubscriptionPlanAdminView
		pricing subcatalog.PlanPricingAdminView
		sub     subcatalog.UserSubscriptionAdminView
	)
	err := r.db.QueryRowContext(ctx, query, userId, entity.SubscriptionStatusActive).
		Scan(&plan.PlanId, &plan.CreatedBy, &plan.UpdatedBy,
			&plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
			&plan.Features, &plan.Limits, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt,
			&pricing.PricingId, &pricing.CreatedBy, &pricing.UpdatedBy, &pricing.Type,
			&pricing.DurationDays, &pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted,
			&pricing.IsActive, &pricing.CreatedAt, &pricing.UpdatedAt,
			&sub.SubscriptionId, &sub.UserId, &sub.PaymentId, &sub.GrantedBy, &sub.UpdatedBy,
			&sub.Status, &sub.IsTrial, &sub.PriceUSD, &sub.CreatedAt, &sub.UpdatedAt, &sub.CancelledAt,
			&sub.StartDate, &sub.EndDate, &sub.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrActiveSubscriptionNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	pricing.Plan = &plan
	sub.Pricing = &pricing

	return &sub, nil
}

func (r *Repository) GetUserSubscriptionsForUser(ctx context.Context, userId int64, limit, offset int32) ([]subcatalog.UserSubscriptionUserView, int32, error) {
	const op = "repo.postgres.subscriptioncatalog.GetUserSubscriptionsForUser"

	query := `
		SELECT sp.plan_id, sp.name, sp.description, sp.tier, sp.display_order,
		pp.pricing_id, pp.duration_days, pp.price_usd, pp.original_price_usd,
		pp.monthly_price_usd, pp.original_monthly_price_usd,
		pp.discount_percent, pp.discount_amount_usd, pp.is_discounted,
		us.subscription_id, us.status, us.is_trial, us.price_usd,
		us.cancelled_at, us.start_date, us.end_date, us.cancellation_reason,
		COUNT(*) OVER () AS total
		FROM user_subscriptions us
		JOIN plan_pricing pp ON pp.pricing_id = us.pricing_id
		JOIN subscription_plans sp ON sp.plan_id = pp.plan_id
		WHERE us.user_id = $1 AND us.status NOT IN ('payment_not_created', 'payment_failed', 'applied')
		ORDER BY us.created_at DESC LIMIT $2 OFFSET $3;`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		subs  []subcatalog.UserSubscriptionUserView
		total int32
	)
	for rows.Next() {
		var (
			plan    subcatalog.SubscriptionPlanUserView
			pricing subcatalog.PlanPricingUserView
			sub     subcatalog.UserSubscriptionUserView
		)
		err := rows.Scan(&plan.PlanId, &plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
			&pricing.PricingId, &pricing.DurationDays, &pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted,
			&sub.SubscriptionId, &sub.Status, &sub.IsTrial, &sub.PriceUSD,
			&sub.CancelledAt, &sub.StartDate, &sub.EndDate, &sub.CancellationReason,
			&total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		pricing.Plan = &plan
		sub.Pricing = &pricing

		subs = append(subs, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return subs, total, nil
}

func (r *Repository) GetUserSubscriptionsForAdmin(ctx context.Context, userId int64, limit, offset int32) ([]subcatalog.UserSubscriptionAdminView, int32, error) {
	const op = "repo.postgres.subscriptioncatalog.GetUserSubscriptionsForAdmin"

	query := `
		SELECT sp.plan_id, sp.created_by, sp.updated_by,
		sp.name, sp.description, sp.tier, sp.display_order,
		sp.features, sp.limits, sp.is_active, sp.created_at, sp.updated_at,
		pp.pricing_id, pp.created_by, pp.updated_by, pp.type,
		pp.duration_days, pp.price_usd, pp.original_price_usd,
		pp.monthly_price_usd, pp.original_monthly_price_usd,
		pp.discount_percent, pp.discount_amount_usd, pp.is_discounted,
		pp.is_active, pp.created_at, pp.updated_at,
		us.subscription_id, us.user_id, us.payment_id, us.granted_by, us.updated_by,
		us.status, us.is_trial, us.price_usd, us.created_at, us.updated_at,
		us.cancelled_at, us.start_date, us.end_date, us.cancellation_reason,
		COUNT(*) OVER () AS total
		FROM user_subscriptions us
		JOIN plan_pricing pp ON pp.pricing_id = us.pricing_id
		JOIN subscription_plans sp ON sp.plan_id = pp.plan_id
		WHERE us.user_id = $1
		ORDER BY us.created_at DESC LIMIT $2 OFFSET $3;`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		subs  []subcatalog.UserSubscriptionAdminView
		total int32
	)
	for rows.Next() {
		var (
			plan    subcatalog.SubscriptionPlanAdminView
			pricing subcatalog.PlanPricingAdminView
			sub     subcatalog.UserSubscriptionAdminView
		)
		err := rows.Scan(&plan.PlanId, &plan.CreatedBy, &plan.UpdatedBy,
			&plan.Name, &plan.Description, &plan.Tier, &plan.DisplayOrder,
			&plan.Features, &plan.Limits, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt,
			&pricing.PricingId, &pricing.CreatedBy, &pricing.UpdatedBy, &pricing.Type,
			&pricing.DurationDays, &pricing.PriceUSD, &pricing.OriginalPriceUSD,
			&pricing.MonthlyPriceUSD, &pricing.OriginalMonthlyPriceUSD,
			&pricing.DiscountPercent, &pricing.DiscountAmountUSD, &pricing.IsDiscounted,
			&pricing.IsActive, &pricing.CreatedAt, &pricing.UpdatedAt,
			&sub.SubscriptionId, &sub.UserId, &sub.PaymentId, &sub.GrantedBy, &sub.UpdatedBy,
			&sub.Status, &sub.IsTrial, &sub.PriceUSD, &sub.CreatedAt, &sub.UpdatedAt,
			&sub.CancelledAt, &sub.StartDate, &sub.EndDate, &sub.CancellationReason,
			&total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		pricing.Plan = &plan
		sub.Pricing = &pricing

		subs = append(subs, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return subs, total, nil
}
