package subscriptionplan

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

type PlanRepository interface {
	Create(ctx context.Context, param repo.CreateSubscriptionPlanParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateSubscriptionPlanParam) (int64, error)
	GetById(ctx context.Context, planId int64) (*entity.SubscriptionPlan, error)
	GetByIdTx(ctx context.Context, tx *sql.Tx, planId int64) (*entity.SubscriptionPlan, error)
	GetAll(ctx context.Context) ([]entity.SubscriptionPlan, error)
	Update(ctx context.Context, plan *entity.SubscriptionPlan) error
	UpdateTx(ctx context.Context, tx *sql.Tx, plan *entity.SubscriptionPlan) error
	Delete(ctx context.Context, planId int64) error
}

type CreateParam struct {
	CreatedBy    int64
	Name         string
	Description  string
	Tier         int32
	DisplayOrder int32
	Features     json.RawMessage
	Limits       json.RawMessage
	IsActive     bool
}

type UpdateParam struct {
	PlanId    int64
	UpdatedBy int64

	Name         *string
	Description  *string
	Tier         *int32
	DisplayOrder *int32

	Features *json.RawMessage
	Limits   *json.RawMessage

	IsActive *bool
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrPlanNotFound) {
		return service.ErrPlanNotFound
	}

	return err
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrPlanNotFound) {
		return service.ErrPlanNotFound
	}

	return handleViolationError(err)
}

func handleDeleteError(err error) error {
	if errors.Is(err, repo.ErrPlanNotFound) {
		return service.ErrPlanNotFound
	}
	if errors.Is(err, repo.ErrPlanHasPricings) {
		return service.ErrPlanHasPricings
	}

	return err
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrCreatedByNotFound) {
		return service.ErrCreatedByNotFound
	}
	if errors.Is(err, repo.ErrUpdatedByNotFound) {
		return service.ErrUpdatedByNotFound
	}
	if errors.Is(err, repo.ErrPlanNameAlreadyExists) {
		return service.ErrPlanNameAlreadyExists
	}

	return err
}
