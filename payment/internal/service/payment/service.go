package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/repo"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
	cryptopayment "github.com/yeagkor/scanner-demo/payment/internal/service/crypto_payment"
	paymentoutbox "github.com/yeagkor/scanner-demo/payment/internal/service/payment_outbox"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	db   *sql.DB
	repo Repository

	cryptoService *cryptopayment.Service
	outboxService *paymentoutbox.Service

	authClient service.AuthClient

	lastPaymentAt map[int64]time.Time
	mu            sync.Mutex
}

func NewService(db *sql.DB, repo Repository, cryptoService *cryptopayment.Service,
	outboxService *paymentoutbox.Service, authClient service.AuthClient) *Service {
	return &Service{
		db:            db,
		repo:          repo,
		cryptoService: cryptoService,
		outboxService: outboxService,
		authClient:    authClient,
		lastPaymentAt: make(map[int64]time.Time),
	}
}

func (s *Service) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel

	s.wg.Add(1)
	go s.cleanupLoop(ctx)
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}

	s.wg.Wait()
}

func (s *Service) CreatePayment(ctx context.Context, param *CreatePaymentParam) (string, error) {
	const op = "service.payment.CreatePayment"

	if err := validatePaymentType(param.PaymentType); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if err := s.repo.CheckActivePayment(ctx, param.UserId); err != nil {
		if errors.Is(err, repo.ErrUserHasActivePayment) {
			return "", fmt.Errorf("%s: %w", op, service.ErrUserHasActivePayment)
		}

		return "", fmt.Errorf("%s: %w", op, err)
	}

	s.mu.Lock()
	lastPaymentAt, exists := s.lastPaymentAt[param.UserId]
	s.mu.Unlock()

	now := time.Now().UTC()
	if exists && now.Sub(lastPaymentAt) < CreatePaymentPause {
		return "", fmt.Errorf("%s: %w", op, service.ErrCreatePaymentTooFrequently)
	}

	if param.PaymentType == string(entity.PaymentTypeCrypto) {
		link, err := s.cryptoService.CreatePayment(ctx, &cryptopayment.CreatePaymentParam{
			UserId:        param.UserId,
			PlanPricingId: param.PlanPricingId,
			Provider:      param.Provider,
		})
		if err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}

		s.mu.Lock()
		s.lastPaymentAt[param.UserId] = time.Now().UTC()
		s.mu.Unlock()

		return link, nil
	}

	return "", fmt.Errorf("%s: %w", op, service.ErrInvalidPaymentType)
}

func (s *Service) HandlePostback(ctx context.Context, param *HandlePostbackParam) error {
	if err := validatePaymentType(param.PaymentType); err != nil {
		return err
	}

	if param.PaymentType == string(entity.PaymentTypeCrypto) {
		return s.cryptoService.HandlePostback(ctx, &cryptopayment.HandlePostbackParam{
			Provider:       param.Provider,
			Uuid:           param.Uuid,
			ToAddress:      param.ToAddress,
			Token:          param.Token,
			Status:         param.Status,
			AmountCrypto:   param.AmountCrypto,
			AmountToPay:    param.AmountToPay,
			AmountToPayUSD: param.AmountToPayUSD,
			AmountPaid:     param.AmountPaid,
			AmountPaidUSD:  param.AmountPaidUSD,
			Fee:            param.Fee,
			ServiceFee:     param.ServiceFee,
			CryptoCurrency: param.CryptoCurrency,
			CryptoNetwork:  param.CryptoNetwork,
			FinishedAt:     param.FinishedAt,
		})
	}

	return service.ErrInvalidPaymentType
}

func (s *Service) ListPaymentMethods(ctx context.Context) ([]service.PaymentMethod, error) {
	cryptoMethods, err := s.cryptoService.ListPaymentMethods()
	if err != nil {
		return nil, err
	}

	methods := make([]service.PaymentMethod, len(cryptoMethods))

	copy(methods, cryptoMethods)

	return methods, nil
}

func (s *Service) CheckPaymentStatusUser(ctx context.Context, param CheckPaymentStatusParam) (entity.PaymentStatus, error) {
	const op = "service.payment.CheckPaymentStatusUser"

	paymentType, err := s.getPaymentType(ctx, param.PaymentId)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if paymentType == entity.PaymentTypeCrypto {
		return s.cryptoService.CheckPaymentStatusUser(ctx, param.PaymentId, param.CallerId)
	}

	return "", service.ErrInvalidPaymentType
}

