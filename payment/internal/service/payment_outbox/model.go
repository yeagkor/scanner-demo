package paymentoutbox

import (
	"context"
	"database/sql"
	"errors"

	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/repo"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, param repo.CreateSubscriptionOutboxParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateSubscriptionOutboxParam) (int64, error)
	GetUnprocessed(ctx context.Context, limit int) ([]entity.PaymentSubscriptionOutbox, error)
	MarkProcessedTx(ctx context.Context, tx *sql.Tx, outboxId int64) error
	MarkFailedTx(ctx context.Context, tx *sql.Tx, outboxId int64, errMsg string) error
}

type ReferralRepository interface {
	Create(ctx context.Context, param repo.CreateReferralOutboxParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param repo.CreateReferralOutboxParam) (int64, error)
	GetUnprocessed(ctx context.Context, limit int) ([]entity.PaymentReferralOutbox, error)
	MarkProcessedTx(ctx context.Context, tx *sql.Tx, outboxId int64) error
}

type CreateSubscriptionParam struct {
	PaymentId      int64
	SubscriptionId int64
	Event          entity.PaymentEvent
}

type CreateReferralParam struct {
	PaymentId        int64
	ReferrerId       int64
	ReferredUserId   int64
	PaymentAmountUSD float64
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrPaymentNotFound) {
		return service.ErrPaymentNotFound
	}
	if errors.Is(err, repo.ErrSubscriptionNotFound) {
		return service.ErrSubscriptionNotFound
	}
	if errors.Is(err, repo.ErrReferrerNotFound) {
		return service.ErrReferrerNotFound
	}
	if errors.Is(err, repo.ErrReferredUserNotFound) {
		return service.ErrReferredUserNotFound
	}
	if errors.Is(err, repo.ErrInvalidPaymentOutboxEvent) {
		return service.ErrInvalidPaymentOutboxEvent
	}
	if errors.Is(err, repo.ErrPaymentOutboxAlreadyExists) {
		return service.ErrPaymentOutboxAlreadyExists
	}
	return err
}
