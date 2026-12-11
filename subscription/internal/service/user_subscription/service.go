package usersubscription

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/subscription/config"
	"github.com/yeagkor/scanner-demo/subscription/internal/client"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/repo"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
	eventoutbox "github.com/yeagkor/scanner-demo/subscription/internal/service/event_outbox"
	subcatalog "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_catalog"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	planPricingService PlanPricingService
	catalogService     SubscriptionCatalogService
	outboxService      OutboxService
	repo               Repository
	adminChecker       service.AdminChecker
	paymentClient      service.PaymentClient
	arbitrageClient    service.ArbitrageClient
	gatewayClient      GatewayClient
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	planPricingService PlanPricingService, catalogService SubscriptionCatalogService,
	outboxService OutboxService, repo Repository, adminChecker service.AdminChecker,
	paymentClient service.PaymentClient, arbitrageClient service.ArbitrageClient,
	gatewayClient GatewayClient) *Service {
	return &Service{
		cfg:                cfg,
		log:                log,
		db:                 db,
		planPricingService: planPricingService,
		catalogService:     catalogService,
		outboxService:      outboxService,
		repo:               repo,
		adminChecker:       adminChecker,
		paymentClient:      paymentClient,
		arbitrageClient:    arbitrageClient,
		gatewayClient:      gatewayClient,
	}
}

func (s *Service) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)

	s.cancel = cancel

	s.wg.Add(1)
	go s.setSubscriptionsExpiredLoop(ctx)

	s.wg.Add(1)
	go s.checkSubscriptionsLoop(ctx)
}

func (s *Service) Stop() {
	s.cancel()

	s.wg.Wait()
}

func (s *Service) GetRelation(ctx context.Context, userId, pricingId int64) (Relation, error) {
	const op = "service.usersubscription.GetNewRelationToOld"

	pricing, err := s.catalogService.GetPlanPricingWithPlan(ctx, pricingId)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if !pricing.IsActive || !pricing.Plan.IsActive {
		return "", fmt.Errorf("%s: %w", op, service.ErrSubscriptionNotActive)
	}

	relation, err := s.getSubscriptionRelation(ctx, userId, pricing)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return relation, nil
}

