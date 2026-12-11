package withdrawal

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/referral/config"
	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
)

type Service struct {
	db  *sql.DB
	cfg *config.Config
	log *logger.Logger

	repo           Repository
	profileService ProfileService
	authClient     AuthClient
}

func NewService(db *sql.DB, cfg *config.Config, log *logger.Logger,
	repo Repository, profileService ProfileService, authClient AuthClient) *Service {
	return &Service{
		db:             db,
		cfg:            cfg,
		log:            log,
		repo:           repo,
		profileService: profileService,
		authClient:     authClient,
	}
}

func (s *Service) CreateWithdrawal(ctx context.Context, param *CreateWithdrawalParam) (int64, error) {
	const op = "service.withdrawal.CreateWithdrawal"

	if param == nil {
		return 0, fmt.Errorf("%s: param is nil", op)
	}

	if err := validateAmountUSD(param.AmountUSD, s.cfg.MinWithdrawalAmountUSD, s.cfg.MaxWithdrawalAmountUSD); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if _, exists := validWithdrawalMethods[param.Method]; !exists {
		return 0, fmt.Errorf("%s: %w", op, service.ErrInvalidWithdrawalMethod)
	}

	if err := s.authClient.ValidateTotpCode(ctx, param.ReferrerId, param.TotpCode); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	if err := s.profileService.DeductBalanceTx(ctx, tx, param.ReferrerId, param.AmountUSD); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	var withdrawalId int64
	if param.Method == entity.WithdrawalMethodCrypto {
		withdrawalId, err = s.createCryptoWithdrawal(ctx, tx, param)
	} else {
		return 0, fmt.Errorf("%s: %w", op, service.ErrInvalidWithdrawalMethod)
	}

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawalId, nil
}

func (s *Service) GetWithdrawalInfo(ctx context.Context) (*WithdrawalInfo, error) {
	const op = "service.withdrawal.GetWithdrawalInfo"

	return &WithdrawalInfo{
		MinWithdrawalAmount: s.cfg.MinWithdrawalAmountUSD,
		MaxWithdrawalAmount: s.cfg.MaxWithdrawalAmountUSD,
		CryptoMethods:       deepCopyCryptoMethods(s.cfg.WithdrawalNetworksByCoin),
	}, nil
}

