package eventoutbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/yeagkor/scanner-demo/subscription/internal/client"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

const (
	ProcessOutboxInterval = time.Second
	OutboxesLimit         = 100

	CuLimitName     = "cu_limit"
	MaxSessionsName = "max_sessions"
)

type Repository interface {
	Create(ctx context.Context, param *repo.CreateEventOutboxParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateEventOutboxParam) (int64, error)
	GetUnprocessed(ctx context.Context, limit int) ([]*entity.EventOutbox, error)
	MarkProcessed(ctx context.Context, outboxId int64) error
	MarkProcessedTx(ctx context.Context, tx *sql.Tx, outboxId int64) error
	MarkFailed(ctx context.Context, outboxId int64, errMsg string) error
	MarkFailedTx(ctx context.Context, tx *sql.Tx, outboxId int64, errMsg string) error
}

type GatewayClient interface {
	OnSubscriptionEvent(parent context.Context, param *client.OnSubscriptionEventParam) error
}

type SubscriptionCatalogService interface {
	GetUserActiveSubscriptionInfo(ctx context.Context, userId int64) (*service.SubscriptionInfo, error)
}

type CreateOutboxParam struct {
	SubscriptionId int64
	UserId         int64

	Event entity.OutboxEvent

	StartDate *time.Time
	EndDate   *time.Time
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrSubscriptionNotFound) {
		return service.ErrSubscriptionNotFound
	}
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}

	return err
}

func toMap(msg json.RawMessage) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(msg, &m); err != nil {
		return nil, err
	}

	return m, nil
}

func toInt64(raw interface{}) (int64, error) {
	numInt, ok := raw.(int64)
	if ok {
		return numInt, nil
	}

	numInt64, ok := raw.(int)
	if ok {
		return int64(numInt64), nil
	}

	numFloat, ok := raw.(float64)
	if ok {
		return int64(numFloat), nil
	}

	numString, ok := raw.(string)
	if ok {
		return strconv.ParseInt(numString, 10, 64)
	}

	return 0, errors.New("failed to cast to int64")
}

func toInt32(raw interface{}) (int32, error) {
	numInt32, ok := raw.(int32)
	if ok {
		return numInt32, nil
	}

	numInt, ok := raw.(int)
	if ok {
		return int32(numInt), nil
	}

	numInt64, ok := raw.(int64)
	if ok {
		return int32(numInt64), nil
	}

	numFloat, ok := raw.(float64)
	if ok {
		return int32(numFloat), nil
	}

	numString, ok := raw.(string)
	if ok {
		numInt64, err := strconv.ParseInt(numString, 10, 64)
		if err == nil {
			return int32(numInt64), nil
		}
	}

	return 0, errors.New("failed to cast to int64")
}
