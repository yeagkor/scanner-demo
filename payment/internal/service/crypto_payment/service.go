package cryptopayment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/payment/config"
	"github.com/yeagkor/scanner-demo/payment/internal/client"
	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
	paymentoutbox "github.com/yeagkor/scanner-demo/payment/internal/service/payment_outbox"
	"github.com/yeagkor/scanner-demo/payment/pkg"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	repo               Repository
	outboxService      PaymentOutboxService
	subscriptionClient service.SubscriptionClient
	authClient         service.AuthClient
	referralClient     ReferralClient

	providers map[string]ProviderSettings
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	repo Repository, outboxService PaymentOutboxService,
	subscriptionClient service.SubscriptionClient, authClient service.AuthClient,
	referralClient ReferralClient, providers map[string]ProviderSettings) *Service {
	return &Service{
		cfg:                cfg,
		log:                log,
		db:                 db,
		repo:               repo,
		outboxService:      outboxService,
		subscriptionClient: subscriptionClient,
		authClient:         authClient,
		referralClient:     referralClient,
		providers:          providers,
	}
}

func (s *Service) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel

	s.wg.Add(1)
	go s.checkPaymentsLoop(ctx)
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}

	s.wg.Wait()
}

func (s *Service) CreatePayment(ctx context.Context, param *CreatePaymentParam) (string, error) {
	const op = "service.cryptopayment.CreatePayment"

	if param == nil {
		return "", fmt.Errorf("%s: param is nil", op)
	}

	settings, exists := s.providers[param.Provider]
	if !exists {
		return "", fmt.Errorf("%s: %w", op, service.ErrInvalidProvider)
	}

	subscriptionId, price, err := s.subscriptionClient.CreatePendingSubscription(ctx, param.UserId, param.PlanPricingId)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	priceToCharge, referralDiscountPercent, err := s.resolvePriceWithReferralDiscount(ctx, param.UserId, price)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	createResult, err := settings.Provider.CreatePayment(ctx, priceToCharge)
	if err != nil {
		s.tryToCancelPendingSubscription(ctx, subscriptionId)
		return "", fmt.Errorf("%s: %w", op, err)
	}

	_, err = s.repo.Create(ctx, makeCreateParam(param, subscriptionId, priceToCharge, referralDiscountPercent, createResult))
	if err != nil {
		cancelErr := settings.Provider.CancelPayment(ctx, createResult.Uuid)
		if cancelErr != nil {
			s.log.Error(fmt.Sprintf("%s: %v", op, cancelErr))
		}
		s.tryToCancelPendingSubscription(ctx, subscriptionId)
		return "", fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	s.tryToConfirmPendingSubscription(ctx, subscriptionId)

	return createResult.Link, nil
}

func (s *Service) HandlePostback(ctx context.Context, param *HandlePostbackParam) error {
	const op = "service.cryptopayment.HandlePostback"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	settings, exists := s.providers[param.Provider]
	if !exists {
		return fmt.Errorf("%s: %w", op, service.ErrInvalidProvider)
	}

	payment, err := s.repo.GetByUuid(ctx, param.Uuid)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if err := checkPaymentStatus(payment.Status); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	result, err := settings.Provider.HandlePostback(ctx, param)
	if err != nil {
		if errors.Is(err, pkg.ErrInvalidToken) || errors.Is(err, pkg.ErrInvalidTokenUUID) {
			return service.ErrInvalidToken
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if result.Status == entity.PaymentStatusPending {
		return nil
	}

	if err := s.updatePaymentByResult(ctx, payment, result); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) ListPaymentMethods() ([]service.PaymentMethod, error) {
	const op = "service.cryptopayment.ListPaymentMethods"

	methods := make([]service.PaymentMethod, 0, len(s.providers))

	for provider := range s.providers {
		methods = append(methods, service.PaymentMethod{
			PaymentType: string(entity.PaymentTypeCrypto),
			Provider:    provider,
		})
	}

	sort.Slice(methods, func(i, j int) bool {
		return methods[i].Provider < methods[j].Provider
	})

	return methods, nil
}

func (s *Service) CheckPaymentStatusUser(ctx context.Context, paymentId, callerId int64) (entity.PaymentStatus, error) {
	const op = "service.cryptopayment.CheckPaymentStatusUser"

	payment, err := s.repo.GetById(ctx, paymentId)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if payment.UserId != callerId {
		return "", fmt.Errorf("%s: %w", op, service.ErrPaymentAccessDenied)
	}

	status, err := s.checkPaymentStatus(ctx, payment)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return status, nil
}

func (s *Service) CheckPaymentStatusAdmin(ctx context.Context, paymentId, callerId int64) (entity.PaymentStatus, error) {
	const op = "service.cryptopayment.CheckPaymentStatusAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	payment, err := s.repo.GetById(ctx, paymentId)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	status, err := s.checkPaymentStatus(ctx, payment)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return status, nil

}

func (s *Service) CancelPaymentUser(ctx context.Context, paymentId, callerId int64) error {
	const op = "service.cryptopayment.CancelPaymentUser"

	payment, err := s.repo.GetById(ctx, paymentId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if payment.UserId != callerId {
		return fmt.Errorf("%s: %w", op, service.ErrPaymentAccessDenied)
	}

	if err := s.cancelPayment(ctx, payment); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) CancelPaymentAdmin(ctx context.Context, paymentId, callerId int64) error {
	const op = "service.cryptopayment.CancelPaymentAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	payment, err := s.repo.GetById(ctx, paymentId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if err := s.cancelPayment(ctx, payment); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) checkPaymentStatus(ctx context.Context, payment *entity.CryptoPayment) (entity.PaymentStatus, error) {
	if payment.Status == entity.PaymentStatusPaid || payment.Status == entity.PaymentStatusCancelled {
		return payment.Status, nil
	}

	settings, exists := s.providers[payment.Provider]
	if !exists {
		return "", fmt.Errorf("provider from payment not found")
	}

	result, err := settings.Provider.CheckPayment(ctx, payment.Uuid)
	if err != nil {
		return "", err
	}

	if result == nil {
		return "", errors.New("result is nil")
	}

	if result.Status == entity.PaymentStatusPending {
		return entity.PaymentStatusPending, nil
	}

	if err := s.updatePaymentByResult(ctx, payment, result); err != nil {
		return "", err
	}

	return result.Status, nil
}

func (s *Service) cancelPayment(ctx context.Context, payment *entity.CryptoPayment) error {
	if payment.Status != entity.PaymentStatusPending {
		return service.ErrPaymentNotPending
	}

	settings, exists := s.providers[payment.Provider]
	if !exists {
		return fmt.Errorf("provider from payment not found")
	}

	return settings.Provider.CancelPayment(ctx, payment.Uuid)
}

func (s *Service) updatePaymentByResult(ctx context.Context, payment *entity.CryptoPayment, result *ProviderCheckPaymentResult) error {
	if result == nil {
		return errors.New("result is nil")
	}

	if result.Status == entity.PaymentStatusPending {
		return nil
	}

	if result.Status == entity.PaymentStatusPartialPaid {
		var oldAmountPaid float64
		if payment.AmountPaidUSD != nil {
			oldAmountPaid = *payment.AmountPaidUSD
		}
		if !greaterFloat(result.AmountPaidUSD, oldAmountPaid) {
			return nil
		}
	}

	if result.Status == entity.PaymentStatusPaid && result.PaidAt == nil {
		now := time.Now().UTC()
		result.PaidAt = &now
	}

	if result.Status == entity.PaymentStatusCancelled && result.CancelledAt == nil {
		now := time.Now().UTC()
		result.CancelledAt = &now
	}

	payment.Status = result.Status
	payment.ToAddress = result.ToAddress
	payment.AmountCrypto = &result.AmountCrypto
	payment.AmountToPay = &result.AmountToPay
	payment.AmountToPayUSD = &result.AmountToPayUSD
	payment.AmountPaid = &result.AmountPaid
	payment.AmountPaidUSD = &result.AmountPaidUSD
	payment.Fee = &result.Fee
	payment.ServiceFee = &result.ServiceFee
	payment.CryptoCurrency = &result.CryptoCurrency
	payment.CryptoNetwork = &result.CryptoNetwork
	payment.PaidAt = result.PaidAt
	payment.CancelledAt = result.CancelledAt
	payment.NextCheckAt = time.Now().Add(s.cfg.CheckPaymentInterval)

	return s.updatePayment(ctx, payment)
}

func (s *Service) updatePayment(ctx context.Context, payment *entity.CryptoPayment) error {
	var (
		referrerId *int64
		err        error
	)

	if payment.Status == entity.PaymentStatusPaid {
		referrerId, err = s.authClient.GetReferrerId(ctx, payment.UserId)
		if err != nil {
			return err
		}

		if payment.ReferralDiscountPercent != nil && *payment.ReferralDiscountPercent > 0 {
			if err := s.consumeRefereeClaim(ctx, payment.UserId, payment.PaymentId); err != nil {
				return err
			}
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.repo.UpdateTx(ctx, tx, payment); err != nil {
		return handleUpdateError(err)
	}

	if payment.Status == entity.PaymentStatusPaid || payment.Status == entity.PaymentStatusCancelled {
		if err := s.createSubscriptionOutbox(ctx, tx, payment); err != nil {
			return err
		}

		if payment.Status == entity.PaymentStatusPaid {
			if referrerId != nil {
				if err := s.createReferralOutbox(ctx, tx, payment, *referrerId); err != nil {
					return err
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (s *Service) resolvePriceWithReferralDiscount(ctx context.Context, userId int64, price float64) (float64, int, error) {
	claim, err := s.referralClient.GetAllocatedRefereeClaim(ctx, userId)
	if err != nil {
		if errors.Is(err, client.ErrAllocatedClaimNotFound) {
			return price, 0, nil
		}
		return 0, 0, err
	}

	if claim == nil || claim.DiscountPercent <= 0 || claim.DiscountPercent >= 100 {
		return price, 0, nil
	}

	discounted := applyReferralDiscount(price, claim.DiscountPercent)

	return discounted, claim.DiscountPercent, nil
}

func (s *Service) consumeRefereeClaim(ctx context.Context, userId, paymentId int64) error {
	return s.referralClient.ConsumeRefereeClaim(ctx, userId, paymentId)
}

func (s *Service) checkIsAdmin(ctx context.Context, userId int64) error {
	isAdmin, err := s.authClient.IsAdmin(ctx, userId)
	if err != nil {
		return err
	}

	if !isAdmin {
		return service.ErrNotAdmin
	}

	return nil
}

func (s *Service) tryToConfirmPendingSubscription(ctx context.Context, subscriptionId int64) {
	const op = "service.cryptopayment.tryToConfirmPendingSubscription"

	if err := s.subscriptionClient.ConfirmPendingSubscription(ctx, subscriptionId); err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to confirm pending subscription, err: %s", op, err.Error()))
	}
}

func (s *Service) tryToCancelPendingSubscription(ctx context.Context, subscriptionId int64) {
	const op = "service.cryptopayment.tryToCancelPendingSubscription"

	if err := s.subscriptionClient.CancelPendingSubscription(ctx, subscriptionId); err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to cancel pending subscription, err: %s", op, err.Error()))
	}
}

func (s *Service) createSubscriptionOutbox(ctx context.Context, tx *sql.Tx, payment *entity.CryptoPayment) error {
	createOutboxParam := paymentoutbox.CreateSubscriptionParam{
		PaymentId:      payment.PaymentId,
		SubscriptionId: payment.SubscriptionId,
		Event:          entity.PaymentEventSucceeded,
	}
	if payment.Status == entity.PaymentStatusCancelled {
		createOutboxParam.Event = entity.PaymentEventFailed
	}

	_, err := s.outboxService.CreateSubscriptionTx(ctx, tx, createOutboxParam)
	if err != nil {
		if !errors.Is(err, service.ErrPaymentOutboxAlreadyExists) {
			return err
		}
	}

	return nil
}

func (s *Service) createReferralOutbox(ctx context.Context, tx *sql.Tx, payment *entity.CryptoPayment, referrerId int64) error {
	createOutboxParam := paymentoutbox.CreateReferralParam{
		PaymentId:        payment.PaymentId,
		ReferrerId:       referrerId,
		ReferredUserId:   payment.UserId,
		PaymentAmountUSD: payment.Amount,
	}

	_, err := s.outboxService.CreateReferralTx(ctx, tx, createOutboxParam)
	if err != nil {
		if !errors.Is(err, service.ErrPaymentOutboxAlreadyExists) {
			return err
		}
	}

	return nil
}

func (s *Service) checkPaymentsLoop(ctx context.Context) {
	const op = "service.cryptopayment.checkPaymentsLoop"

	defer s.wg.Done()

	ticker := time.NewTicker(s.cfg.CheckPaymentTickerInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.checkPayments(ctx)
		}
	}
}

func (s *Service) checkPayments(ctx context.Context) {
	const op = "service.cryptopayment.checkPayments"

	var wg sync.WaitGroup

	for name, settings := range s.providers {
		wg.Add(1)
		go func(name string, provider PaymentProvider) {
			defer wg.Done()
			s.checkPaymentsForProvider(ctx, name, provider, settings.Cfg)
		}(name, settings.Provider)
	}

	wg.Wait()
}

func (s *Service) checkPaymentsForProvider(ctx context.Context, providerName string, provider PaymentProvider, providerCfg config.ProviderConfig) {
	const op = "service.cryptopayment.checkPaymentsForProvider"

	payments, err := s.repo.GetForCheckByProvider(ctx, providerName, providerCfg.CheckPaymentsLimit)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to get payments: %v", op, err))
		return
	}

	if len(payments) == 0 {
		return
	}

	s.log.Info(fmt.Sprintf("%s: got %d payments for %s", op, len(payments), providerName))

	paymentsForUuids := make(map[string]*entity.CryptoPayment, len(payments))
	uuids := make([]string, len(payments))
	for i := range payments {
		p := &payments[i]
		paymentsForUuids[p.Uuid] = p
		uuids[i] = p.Uuid
	}

	results, err := provider.CheckPayments(ctx, uuids)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to check payments: %v", op, err))
		return
	}

	var (
		wg          sync.WaitGroup
		count       int
		countMu     sync.Mutex
		paidCount   int
		paidCountMu sync.Mutex
	)

	for _, result := range results {
		payment, exists := paymentsForUuids[result.Uuid]
		if !exists {
			s.log.Error(fmt.Sprintf("%s: payment for uuid %s not found", op, result.Uuid))
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := s.updatePaymentByResult(ctx, payment, result)
			if err != nil {
				s.log.Error(fmt.Sprintf("%s: %v", op, err))
			} else {
				countMu.Lock()
				count++
				countMu.Unlock()
				if result.Status == entity.PaymentStatusPaid {
					paidCountMu.Lock()
					paidCount++
					paidCountMu.Unlock()
				}
			}
		}()
	}

	wg.Wait()

	s.log.Info(fmt.Sprintf("%s: payments checked for %d payments, %d paid for %s", op, count, paidCount, providerName))
}
