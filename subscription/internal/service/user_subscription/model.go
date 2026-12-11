package usersubscription

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
	eventoutbox "github.com/yeagkor/scanner-demo/subscription/internal/service/event_outbox"
	subcatalog "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_catalog"
)

type Relation string

const (
	RelationNone      Relation = "NONE"
	RelationDowngrade Relation = "DOWNGRADE"
	RelationSame      Relation = "SAME"
	RelationUpgrade   Relation = "UPGRADE"
)

var (
	validSubscriptionStatuses = map[entity.SubscriptionStatus]struct{}{
		entity.SubscriptionStatusPending:       {},
		entity.SubscriptionStatusActive:        {},
		entity.SubscriptionStatusCancelled:     {},
		entity.SubscriptionStatusExpired:       {},
		entity.SubscriptionStatusPaymentFailed: {},
	}
)

type Repository interface {
	Create(ctx context.Context, param repo.CreateSubscriptionParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateSubscriptionParam) (int64, error)
	CreatePending(ctx context.Context, param repo.CreatePendingSubscriptionParam) (int64, error)
	CreatePendingTx(ctx context.Context, tx *sql.Tx, param repo.CreatePendingSubscriptionParam) (int64, error)
	GetById(ctx context.Context, subscriptionId int64) (*entity.UserSubscription, error)
	GetByIdTx(ctx context.Context, tx *sql.Tx, subscriptionId int64) (*entity.UserSubscription, error)
	GetActiveByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.UserSubscription, error)
	GetForCheck(ctx context.Context, checkPause time.Duration, limit int) ([]entity.UserSubscription, error)
	Update(ctx context.Context, subscription *entity.UserSubscription) error
	UpdateTx(ctx context.Context, tx *sql.Tx, subscription *entity.UserSubscription) error
	SetExpiredTx(ctx context.Context, tx *sql.Tx) ([]int64, []int64, error)
}

type PlanPricingService interface {
	GetWithoutCheck(ctx context.Context, pricingId int64) (*entity.PlanPricing, error)
	GetTrialPlanPricing(ctx context.Context) (*entity.PlanPricing, error)
}

type SubscriptionCatalogService interface {
	GetUserActiveSubscription(ctx context.Context, userId int64) (*subcatalog.UserSubscriptionAdminView, error)
	GetPlanPricingWithPlan(ctx context.Context, pricingId int64) (*subcatalog.PlanPricingAdminView, error)
}

type OutboxService interface {
	CreateOutboxTx(ctx context.Context, tx *sql.Tx, param *eventoutbox.CreateOutboxParam) error
}

type GatewayClient interface {
	OnUserSubscriptionChanged(parent context.Context, userId int64) error
}

type CreateParam struct {
	UserId    int64
	PricingId int64
	GrantedBy *int64
}

type CreatePendingParam struct {
	UserId    int64
	PricingId int64
}

type UpdateParam struct {
	SubscriptionId     int64
	UpdatedBy          int64
	Status             *string
	CancellationReason *string
	EndDate            *time.Time
}

type GrantSubscriptionParam struct {
	UserId    int64
	PricingId int64
	GrantedBy int64
}

type GrantTrialParam struct {
	UserId int64
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrSubscriptionNotFound) {
		return service.ErrSubscriptionNotFound
	}

	return err
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrSubscriptionNotFound) {
		return service.ErrSubscriptionNotFound
	}

	return handleViolationError(err)
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}
	if errors.Is(err, repo.ErrPricingNotFound) {
		return service.ErrPricingNotFound
	}
	if errors.Is(err, repo.ErrPaymentNotFound) {
		return service.ErrPaymentNotFound
	}
	if errors.Is(err, repo.ErrGrantedByNotFound) {
		return service.ErrGrantByNotFound
	}
	if errors.Is(err, repo.ErrUpdatedByNotFound) {
		return service.ErrUpdatedByNotFound
	}
	if errors.Is(err, repo.ErrInvalidSubscriptionStatus) {
		return service.ErrInvalidSubscriptionStatus
	}
	if errors.Is(err, repo.ErrAlreadyHasPendingSubscription) {
		return service.ErrAlreadyHasPendingSubscription
	}
	if errors.Is(err, repo.ErrAlreadyHasActiveSubscription) {
		return service.ErrAlreadyHasActiveSubscription
	}

	return err
}

func validateUpdateSubscriptionParam(param UpdateParam) error {
	if param.EndDate != nil {
		if time.Now().UTC().After(*param.EndDate) {
			return service.ErrInvalidEndDate
		}
	}

	if param.Status == nil {
		return nil
	}

	if _, exists := validSubscriptionStatuses[entity.SubscriptionStatus(*param.Status)]; !exists {
		return fmt.Errorf("%w: %s", service.ErrInvalidSubscriptionStatus, *param.Status)
	}

	if *param.Status == string(entity.SubscriptionStatusCancelled) {
		if param.CancellationReason == nil || *param.CancellationReason == "" {
			return service.ErrCancellationReasonIsRequired
		}
	} else {
		if param.CancellationReason != nil {
			return service.ErrInvalidSubscriptionStatus
		}
	}

	return nil
}
