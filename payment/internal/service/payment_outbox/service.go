package paymentoutbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/payment/config"
	"github.com/yeagkor/scanner-demo/payment/internal/client"
	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/repo"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	subscriptionRepo SubscriptionRepository
	referralRepo     ReferralRepository

	subscriptionClient service.SubscriptionClient
	referralClient     service.ReferralClient
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	subscriptionRepo SubscriptionRepository, referralRepo ReferralRepository,
	subscriptionClient service.SubscriptionClient, referralClient service.ReferralClient) *Service {
	return &Service{
		cfg:                cfg,
		log:                log,
		db:                 db,
		subscriptionRepo:   subscriptionRepo,
		referralRepo:       referralRepo,
		subscriptionClient: subscriptionClient,
		referralClient:     referralClient,
	}
}

func (s *Service) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel

	s.wg.Add(2)

	go s.processSubscriptionOutboxesLoop(ctx)
	go s.processReferralOutboxesLoop(ctx)
}

func (s *Service) Stop() {
	s.cancel()

	s.wg.Wait()
}

func (s *Service) CreateSubscriptionTx(ctx context.Context, tx *sql.Tx, param CreateSubscriptionParam) (int64, error) {
	const op = "service.paymentoutbox.CreateSubscriptionTx"

	outboxId, err := s.subscriptionRepo.CreateTx(ctx, tx, repo.CreateSubscriptionOutboxParam{
		PaymentId:      param.PaymentId,
		SubscriptionId: param.SubscriptionId,
		Event:          param.Event,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return outboxId, nil
}

func (s *Service) CreateReferralTx(ctx context.Context, tx *sql.Tx, param CreateReferralParam) (int64, error) {
	const op = "service.paymentoutbox.CreateReferralTx"

	outboxId, err := s.referralRepo.CreateTx(ctx, tx, repo.CreateReferralOutboxParam{
		PaymentId:        param.PaymentId,
		ReferrerId:       param.ReferrerId,
		ReferredUserId:   param.ReferredUserId,
		PaymentAmountUSD: param.PaymentAmountUSD,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return outboxId, nil
}

func (s *Service) processSubscriptionOutboxesLoop(ctx context.Context) {
	const op = "service.paymentoutbox.processSubscriptionOutboxesLoop"

	defer s.wg.Done()

	ticker := time.NewTicker(s.cfg.HandleOutboxInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.processSubscriptionOutboxes(ctx)
		}
	}
}

func (s *Service) processReferralOutboxesLoop(ctx context.Context) {
	const op = "service.paymentoutbox.processReferralOutboxesLoop"

	defer s.wg.Done()

	ticker := time.NewTicker(s.cfg.HandleOutboxInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.processReferralOutboxes(ctx)
		}
	}
}

func (s *Service) processSubscriptionOutboxes(ctx context.Context) {
	const op = "service.paymentoutbox.processSubscriptionOutboxes"

	outboxes, err := s.subscriptionRepo.GetUnprocessed(ctx, s.cfg.OutboxLimit)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to get unprocessed outboxes: %v", op, err))
		return
	}

	if len(outboxes) == 0 {
		return
	}

	s.log.Info(fmt.Sprintf("%s: got %d outboxes", op, len(outboxes)))

	var (
		wg      sync.WaitGroup
		count   int
		countMu sync.Mutex
	)
	for i := range outboxes {
		wg.Add(1)
		outbox := outboxes[i]
		go func(outbox entity.PaymentSubscriptionOutbox) {
			defer wg.Done()
			err := s.processSubscriptionOutbox(ctx, &outbox)
			if err != nil {
				s.log.Error(fmt.Sprintf("%s: failed to process outbox: %v", op, err))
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

func (s *Service) processReferralOutboxes(ctx context.Context) {
	const op = "service.paymentoutbox.processReferralOutboxes"

	outboxes, err := s.referralRepo.GetUnprocessed(ctx, s.cfg.OutboxLimit)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to get unprocessed outboxes: %v", op, err))
		return
	}

	if len(outboxes) == 0 {
		return
	}

	s.log.Info(fmt.Sprintf("%s: got %d outboxes", op, len(outboxes)))

	var (
		wg      sync.WaitGroup
		count   int
		countMu sync.Mutex
	)
	for i := range outboxes {
		wg.Add(1)
		outbox := outboxes[i]
		go func(outbox entity.PaymentReferralOutbox) {
			defer wg.Done()
			err := s.processReferralOutbox(ctx, &outbox)
			if err != nil {
				s.log.Error(fmt.Sprintf("%s: failed to process outbox: %v", op, err))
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

func (s *Service) processSubscriptionOutbox(ctx context.Context, outbox *entity.PaymentSubscriptionOutbox) error {
	const op = "service.paymentoutbox.processSubscriptionOutbox"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: failed to begin tx: %w", op, err)
	}
	defer tx.Rollback()

	if err := s.notifySubscriptionService(ctx, outbox); err != nil {
		if err := s.subscriptionRepo.MarkFailedTx(ctx, tx, outbox.OutboxId, err.Error()); err != nil {
			return fmt.Errorf("%s: failed to mark outbox failed: %w", op, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: failed to commit tx: %w", op, err)
		}

		return fmt.Errorf("%s: failed to notify subscription service: %w", op, err)
	}

	if err := s.subscriptionRepo.MarkProcessedTx(ctx, tx, outbox.OutboxId); err != nil {
		return fmt.Errorf("%s: failed to mark outbox processed: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: failed to commit tx: %w", op, err)
	}

	return nil
}

func (s *Service) processReferralOutbox(ctx context.Context, outbox *entity.PaymentReferralOutbox) error {
	const op = "service.paymentoutbox.processReferralOutbox"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: failed to begin tx: %w", op, err)
	}
	defer tx.Rollback()

	if err := s.referralRepo.MarkProcessedTx(ctx, tx, outbox.OutboxId); err != nil {
		return fmt.Errorf("%s: failed to mark outbox processed: %w", op, err)
	}

	if err := s.notifyReferralService(ctx, outbox); err != nil {
		return fmt.Errorf("%s: failed to notify referral service: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: failed to commit tx: %w", op, err)
	}

	return nil
}

func (s *Service) notifySubscriptionService(ctx context.Context, outbox *entity.PaymentSubscriptionOutbox) error {
	const op = "service.paymentoutbox.notifySubscriptionService"

	var err error

	if outbox.Event == entity.PaymentEventSucceeded {
		err = s.subscriptionClient.OnPaymentSucceeded(ctx, outbox.SubscriptionId, outbox.PaymentId)
	} else if outbox.Event == entity.PaymentEventFailed {
		err = s.subscriptionClient.OnPaymentFailed(ctx, outbox.SubscriptionId, outbox.PaymentId)
	} else {
		err = fmt.Errorf("unexpected payment outbox event: %s", outbox.Event)
	}

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) notifyReferralService(ctx context.Context, outbox *entity.PaymentReferralOutbox) error {
	const op = "service.paymentoutbox.notifyReferralService"

	err := s.referralClient.CreateReferralEarning(ctx, client.CreateReferralEarningParam{
		PaymentId:        outbox.PaymentId,
		ReferrerId:       outbox.ReferrerId,
		ReferredUserId:   outbox.ReferredUserId,
		PaymentAmountUSD: outbox.PaymentAmountUSD,
	})
	if err == nil {
		return nil
	}

	if errors.Is(err, client.ErrEarningAlreadyExists) {
		return nil
	}

	return fmt.Errorf("%s: %w", op, err)
}
