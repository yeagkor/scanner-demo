package earning

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/referral/config"
	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	db  *sql.DB
	cfg *config.Config
	log *logger.Logger

	repo           Repository
	profileService ProfileService
	authClient     service.AuthClient
}

func NewService(db *sql.DB, cfg *config.Config, log *logger.Logger,
	repo Repository, profileService ProfileService, authClient service.AuthClient) *Service {
	return &Service{
		db:             db,
		cfg:            cfg,
		log:            log,
		repo:           repo,
		profileService: profileService,
		authClient:     authClient,
	}
}

func (s *Service) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)

	s.cancel = cancel

	s.wg.Add(1)

	go s.run(ctx)
}

func (s *Service) Stop() {
	s.cancel()

	s.wg.Wait()
}

func (s *Service) CreateEarning(ctx context.Context, param *CreateParam) error {
	const op = "service.earning.CreateEarning"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	if param.PaymentAmountUSD <= 0 {
		return fmt.Errorf("%s: %w", op, service.ErrInvalidPaymentAmount)
	}

	amountUSD := (param.PaymentAmountUSD / 100) * float64(s.cfg.Percent)

	_, err := s.repo.Create(ctx, &repo.CreateEarningParam{
		ReferrerId:       param.ReferrerId,
		ReferredUserId:   param.ReferredUserId,
		PaymentId:        param.PaymentId,
		PaymentAmountUSD: param.PaymentAmountUSD,
		Percent:          s.cfg.Percent,
		AmountUSD:        amountUSD,
		AvailableAfter:   s.cfg.EarningAvailableAfter,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return nil
}

func (s *Service) GetEarningsStats(ctx context.Context, userId int64) (*EarningsStats, error) {
	const op = "service.earning.GetEarningsStats"

	stats, err := s.repo.GetUserEarningsStats(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	stats.CurrentPercent = int32(s.cfg.Percent)

	return stats, nil
}

func (s *Service) ListUserEarningsUser(ctx context.Context, userId int64, page, limit int) ([]EarningUserView, int32, error) {
	const op = "service.earning.ListUserEarningsUser"

	if err := service.ValidatePageAndLimit(page, limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	earnings, total, err := s.repo.ListUserEarningsUser(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return earnings, total, nil
}

func (s *Service) ListUserEarningsAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]EarningAdminView, int32, error) {
	const op = "service.earning.ListUserEarningsAdmin"

	if err := service.ValidatePageAndLimit(page, limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	earnings, total, err := s.repo.ListUserEarningsAdmin(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return earnings, total, nil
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

func (s *Service) run(ctx context.Context) {
	const op = "service.earning.run"

	defer s.wg.Done()

	ticker := time.NewTicker(s.cfg.CheckEarningInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info(fmt.Sprintf("%s context canceled", op))
			return
		case <-ticker.C:
			s.applyEarnings(ctx)
		}
	}
}

func (s *Service) applyEarnings(ctx context.Context) {
	const op = "service.earning.applyEarnings"

	earnings, err := s.repo.ListReadyToApply(ctx, s.cfg.CheckEarningLimit)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to get list of earnings ready to apply: %v", op, err))
		return
	}

	if len(earnings) == 0 {
		return
	}

	s.log.Info(fmt.Sprintf("%s: got %d earnings ready to apply", op, len(earnings)))

	var (
		wg      sync.WaitGroup
		count   int
		countMu sync.Mutex
	)

	for _, earning := range earnings {
		wg.Add(1)
		go func(earning entity.ReferralEarning) {
			defer wg.Done()
			err := s.applyEarning(ctx, &earning)
			if err != nil {
				s.log.Error(fmt.Sprintf("%s: failed to apply earning: %v", op, err))
			} else {
				countMu.Lock()
				count++
				countMu.Unlock()
			}
		}(earning)
	}

	wg.Wait()

	s.log.Info(fmt.Sprintf("%s: applied %d of %d earnings", op, count, len(earnings)))
}

func (s *Service) applyEarning(ctx context.Context, earning *entity.ReferralEarning) error {
	const op = "service.earning.applyEarning"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	if err := s.repo.MarkAppliedTx(ctx, tx, earning.EarningId); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	if err := s.profileService.IncreaseBalanceTx(ctx, tx, earning.ReferrerId, earning.AmountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