func (s *Service) CheckPaymentStatusAdmin(ctx context.Context, param CheckPaymentStatusParam) (entity.PaymentStatus, error) {
	const op = "service.payment.CheckPaymentStatusAdmin"

	paymentType, err := s.getPaymentType(ctx, param.PaymentId)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if paymentType == entity.PaymentTypeCrypto {
		return s.cryptoService.CheckPaymentStatusAdmin(ctx, param.PaymentId, param.CallerId)
	}

	return "", service.ErrInvalidPaymentType
}

func (s *Service) ListUserPaymentsForUser(ctx context.Context, userId int64, page, limit int) ([]PaymentUserView, int32, error) {
	const op = "service.payment.ListUserPaymentsForUser"

	if err := validateLimit(limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	payments, total, err := s.repo.GetUserPaymentsForUser(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return payments, total, nil
}

func (s *Service) ListUserPaymentsForAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]PaymentAdminView, int32, error) {
	const op = "service.payment.ListUserPaymentsForAdmin"

	if err := validateLimit(limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	payments, total, err := s.repo.GetUserPaymentsForAdmin(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return payments, total, nil
}

func (s *Service) CancelPaymentUser(ctx context.Context, paymentId, callerId int64) error {
	const op = "service.payment.CancelPaymentUser"

	payment, err := s.getPayment(ctx, paymentId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if payment.UserId != callerId {
		return fmt.Errorf("%s: %w", op, service.ErrPaymentAccessDenied)
	}

	if payment.Type == entity.PaymentTypeCrypto {
		if err := s.cryptoService.CancelPaymentUser(ctx, paymentId, callerId); err != nil {
			return err
		}
	} else {
		return service.ErrInvalidPaymentType
	}

	if err := s.cancelPayment(ctx, payment); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) CancelPaymentAdmin(ctx context.Context, paymentId, callerId int64) error {
	const op = "service.payment.CancelPaymentAdmin"

	payment, err := s.getPayment(ctx, paymentId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if payment.Type == entity.PaymentTypeCrypto {
		if err := s.cryptoService.CancelPaymentAdmin(ctx, paymentId, callerId); err != nil {
			return err
		}
	} else {
		return service.ErrInvalidPaymentType
	}

	if err := s.cancelPayment(ctx, payment); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) HasPaymentForSubscription(ctx context.Context, subscriptionId int64) (bool, error) {
	const op = "service.payment.HasPaymentForSubscription"

	exists, err := s.repo.HasPaymentForSubscription(ctx, subscriptionId)
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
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

func (s *Service) getPaymentType(ctx context.Context, paymentId int64) (entity.PaymentType, error) {
	paymentType, err := s.repo.GetPaymentType(ctx, paymentId)
	if err != nil {
		if errors.Is(err, repo.ErrPaymentNotFound) {
			return "", service.ErrPaymentNotFound
		}
		return "", err
	}

	return paymentType, nil
}

func (s *Service) getPayment(ctx context.Context, paymentId int64) (*entity.Payment, error) {
	payment, err := s.repo.GetPayment(ctx, paymentId)
	if err != nil {
		if errors.Is(err, repo.ErrPaymentNotFound) {
			return nil, service.ErrPaymentNotFound
		}
		return nil, err
	}

	return payment, nil
}

func (s *Service) cancelPayment(ctx context.Context, payment *entity.Payment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.repo.CancelPaymentTx(ctx, tx, payment.PaymentId); err != nil {
		if errors.Is(err, repo.ErrPaymentNotFound) {
			return service.ErrPaymentNotFound
		}
		if errors.Is(err, repo.ErrPaymentNotPending) {
			return service.ErrPaymentNotPending
		}

		return err
	}

	if err := s.createSubscriptionOutbox(ctx, tx, payment); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (s *Service) createSubscriptionOutbox(ctx context.Context, tx *sql.Tx, payment *entity.Payment) error {
	createOutboxParam := paymentoutbox.CreateSubscriptionParam{
		PaymentId:      payment.PaymentId,
		SubscriptionId: payment.SubscriptionId,
		Event:          entity.PaymentEventFailed,
	}

	if payment.Status == entity.PaymentStatusPaid {
		createOutboxParam.Event = entity.PaymentEventSucceeded
	}

	_, err := s.outboxService.CreateSubscriptionTx(ctx, tx, createOutboxParam)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) cleanupLoop(ctx context.Context) {
	const op = "service.payment.cleanupLoop"

	defer s.wg.Done()

	ticker := time.NewTicker(CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now().UTC()

			s.mu.Lock()
			for userId, lastPaymentAt := range s.lastPaymentAt {
				if now.Sub(lastPaymentAt) > CreatePaymentPause {
					delete(s.lastPaymentAt, userId)
				}
			}
			s.mu.Unlock()
		}
	}
}
