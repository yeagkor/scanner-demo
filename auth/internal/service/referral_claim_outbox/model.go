package referralclaimoutbox

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/auth/internal/client"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
)

const (
	ProcessOutboxInterval = time.Second
	OutboxesLimit         = 100
)

type Repository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, userId int64, referralToken string) (int64, error)
	GetUnprocessed(ctx context.Context, limit int) ([]*entity.ReferralClaimOutbox, error)
	MarkProcessed(ctx context.Context, outboxId int64) error
	MarkFailed(ctx context.Context, outboxId int64, errMsg string) error
}

type ReferralClient interface {
	CreateRefereeClaim(ctx context.Context, referredUserId int64, referralToken string) (int64, error)
}

func handleCreateError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}

	return err
}

func isPermanentError(err error) bool {
	return errors.Is(err, client.ErrReferralBenefitNotFound) ||
		errors.Is(err, client.ErrReferralReferrerNotFound) ||
		errors.Is(err, client.ErrReferralReferredUserNotFound) ||
		errors.Is(err, client.ErrReferralInvalidToken) ||
		errors.Is(err, client.ErrReferralClaimAlreadyExists)
}
