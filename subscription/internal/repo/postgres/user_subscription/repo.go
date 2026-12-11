package usersubscription

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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

func (r *Repository) Create(ctx context.Context, param repo.CreateSubscriptionParam) (int64, error) {
	const op = "repo.postgres.usersubscription.Create"

	subscriptionId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptionId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateSubscriptionParam) (int64, error) {
	const op = "repo.postgres.usersubscription.CreateTx"

	subscriptionId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptionId, nil
}

func (r *Repository) CreatePending(ctx context.Context, param repo.CreatePendingSubscriptionParam) (int64, error) {
	const op = "repo.postgres.usersubscription.CreatePending"

	subscriptionId, err := r.createPending(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptionId, nil
}

func (r *Repository) CreatePendingTx(ctx context.Context, tx *sql.Tx, param repo.CreatePendingSubscriptionParam) (int64, error) {
	const op = "repo.postgres.usersubscription.CreatePendingTx"

	subscriptionId, err := r.createPending(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptionId, nil
}

func (r *Repository) GetById(ctx context.Context, subscriptionId int64) (*entity.UserSubscription, error) {
	const op = "repo.postgres.usersubscription.GetById"

	query := `
		SELECT subscription_id, user_id, pricing_id,
		payment_id, granted_by, updated_by, status, is_trial,
		price_usd, created_at, updated_at, cancelled_at,
		start_date, end_date, cancellation_reason
		FROM user_subscriptions WHERE subscription_id = $1;`

	subscription, err := r.getById(ctx, r.db, query, subscriptionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subscription, nil
}

func (r *Repository) GetByIdTx(ctx context.Context, tx *sql.Tx, subscriptionId int64) (*entity.UserSubscription, error) {
	const op = "repo.postgres.usersubscription.GetByIdTx"

	query := `
		SELECT subscription_id, user_id, pricing_id,
		payment_id, granted_by, updated_by, status, is_trial,
		price_usd, created_at, updated_at, cancelled_at,
		start_date, end_date, cancellation_reason
		FROM user_subscriptions WHERE subscription_id = $1
		FOR UPDATE;`

	subscription, err := r.getById(ctx, tx, query, subscriptionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subscription, nil
}

func (r *Repository) GetActiveByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.UserSubscription, error) {
	const op = "repo.postgres.usersubscription.GetActiveByUserIdTx"

	query := `
		SELECT subscription_id, user_id, pricing_id,
		payment_id, granted_by, updated_by, status, is_trial,
		price_usd, created_at, updated_at, cancelled_at,
		start_date, end_date, cancellation_reason
		FROM user_subscriptions
		WHERE user_id = $1 AND status = 'active'
		FOR UPDATE;`

	var sub entity.UserSubscription
	err := tx.QueryRowContext(ctx, query, userId).Scan(
		&sub.SubscriptionId, &sub.UserId, &sub.PricingId,
		&sub.PaymentId, &sub.GrantedBy, &sub.UpdatedBy, &sub.Status, &sub.IsTrial,
		&sub.PriceUSD, &sub.CreatedAt, &sub.UpdatedAt, &sub.CancelledAt,
		&sub.StartDate, &sub.EndDate, &sub.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrActiveSubscriptionNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &sub, nil
}

func (r *Repository) GetForCheck(ctx context.Context, checkPause time.Duration, limit int) ([]entity.UserSubscription, error) {
	const op = "repo.postgres.usersubscription.GetForCheck"

	query := `
		SELECT subscription_id, user_id, pricing_id,
		payment_id, granted_by, updated_by, status, is_trial,
		price_usd, created_at, updated_at, cancelled_at,
		start_date, end_date, cancellation_reason
		FROM user_subscriptions
		WHERE status = 'pending' AND created_at <= now() - $1::interval
		LIMIT $2;`

	rows, err := r.db.QueryContext(ctx, query, fmt.Sprintf("%ds", int(checkPause.Seconds())), limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var subscriptions []entity.UserSubscription

	for rows.Next() {
		var sub entity.UserSubscription
		err := rows.Scan(&sub.SubscriptionId, &sub.UserId, &sub.PricingId,
			&sub.PaymentId, &sub.GrantedBy, &sub.UpdatedBy, &sub.Status, &sub.IsTrial,
			&sub.PriceUSD, &sub.CreatedAt, &sub.UpdatedAt, &sub.CancelledAt,
			&sub.StartDate, &sub.EndDate, &sub.CancellationReason)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		subscriptions = append(subscriptions, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptions, nil
}

func (r *Repository) Update(ctx context.Context, subscription *entity.UserSubscription) error {
	const op = "repo.postgres.usersubscription.Update"

	err := r.update(ctx, r.db, subscription)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, subscription *entity.UserSubscription) error {
	const op = "repo.postgres.usersubscription.UpdateTx"

	err := r.update(ctx, tx, subscription)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) SetExpiredTx(ctx context.Context, tx *sql.Tx) ([]int64, []int64, error) {
	const op = "repo.postgres.usersubscription.SetExpired"

	query := `
		UPDATE user_subscriptions SET
		status = 'expired', updated_at = now()
		WHERE status = 'active' AND end_date <= now() RETURNING subscription_id, user_id;`

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var subIds, userIds []int64
	for rows.Next() {
		var subId, userId int64
		if err := rows.Scan(&subId, &userId); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", op, err)
		}
		subIds = append(subIds, subId)
		userIds = append(userIds, userId)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", op, err)
	}

	return subIds, userIds, nil
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param repo.CreateSubscriptionParam) (int64, error) {
	query := `
		INSERT INTO user_subscriptions (
		user_id, pricing_id, granted_by, updated_by,
		status, is_trial, price_usd, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING subscription_id;`

	var subscriptionId int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.PricingId, param.GrantedBy, param.UpdatedBy,
		entity.SubscriptionStatusActive, param.IsTrial, param.PriceUSD, param.StartDate, param.EndDate).
		Scan(&subscriptionId)
	if err == nil {
		return subscriptionId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_user_subscriptions_user":
				return 0, repo.ErrUserNotFound
			case "fk_user_subscriptions_pricing":
				return 0, repo.ErrPricingNotFound
			case "fk_user_subscriptions_granted_by":
				return 0, repo.ErrGrantedByNotFound
			case "fk_user_subscriptions_updated_by":
				return 0, repo.ErrUpdatedByNotFound

			}
		} else if pgErr.Code == postgres.CodeCheckViolation {
			if pgErr.Constraint == "chk_user_subscriptions_status" {
				return 0, repo.ErrInvalidSubscriptionStatus
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			if pgErr.Constraint == "uq_user_one_active_subscription" {
				return 0, repo.ErrAlreadyHasActiveSubscription
			}
		}
	}

	return 0, err
}

func (r *Repository) createPending(ctx context.Context, q postgres.Querier, param repo.CreatePendingSubscriptionParam) (int64, error) {
	query := `
		INSERT INTO user_subscriptions (user_id, pricing_id, status, price_usd)
		VALUES ($1, $2, $3, $4) RETURNING subscription_id;`

	var subscriptionId int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.PricingId, entity.SubscriptionStatusPending, param.PriceUSD).
		Scan(&subscriptionId)

	if err == nil {
		return subscriptionId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_user_subscriptions_user":
				return 0, repo.ErrUserNotFound
			case "fk_user_subscriptions_pricing":
				return 0, repo.ErrPricingNotFound
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			if pgErr.Constraint == "uq_user_one_pending_subscription" {
				return 0, repo.ErrAlreadyHasPendingSubscription
			}
		} else if pgErr.Code == postgres.CodeCheckViolation {
			if pgErr.Constraint == "chk_user_subscriptions_status" {
				return 0, repo.ErrInvalidSubscriptionStatus
			}
		}
	}

	return 0, err
}

func (r *Repository) getById(ctx context.Context, q postgres.Querier, query string, subscriptionId int64) (*entity.UserSubscription, error) {
	var sub entity.UserSubscription

	err := q.QueryRowContext(ctx, query, subscriptionId).Scan(
		&sub.SubscriptionId, &sub.UserId, &sub.PricingId,
		&sub.PaymentId, &sub.GrantedBy, &sub.UpdatedBy, &sub.Status, &sub.IsTrial,
		&sub.PriceUSD, &sub.CreatedAt, &sub.UpdatedAt, &sub.CancelledAt,
		&sub.StartDate, &sub.EndDate, &sub.CancellationReason,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrSubscriptionNotFound
		}
		return nil, err
	}

	return &sub, nil
}

func (r *Repository) update(ctx context.Context, q postgres.Querier, sub *entity.UserSubscription) error {
	query := `
		UPDATE user_subscriptions SET
		payment_id = $1, updated_by = $2, status = $3, updated_at = now(), price_usd = $4,
		cancelled_at = $5, start_date = $6, end_date = $7, cancellation_reason = $8
		WHERE subscription_id = $9;`

	res, err := q.ExecContext(ctx, query,
		sub.PaymentId, sub.UpdatedBy, sub.Status, sub.PriceUSD,
		sub.CancelledAt, sub.StartDate, sub.EndDate, sub.CancellationReason,
		sub.SubscriptionId,
	)

	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == postgres.CodeForeignKeyViolation {
				switch pgErr.Constraint {
				case "fk_user_subscriptions_payment":
					return repo.ErrPaymentNotFound
				case "fk_user_subscriptions_updated_by":
					return repo.ErrUpdatedByNotFound

				}
			} else if pgErr.Code == postgres.CodeCheckViolation {
				if pgErr.Constraint == "chk_user_subscriptions_status" {
					return repo.ErrInvalidSubscriptionStatus
				}
			} else if pgErr.Code == postgres.CodeUniqueViolation {
				switch pgErr.Constraint {
				case "uq_user_one_pending_subscription":
					return repo.ErrAlreadyHasPendingSubscription
				case "uq_user_one_active_subscription":
					return repo.ErrAlreadyHasActiveSubscription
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
		return repo.ErrSubscriptionNotFound
	}

	return nil
}
