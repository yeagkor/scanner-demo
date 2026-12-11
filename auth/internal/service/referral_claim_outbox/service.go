package referralclaimoutbox

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/internal/logger"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	repo           Repository
	referralClient ReferralClient
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	repo Repository, referralClient ReferralClient) *Service {
	return &Service{
		cfg:            cfg,
		log:            log,
		db:             db,
		repo:           repo,
		referralClient: referralClient,
	}
}

func (s *Service) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel

	s.wg.Add(1)
	go s.processOutboxesLoop(ctx)
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}

	s.wg.Wait()
}

func (s *Service) CreateOutboxTx(ctx context.Context, tx *sql.Tx, userId int64, referralToken string) error {
	const op = "service.referralclaimoutbox.CreateOutboxTx"

	_, err := s.repo.CreateTx(ctx, tx, userId, referralToken)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return nil
}

func (s *Service) processOutboxesLoop(ctx context.Context) {
	const op = "service.referralclaimoutbox.processOutboxesLoop"

	defer s.wg.Done()

	ticker := time.NewTicker(ProcessOutboxInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.processOutboxes(ctx)
		}
	}
}

func (s *Service) processOutboxes(ctx context.Context) {
	const op = "service.referralclaimoutbox.processOutboxes"

	outboxes, err := s.repo.GetUnprocessed(ctx, OutboxesLimit)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
		return
	}

	if len(outboxes) == 0 {
		return
	}

	s.log.Info(fmt.Sprintf("%s: got %d outboxes", op, len(outboxes)))

	sort.Slice(outboxes, func(i, j int) bool {
		return outboxes[i].CreatedAt.Before(outboxes[j].CreatedAt)
	})

	var (
		wg      sync.WaitGroup
		count   int
		countMu sync.Mutex
	)

	for _, outbox := range outboxes {
		if outbox == nil {
			continue
		}

		wg.Add(1)
		go func(outbox *entity.ReferralClaimOutbox) {
			defer wg.Done()

			if err := s.processOutbox(ctx, outbox); err != nil {
				s.log.Error(fmt.Sprintf("%s: %v", op, err))
			} else {
				countMu.Lock()
				count++
				countMu.Unlock()
			}
		}(outbox)
	}

	wg.Wait()

	s.log.Info(fmt.Sprintf("%s: processed %d of %d outboxes", op, count, len(outboxes)))
}

func (s *Service) processOutbox(ctx context.Context, outbox *entity.ReferralClaimOutbox) error {
	const op = "service.referralclaimoutbox.processOutbox"

	if outbox == nil {
		return nil
	}

	_, err := s.referralClient.CreateRefereeClaim(ctx, outbox.UserId, outbox.ReferralToken)
	if err != nil {
		if isPermanentError(err) {
			s.log.Warn(fmt.Sprintf("%s: skipping outbox %d for user %d: %v", op, outbox.OutboxId, outbox.UserId, err))
			if markErr := s.repo.MarkProcessed(ctx, outbox.OutboxId); markErr != nil {
				return fmt.Errorf("%s: failed to mark outbox processed: %w", op, markErr)
			}
			return nil
		}

		if markErr := s.repo.MarkFailed(ctx, outbox.OutboxId, err.Error()); markErr != nil {
			return fmt.Errorf("%s: failed to mark outbox failed: %w", op, markErr)
		}

		return fmt.Errorf("%s: failed to create referee claim: %w", op, err)
	}

	if err := s.repo.MarkProcessed(ctx, outbox.OutboxId); err != nil {
		return fmt.Errorf("%s: failed to mark outbox processed: %w", op, err)
	}

	return nil
}