func (s *Service) ListUserWithdrawalsUser(ctx context.Context, userId int64, page, limit int) ([]WithdrawalUserView, int32, error) {
	const op = "service.withdrawal.ListUserWithdrawalsUser"

	if err := service.ValidatePageAndLimit(page, limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	withdrawals, total, err := s.repo.ListUserWithdrawalsUser(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawals, total, nil
}

func (s *Service) ListUserWithdrawalsAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]WithdrawalAdminView, int32, error) {
	const op = "service.withdrawal.ListUserWithdrawalsAdmin"

	if err := service.ValidatePageAndLimit(page, limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	withdrawals, total, err := s.repo.ListUserWithdrawalsAdmin(ctx, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawals, total, nil
}

func (s *Service) ListCreatedWithdrawals(ctx context.Context, callerId int64, page, limit int) ([]WithdrawalAdminView, int32, error) {
	const op = "service.withdrawal.ListCreatedWithdrawals"

	if err := service.ValidatePageAndLimit(page, limit); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	offset := (page - 1) * limit

	withdrawals, total, err := s.repo.ListCreatedWithdrawals(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawals, total, nil
}

func (s *Service) ConfirmWithdrawal(ctx context.Context, param *ConfirmWithdrawalParam) error {
	const op = "service.withdrawal.ConfirmWithdrawal"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	if err := s.checkIsAdmin(ctx, param.CallerId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	withdrawal, err := s.repo.GetTx(ctx, tx, param.WithdrawalId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if withdrawal.Status != entity.WithdrawalStatusProcessing {
		return fmt.Errorf("%s: %w", op, service.ErrWithdrawalStatusNotProcessing)
	}

	if withdrawal.Method == entity.WithdrawalMethodCrypto {
		err = s.getAndUpdateCryptoWithdrawal(ctx, tx, param)
	} else {
		return fmt.Errorf("%s: %w", op, service.ErrInvalidWithdrawalMethod)
	}

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	now := time.Now().UTC()
	withdrawal.ProcessedBy = &param.CallerId
	withdrawal.Status = entity.WithdrawalStatusCompleted
	withdrawal.CompletedAt = &now

	if err := s.repo.UpdateTx(ctx, tx, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	if err := s.profileService.IncreaseTotalWithdrawn(ctx, tx, withdrawal.ReferrerId, withdrawal.AmountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) CancelWithdrawalUser(ctx context.Context, withdrawalId, callerId int64) error {
	const op = "service.withdrawal.CancelWithdrawalUser"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	withdrawal, err := s.repo.GetTx(ctx, tx, withdrawalId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if withdrawal.ReferrerId != callerId {
		return fmt.Errorf("%s: %w", op, service.ErrWithdrawalAccessDenied)
	}

	if withdrawal.Status != entity.WithdrawalStatusCreated {
		return fmt.Errorf("%s: %w", op, service.ErrWithdrawalStatusNotCreated)
	}

	now := time.Now().UTC()
	withdrawal.ProcessedBy = &callerId
	withdrawal.Status = entity.WithdrawalStatusCancelled
	withdrawal.CancelledAt = &now

	if err := s.repo.UpdateTx(ctx, tx, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	if err := s.profileService.RefundBalanceTx(ctx, tx, withdrawal.ReferrerId, withdrawal.AmountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) CancelWithdrawalAdmin(ctx context.Context, param *CancelWithdrawalParam) error {
	const op = "service.withdrawal.CancelWithdrawalAdmin"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	if err := s.checkIsAdmin(ctx, param.CallerId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	withdrawal, err := s.repo.GetTx(ctx, tx, param.WithdrawalId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if withdrawal.Status != entity.WithdrawalStatusProcessing {
		return fmt.Errorf("%s: %w", op, service.ErrWithdrawalStatusNotProcessing)
	}

	now := time.Now().UTC()
	withdrawal.ProcessedBy = &param.CallerId
	withdrawal.Status = entity.WithdrawalStatusCancelled
	withdrawal.CancelledAt = &now
	withdrawal.CancellationReason = param.CancellationReason

	if err := s.repo.UpdateTx(ctx, tx, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	if err := s.profileService.RefundBalanceTx(ctx, tx, withdrawal.ReferrerId, withdrawal.AmountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) MarkWithdrawalProcessing(ctx context.Context, withdrawalId, callerId int64) error {
	const op = "service.withdrawal.MarkWithdrawalProcessing"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	withdrawal, err := s.repo.GetTx(ctx, tx, withdrawalId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if withdrawal.Status != entity.WithdrawalStatusCreated {
		return fmt.Errorf("%s: %w", op, service.ErrWithdrawalStatusNotCreated)
	}

	withdrawal.ProcessedBy = &callerId
	withdrawal.Status = entity.WithdrawalStatusProcessing

	if err := s.repo.UpdateTx(ctx, tx, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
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

func (s *Service) createCryptoWithdrawal(ctx context.Context, tx *sql.Tx, param *CreateWithdrawalParam) (int64, error) {
	if param.CryptoDetails == nil {
		return 0, service.ErrNilDetails
	}

	networks, exists := s.cfg.WithdrawalNetworksByCoin[param.CryptoDetails.CryptoCurrency]
	if !exists {
		return 0, service.ErrUnsupportedCryptoCurrency
	}

	if !contains(networks, param.CryptoDetails.CryptoNetwork) {
		return 0, service.ErrUnsupportedCryptoNetwork
	}

	withdrawalId, err := s.repo.CreateCryptoTx(ctx, tx, &repo.CreateCryptoWithdrawalParam{
		ReferrerId:     param.ReferrerId,
		AmountUSD:      param.AmountUSD,
		CryptoCurrency: param.CryptoDetails.CryptoCurrency,
		CryptoNetwork:  param.CryptoDetails.CryptoNetwork,
		ToAddress:      param.CryptoDetails.ToAddress,
	})
	if err != nil {
		return 0, handleCreateError(err)
	}

	return withdrawalId, nil
}

func (s *Service) getAndUpdateCryptoWithdrawal(ctx context.Context, tx *sql.Tx, param *ConfirmWithdrawalParam) error {
	if param.CryptoDetails == nil {
		return service.ErrNilDetails
	}

	withdrawal, err := s.repo.GetCryptoTx(ctx, tx, param.WithdrawalId)
	if err != nil {
		return handleGetError(err)
	}

	withdrawal.AmountCrypto = &param.CryptoDetails.AmountCrypto
	withdrawal.FeeCrypto = &param.CryptoDetails.FeeCrypto

	if err := s.repo.UpdateCryptoTx(ctx, tx, withdrawal); err != nil {
		return handleUpdateError(err)
	}

	return nil
}
