package eventoutbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/subscription/config"
	"github.com/yeagkor/scanner-demo/subscription/internal/client"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	repo              Repository
	gatewayClient     GatewayClient
	subCatalogService SubscriptionCatalogService
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	repo Repository, gatewayClient GatewayClient, subCatalogService SubscriptionCatalogService) *Service {
	return &Service{
		cfg:               cfg,
		log:               log,
		db:                db,
		repo:              repo,
		gatewayClient:     gatewayClient,
		subCatalogService: subCatalogService,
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

func (s *Service) CreateOutboxTx(ctx context.Context, tx *sql.Tx, param *CreateOutboxParam) error {
	const op = "service.eventoutbox.CreateOutboxTx"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	_, err := s.repo.CreateTx(ctx, tx, &repo.CreateEventOutboxParam{
		SubscriptionId: param.SubscriptionId,
		UserId:         param.UserId,
		Event:          param.Event,
		StartDate:      param.StartDate,
		EndDate:        param.EndDate,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return nil
}

func (s *Service) processOutboxesLoop(ctx context.Context) {
	const op = "service.eventoutbox.processOutboxesLoop"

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
	const op = "service.eventoutbox.processOutboxes"

	outboxes, err := s.repo.GetUnprocessed(ctx, OutboxesLimit)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
		return
	}

	if len(outboxes) == 0 {
		return
	}

	s.log.Info(fmt.Sprintf("%s: got %d outboxes", op, len(outboxes)))

	userOutboxes := make(map[int64][]*entity.EventOutbox)
	for _, outbox := range outboxes {
		if outbox == nil {
			continue
		}
		userOutboxes[outbox.UserId] = append(userOutboxes[outbox.UserId], outbox)
	}
	for _, outboxes := range userOutboxes {
		sort.Slice(outboxes, func(i, j int) bool {
			return outboxes[i].CreatedAt.Before(outboxes[j].CreatedAt)
		})
	}

	var (
		wg      sync.WaitGroup
		count   int
		countMu sync.Mutex
	)
	for _, outboxes := range userOutboxes {
		wg.Add(1)
		go func(outboxes []*entity.EventOutbox) {
			defer wg.Done()

			processedCount := s.processUserOutboxes(ctx, outboxes)

			countMu.Lock()
			count += processedCount
			countMu.Unlock()
		}(outboxes)
	}

	wg.Wait()

	s.log.Info(fmt.Sprintf("%s: processed %d of %d outboxes", op, count, len(outboxes)))
}

func (s *Service) processUserOutboxes(ctx context.Context, outboxes []*entity.EventOutbox) int {
	const op = "service.eventoutbox.processUserOutboxes"

	processed := 0

	for _, outbox := range outboxes {
		if outbox == nil {
			continue
		}

		if err := s.notifyGatewayService(ctx, outbox); err != nil {
			err2 := s.repo.MarkFailed(ctx, outbox.OutboxId, err.Error())
			if err2 != nil {
				s.log.Error(fmt.Sprintf("%s: failed to mark outbox failed: %v", op, err))
				return processed
			}

			s.log.Error(fmt.Sprintf("%s: failed to notify gateway service: %v", op, err))
			return processed
		}

		if err := s.repo.MarkProcessed(ctx, outbox.OutboxId); err != nil {
			s.log.Error(fmt.Sprintf("%s: failed to mark outbox processed: %v", op, err))
			return processed
		}

		processed++
	}

	return processed
}

func (s *Service) notifyGatewayService(ctx context.Context, outbox *entity.EventOutbox) error {
	const op = "service.eventoutbox.notifyGatewayService"

	param := &client.OnSubscriptionEventParam{
		SubscriptionId: outbox.SubscriptionId,
		UserId:         outbox.UserId,
		Event:          outbox.Event,
		StartDate:      outbox.StartDate,
		EndDate:        outbox.EndDate,
	}

	subInfo, err := s.subCatalogService.GetUserActiveSubscriptionInfo(ctx, outbox.UserId)
	if err != nil {
		if !errors.Is(err, service.ErrActiveSubscriptionNotFound) {
			return fmt.Errorf("%s: %w", op, err)
		}
	} else {
		limits, err := toMap(subInfo.Limits)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		cuLimitRaw, exists := limits[CuLimitName]
		if !exists {
			return fmt.Errorf("%s: cu limit not found in limits", op)
		}
		cuLimit, err := toInt64(cuLimitRaw)
		if err != nil {
			return fmt.Errorf("%s: failed to cast cu limit to int64: %w", op, err)
		}

		maxSessionsRaw, exists := limits[MaxSessionsName]
		if exists {
			maxSessions, err := toInt32(maxSessionsRaw)
			if err == nil {
				param.MaxSessions = &maxSessions
			}
		}

		param.CuLimit = &cuLimit
		param.Features = subInfo.Features
		param.Limits = subInfo.Limits
	}

	if err := s.gatewayClient.OnSubscriptionEvent(ctx, param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