func (s *Service) CreatePending(ctx context.Context, param CreatePendingParam) (int64, float64, error) {
	const op = "service.usersubscription.CreatePending"

	pricing, err := s.catalogService.GetPlanPricingWithPlan(ctx, param.PricingId)
	if err != nil {
		return 0, 0, fmt.Errorf("%s: %w", op, err)
	}

	if !pricing.IsActive || !pricing.Plan.IsActive {
		return 0, 0, fmt.Errorf("%s: %w", op, service.ErrSubscriptionNotActive)
	}

	relation, err := s.getSubscriptionRelation(ctx, param.UserId, pricing)
	if err != nil {
		return 0, 0, fmt.Errorf("%s: %w", op, err)
	}

	if relation == RelationDowngrade {
		return 0, 0, fmt.Errorf("%s: %w", op, service.ErrSubscriptionDowngradeNotAllowed)
	}

	subscriptionId, err := s.repo.CreatePending(ctx, repo.CreatePendingSubscriptionParam{
		UserId:    param.UserId,
		PricingId: param.PricingId,
		PriceUSD:  pricing.PriceUSD,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return subscriptionId, pricing.PriceUSD, nil
}

func (s *Service) ConfirmPending(ctx context.Context, subscriptionId int64) error {
	const op = "service.usersubscription.ConfirmPending"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	subscription, err := s.loadSubscription(ctx, tx, subscriptionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if subscription.Status != entity.SubscriptionStatusPending &&
		subscription.Status != entity.SubscriptionStatusPaymentNotCreated {
		return fmt.Errorf("%s: %w", op, service.ErrUnexpectedSubscriptionState)
	}

	subscription.Status = entity.SubscriptionStatusWaitingForPayment

	if err := s.updateSubscription(ctx, tx, subscription); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) CancelPending(ctx context.Context, subscriptionId int64) error {
	const op = "service.usersubscription.CancelPending"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	subscription, err := s.loadSubscription(ctx, tx, subscriptionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if subscription.Status != entity.SubscriptionStatusPending {
		return fmt.Errorf("%s: %w", op, service.ErrSubscriptionNotPending)
	}

	subscription.Status = entity.SubscriptionStatusPaymentNotCreated

	if err := s.updateSubscription(ctx, tx, subscription); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) OnPaymentSucceeded(ctx context.Context, subscriptionId, paymentId int64) error {
	const op = "service.usersubscription.OnPaymentSucceeded"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	subscription, err := s.loadSubscription(ctx, tx, subscriptionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkSubscriptionStatus(subscription); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	planPricing, err := s.catalogService.GetPlanPricingWithPlan(ctx, subscription.PricingId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	relation, err := s.getSubscriptionRelation(ctx, subscription.UserId, planPricing)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	duration := time.Duration(planPricing.DurationDays) * time.Hour * 24

	if relation == RelationDowngrade {
		err = service.ErrSubscriptionDowngradeNotAllowed
	} else if relation == RelationSame {
		err = s.renewSubscriptionAndApplied(ctx, tx, subscription, paymentId, duration, planPricing.PriceUSD)
	} else if relation == RelationUpgrade {
		err = s.upgradeSubscription(ctx, tx, subscription, paymentId, duration)
	} else {
		err = s.makeSubscriptionActive(ctx, tx, subscription, paymentId, duration)
	}

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	go s.notifyArbitrageService(subscription.UserId)
	go s.notifyGatewayService(subscription.UserId)

	return nil
}

func (s *Service) OnPaymentFailed(ctx context.Context, subscriptionId, paymentId int64) error {
	const op = "service.usersubscription.OnPaymentFailed"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	subscription, err := s.loadSubscription(ctx, tx, subscriptionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkSubscriptionStatus(subscription); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	subscription.PaymentId = &paymentId
	subscription.Status = entity.SubscriptionStatusPaymentFailed

	if err := s.updateSubscription(ctx, tx, subscription); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) GrantSubscription(ctx context.Context, param GrantSubscriptionParam) error {
	const op = "service.usersubscription.GrantSubscription"

	if err := s.checkIsAdmin(ctx, param.GrantedBy); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	planPricing, err := s.catalogService.GetPlanPricingWithPlan(ctx, param.PricingId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	relation, err := s.getSubscriptionRelation(ctx, param.UserId, planPricing)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	duration := time.Duration(planPricing.DurationDays) * time.Hour * 24

	if relation == RelationDowngrade {
		err = service.ErrSubscriptionDowngradeNotAllowed
	} else if relation == RelationSame {
		err = s.renewSubscription(ctx, tx, param.UserId, duration, 0)
	} else {
		if relation == RelationUpgrade {
			err := s.markSubscriptionUpgraded(ctx, tx, param.UserId)
			if err != nil {
				return fmt.Errorf("%s: %w", op, err)
			}
		}

		_, err = s.createSubscriptionTx(ctx, tx, planPricing, CreateParam{
			UserId:    param.UserId,
			PricingId: param.PricingId,
			GrantedBy: &param.GrantedBy,
		})
	}

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	go s.notifyArbitrageService(param.UserId)
	go s.notifyGatewayService(param.UserId)

	return nil
}

func (s *Service) GrantTrial(ctx context.Context, param GrantTrialParam) (int64, error) {
	const op = "service.usersubscription.GrantTrial"

	planPricing, err := s.planPricingService.GetTrialPlanPricing(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	_, err = s.loadUserActiveSubscription(ctx, tx, param.UserId)
	if err == nil {
		return 0, fmt.Errorf("%s: %w", op, service.ErrAlreadyHasActiveSubscription)
	}
	if !errors.Is(err, service.ErrActiveSubscriptionNotFound) {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	duration := time.Duration(planPricing.DurationDays) * time.Hour * 24

	startDate := time.Now().UTC()
	endDate := startDate.Add(duration)

	subscriptionId, err := s.repo.CreateTx(ctx, tx, repo.CreateSubscriptionParam{
		UserId:    param.UserId,
		PricingId: planPricing.PricingId,
		IsTrial:   true,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	err = s.outboxService.CreateOutboxTx(ctx, tx, &eventoutbox.CreateOutboxParam{
		SubscriptionId: subscriptionId,
		UserId:         param.UserId,
		Event:          entity.OutboxEventCreated,
		StartDate:      &startDate,
		EndDate:        &endDate,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	go s.notifyArbitrageService(param.UserId)
	go s.notifyGatewayService(param.UserId)

	return subscriptionId, nil
}

func (s *Service) Get(ctx context.Context, subscriptionId, callerId int64) (*entity.UserSubscription, error) {
	const op = "service.usersubscription.Get"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	subscription, err := s.repo.GetById(ctx, subscriptionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return subscription, nil
}

func (s *Service) Update(ctx context.Context, param UpdateParam) error {
	const op = "service.usersubscription.Update"

	if err := validateUpdateSubscriptionParam(param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, param.UpdatedBy); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	subscription, err := s.loadSubscription(ctx, tx, param.SubscriptionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if subscription.Status == entity.SubscriptionStatusPending {
		return fmt.Errorf("%s: %w", op, service.ErrSubscriptionPending)
	}
	if subscription.Status == entity.SubscriptionStatusWaitingForPayment {
		return fmt.Errorf("%s: %w", op, service.ErrSubscriptionWaitingForPayment)
	}

	if err := s.updateSubscriptionByParam(ctx, tx, subscription, param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	go s.notifyArbitrageService(subscription.UserId)
	go s.notifyGatewayService(subscription.UserId)

	return nil
}

func (s *Service) getSubscriptionRelation(ctx context.Context, userId int64, pricing *subcatalog.PlanPricingAdminView) (Relation, error) {
	activeSub, err := s.catalogService.GetUserActiveSubscription(ctx, userId)
	if err != nil {
		if errors.Is(err, service.ErrActiveSubscriptionNotFound) {
			return RelationNone, nil
		}
		return "", err
	}

	if pricing.Plan.Tier < activeSub.Pricing.Plan.Tier {
		return RelationDowngrade, nil
	}
	if pricing.Plan.Tier > activeSub.Pricing.Plan.Tier {
		return RelationUpgrade, nil
	}

	return RelationSame, nil
}

func (s *Service) createSubscriptionTx(ctx context.Context, tx *sql.Tx,
	planPricing *subcatalog.PlanPricingAdminView, param CreateParam) (int64, error) {

	duration := time.Duration(planPricing.DurationDays) * time.Hour * 24
	startDate := time.Now().UTC()
	endDate := startDate.Add(duration)

	subscriptionId, err := s.repo.CreateTx(ctx, tx, repo.CreateSubscriptionParam{
		UserId:    param.UserId,
		PricingId: param.PricingId,
		GrantedBy: param.GrantedBy,
		UpdatedBy: param.GrantedBy,
		IsTrial:   planPricing.Type == entity.PricingTypeTrial,
		PriceUSD:  planPricing.PriceUSD,
		StartDate: startDate,
		EndDate:   endDate,
	})

	if err != nil {
		return 0, handleCreateError(err)
	}

	err = s.outboxService.CreateOutboxTx(ctx, tx, &eventoutbox.CreateOutboxParam{
		SubscriptionId: subscriptionId,
		UserId:         param.UserId,
		Event:          entity.OutboxEventCreated,
		StartDate:      &startDate,
		EndDate:        &endDate,
	})
	if err != nil {
		return 0, err
	}

	return subscriptionId, nil
}

func (s *Service) loadSubscription(ctx context.Context, tx *sql.Tx, subscriptionId int64) (*entity.UserSubscription, error) {
	subscription, err := s.repo.GetByIdTx(ctx, tx, subscriptionId)
	if err != nil {
		return nil, handleGetError(err)
	}

	return subscription, nil
}

func (s *Service) loadUserActiveSubscription(ctx context.Context, tx *sql.Tx, userId int64) (*entity.UserSubscription, error) {
	subscription, err := s.repo.GetActiveByUserIdTx(ctx, tx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrActiveSubscriptionNotFound) {
			return nil, service.ErrActiveSubscriptionNotFound
		}
		return nil, err
	}

	return subscription, nil
}

func (s *Service) checkSubscriptionStatus(subscription *entity.UserSubscription) error {
	if subscription.Status == entity.SubscriptionStatusPending ||
		subscription.Status == entity.SubscriptionStatusPaymentNotCreated ||
		subscription.Status == entity.SubscriptionStatusWaitingForPayment {
		return nil
	}

	switch subscription.Status {
	case entity.SubscriptionStatusApplied:
		return service.ErrSubscriptionApplied
	case entity.SubscriptionStatusUpgraded:
		return service.ErrSubscriptionUpgraded
	case entity.SubscriptionStatusActive:
		return service.ErrSubscriptionAlreadyActive
	case entity.SubscriptionStatusCancelled:
		if subscription.CancellationReason != nil {
			return fmt.Errorf("%w: %s", service.ErrSubscriptionCancelled, *subscription.CancellationReason)
		}
		return service.ErrSubscriptionCancelled
	case entity.SubscriptionStatusExpired:
		return service.ErrSubscriptionExpired
	case entity.SubscriptionStatusPaymentFailed:
		return service.ErrSubscriptionPaymentFailed
	default:
		return fmt.Errorf("unepxected subscription status: %s", subscription.Status)
	}
}

func (s *Service) makeSubscriptionActive(ctx context.Context, tx *sql.Tx,
	subscription *entity.UserSubscription, paymentId int64, duration time.Duration) error {
	start := time.Now().UTC()
	end := start.Add(duration)

	subscription.PaymentId = &paymentId
	subscription.Status = entity.SubscriptionStatusActive
	subscription.StartDate = &start
	subscription.EndDate = &end

	if err := s.updateSubscription(ctx, tx, subscription); err != nil {
		return err
	}

	return s.outboxService.CreateOutboxTx(ctx, tx, &eventoutbox.CreateOutboxParam{
		SubscriptionId: subscription.SubscriptionId,
		UserId:         subscription.UserId,
		Event:          entity.OutboxEventCreated,
		StartDate:      &start,
		EndDate:        &end,
	})
}

func (s *Service) renewSubscriptionAndApplied(ctx context.Context, tx *sql.Tx,
	subscription *entity.UserSubscription, paymentId int64, duration time.Duration, priceUSD float64) error {
	const op = "service.usersubscription.renewSubscriptionAndApplied"

	if err := s.renewSubscription(ctx, tx, subscription.UserId, duration, priceUSD); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	subscription.PaymentId = &paymentId
	subscription.Status = entity.SubscriptionStatusApplied

	if err := s.updateSubscription(ctx, tx, subscription); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) renewSubscription(ctx context.Context, tx *sql.Tx, userId int64, duration time.Duration, priceUSD float64) error {
	activeSub, err := s.loadUserActiveSubscription(ctx, tx, userId)
	if err != nil {
		return err
	}

	base := time.Now().UTC()
	if activeSub.EndDate != nil && activeSub.EndDate.After(base) {
		base = *activeSub.EndDate
	}
	newEndDate := base.Add(duration)
	activeSub.EndDate = &newEndDate
	activeSub.PriceUSD += priceUSD

	if err := s.updateSubscription(ctx, tx, activeSub); err != nil {
		return err
	}

	return s.outboxService.CreateOutboxTx(ctx, tx, &eventoutbox.CreateOutboxParam{
		SubscriptionId: activeSub.SubscriptionId,
		UserId:         userId,
		Event:          entity.OutboxEventUpdated,
		StartDate:      activeSub.StartDate,
		EndDate:        &newEndDate,
	})
}

func (s *Service) upgradeSubscription(ctx context.Context, tx *sql.Tx, subscription *entity.UserSubscription, paymentId int64, duration time.Duration) error {
	const op = "service.usersubscription.upgradeSubscription"

	if err := s.markSubscriptionUpgraded(ctx, tx, subscription.UserId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.makeSubscriptionActive(ctx, tx, subscription, paymentId, duration); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) markSubscriptionUpgraded(ctx context.Context, tx *sql.Tx, userId int64) error {
	activeSub, err := s.loadUserActiveSubscription(ctx, tx, userId)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	activeSub.Status = entity.SubscriptionStatusUpgraded
	activeSub.CancelledAt = &now

	if err := s.updateSubscription(ctx, tx, activeSub); err != nil {
		return err
	}

	return s.outboxService.CreateOutboxTx(ctx, tx, &eventoutbox.CreateOutboxParam{
		SubscriptionId: activeSub.SubscriptionId,
		UserId:         userId,
		Event:          entity.OutboxEventCancelled,
	})
}

func (s *Service) updateSubscriptionByParam(ctx context.Context, tx *sql.Tx,
	subscription *entity.UserSubscription, param UpdateParam) error {

	outboxParam := &eventoutbox.CreateOutboxParam{
		SubscriptionId: subscription.SubscriptionId,
		UserId:         subscription.UserId,
		Event:          entity.OutboxEventUpdated,
		StartDate:      subscription.StartDate,
		EndDate:        subscription.EndDate,
	}

	subscription.UpdatedBy = &param.UpdatedBy

	now := time.Now().UTC()

	if param.Status != nil {
		subscription.Status = entity.SubscriptionStatus(*param.Status)
		if *param.Status == string(entity.SubscriptionStatusCancelled) {

			subscription.CancelledAt = &now
			subscription.CancellationReason = param.CancellationReason

			outboxParam.Event = entity.OutboxEventCancelled
		} else {
			subscription.CancelledAt = nil
			subscription.CancellationReason = nil

			if *param.Status == string(entity.SubscriptionStatusActive) {
				if subscription.StartDate == nil {
					subscription.StartDate = &now
					outboxParam.StartDate = subscription.StartDate
				}
				if subscription.EndDate == nil && param.EndDate == nil {
					planPricing, err := s.catalogService.GetPlanPricingWithPlan(ctx, subscription.PricingId)
					if err != nil {
						return err
					}

					duration := time.Duration(planPricing.DurationDays) * time.Hour * 24
					endDate := subscription.StartDate.Add(duration)
					subscription.EndDate = &endDate
					outboxParam.EndDate = subscription.EndDate
				}
			}
		}
	}

	if param.EndDate != nil {
		if subscription.StartDate != nil {
			if param.EndDate.Before(*subscription.StartDate) {
				return service.ErrInvalidEndDate
			}
		}

		subscription.EndDate = param.EndDate

		outboxParam.EndDate = param.EndDate
	}

	if err := s.updateSubscription(ctx, tx, subscription); err != nil {
		return err
	}

	return s.outboxService.CreateOutboxTx(ctx, tx, outboxParam)
}

func (s *Service) updateSubscription(ctx context.Context, tx *sql.Tx, subscription *entity.UserSubscription) error {
	err := s.repo.UpdateTx(ctx, tx, subscription)
	if err != nil {
		return handleUpdateError(err)
	}

	return nil
}

func (s *Service) notifyArbitrageService(userId int64) {
	const op = "service.usersubscription.notifyArbitrageService"

	err := s.arbitrageClient.OnUserSubscriptionUpdate(context.Background(), userId)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}
}

func (s *Service) notifyGatewayService(userId int64) {
	const op = "service.usersubscription.notifyGatewayService"

	err := s.gatewayClient.OnUserSubscriptionChanged(context.Background(), userId)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}
}

func (s *Service) checkIsAdmin(ctx context.Context, userId int64) error {
	isAdmin, err := s.adminChecker.IsAdmin(ctx, userId)
	if err != nil {
		if errors.Is(err, client.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		return err
	}

	if !isAdmin {
		return service.ErrNotAdmin
	}

	return nil
}

func (s *Service) setSubscriptionsExpiredLoop(ctx context.Context) {
	const op = "service.usersubscription.setSubscriptionsExpiredLoop"

	defer s.wg.Done()

	s.setSubscriptionsExpired(ctx)

	ticker := time.NewTicker(s.cfg.UpdateSubscriptionStatusInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info(fmt.Sprintf("%s context cancelled", op))
			return
		case <-ticker.C:
			s.setSubscriptionsExpired(ctx)
		}
	}
}

func (s *Service) checkSubscriptionsLoop(ctx context.Context) {
	const op = "service.usersubscription.checkSubscriptionsLoop"

	defer s.wg.Done()

	s.checkSubscriptions(ctx)

	ticker := time.NewTicker(s.cfg.CheckSubscriptionInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info(fmt.Sprintf("%s context cancelled", op))
			return
		case <-ticker.C:
			s.checkSubscriptions(ctx)
		}
	}
}

func (s *Service) setSubscriptionsExpired(ctx context.Context) {
	const op = "service.usersubscription.setSubscriptionsExpired"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
		return
	}
	defer tx.Rollback()

	subIds, userIds, err := s.repo.SetExpiredTx(ctx, tx)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
		return
	}

	if len(subIds) == 0 {
		return
	}
	if len(subIds) != len(userIds) {
		s.log.Error(fmt.Sprintf("%s: subIds len(%d) doesnt equal userIds len(%d)", op, len(subIds), len(userIds)))
		return
	}

	for i := range subIds {
		err = s.outboxService.CreateOutboxTx(ctx, tx, &eventoutbox.CreateOutboxParam{
			SubscriptionId: subIds[i],
			UserId:         userIds[i],
			Event:          entity.OutboxEventExpired,
		})
		if err != nil {
			s.log.Error(fmt.Sprintf("%s: %v", op, err))
			return
		}
	}

	if err = tx.Commit(); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
		return
	}

	s.log.Info(fmt.Sprintf("%s: set expired %d subscriptions", op, len(subIds)))
}

func (s *Service) checkSubscriptions(ctx context.Context) {
	const op = "service.usersubscription.checkSubscriptions"

	subscriptions, err := s.repo.GetForCheck(ctx, s.cfg.CheckPause, s.cfg.CheckLimit)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to get subscriptions for check: %s", op, err.Error()))
		return
	}

	if len(subscriptions) == 0 {
		return
	}

	s.log.Info(fmt.Sprintf("%s: got %d subscriptions for check", op, len(subscriptions)))

	var (
		wg      sync.WaitGroup
		count   int
		countMu sync.Mutex
	)

	for _, subscription := range subscriptions {
		wg.Add(1)
		go func(subscriptionId int64) {
			defer wg.Done()
			err := s.checkSubscription(ctx, subscriptionId)
			if err != nil {
				s.log.Error(fmt.Sprintf("%s: failed to check subscription: %s", op, err.Error()))
			} else {
				countMu.Lock()
				count++
				countMu.Unlock()
			}
		}(subscription.SubscriptionId)
	}

	wg.Wait()

	s.log.Info(fmt.Sprintf("%s: checked %d subscriptions", op, count))
}

func (s *Service) checkSubscription(ctx context.Context, subscriptionId int64) error {
	const op = "service.usersubscription.checkSubscription"

	exists, err := s.paymentClient.HasPaymentForSubscription(ctx, subscriptionId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if exists {
		err = s.ConfirmPending(ctx, subscriptionId)
	} else {
		err = s.CancelPending(ctx, subscriptionId)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
