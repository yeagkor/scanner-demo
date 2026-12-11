package twofa

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	emailpkg "github.com/yeagkor/scanner-demo/auth/pkg/email"
	"github.com/yeagkor/scanner-demo/auth/pkg/totp"
	"github.com/yeagkor/scanner-demo/internal/logger"
)

type Service struct {
	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	totpEnablingRepo  TotpEnablingRepository
	totpDisablingRepo TotpDisablingRepository
	userRepo          UserRepository

	totpWorker    TotpWorker
	encryptWorker EncryptWorker
	emailWorker   EmailWorker

	userService UserService
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	totpEnablingRepo TotpEnablingRepository, totpDisablingRepo TotpDisablingRepository, userRepo UserRepository,
	totpWorker TotpWorker, encryptWorker EncryptWorker, emailWorker EmailWorker, userService UserService) *Service {
	return &Service{
		cfg:               cfg,
		log:               log,
		db:                db,
		totpEnablingRepo:  totpEnablingRepo,
		totpDisablingRepo: totpDisablingRepo,
		userRepo:          userRepo,
		totpWorker:        totpWorker,
		encryptWorker:     encryptWorker,
		emailWorker:       emailWorker,
		userService:       userService,
	}
}

func (s *Service) StartEnableTotp(ctx context.Context, userId int64) (*StartEnableTotpResp, error) {
	const op = "service.twofa.StartEnableTotp"

	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if user.TotpEnabled {
		return nil, fmt.Errorf("%s: %w", op, service.ErrTotpAlreadyEnabled)
	}

	totpSecret, totpURL, err := s.totpWorker.GenerateSecret(s.cfg.PendingTotpEnabling.Issuer, user.Email)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	secretEncrypted, err := s.encryptWorker.Encrypt(totpSecret)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	confirmationCode, err := service.GenerateConfirmationCode(s.cfg.PendingTotpEnabling.CodeLength)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	codeExpiresAt := time.Now().UTC().Add(s.cfg.PendingTotpEnabling.CodeTTL)
	expiresAt := time.Now().UTC().Add(s.cfg.PendingTotpEnabling.Ttl)

	param := &repo.CreateTotpEnablingParam{
		UserId:           userId,
		TotpSecret:       secretEncrypted,
		ConfirmationCode: confirmationCode,
		CodeExpiresAt:    codeExpiresAt,
		ExpiresAt:        expiresAt,
	}

	enablingId, err := s.totpEnablingRepo.Create(ctx, param)
	if err != nil {
		if !errors.Is(err, repo.ErrUserHasActiveTotpEnabling) {
			return nil, fmt.Errorf("%s: %w", op, handleEnableCreateError(err))
		}

		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()

		activeEnabling, err := s.totpEnablingRepo.GetUserActiveTx(ctx, tx, userId)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, handleEnableGetError(err))
		}

		pendingResult, err := s.ensureTotpEnablingActive(ctx, tx, activeEnabling)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if pendingResult == service.PendingActive {
			resp, err := s.makeStartEnableTotpResp(activeEnabling, user.Email)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}

			return resp, nil
		}

		enablingId, err = s.totpEnablingRepo.CreateTx(ctx, tx, param)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, handleEnableCreateError(err))
		}

		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	if err := s.emailWorker.SendConfirmationCode(ctx, user.Email, confirmationCode, emailpkg.PurposeEnableTotp); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}

	return &StartEnableTotpResp{
		EnablingId: enablingId,
		TotpSecret: totpSecret,
		TotpURL:    totpURL,
	}, nil
}

func (s *Service) ConfirmEnableTotp(ctx context.Context, param *ConfirmEnableTotpParam) error {
	const op = "service.twofa.ConfirmEnableTotp"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	err := service.ValidateConfirmationCode(param.ConfirmationCode, s.cfg.PendingTotpEnabling.CodeLength)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	totpEnabling, err := s.totpEnablingRepo.GetByIDTx(ctx, tx, param.EnablingId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleEnableGetError(err))
	}

	if totpEnabling.UserId != param.UserId {
		return fmt.Errorf("%s: %w", op, service.ErrTotpEnablingAccessDenied)
	}

	pendingResult, err := s.ensureTotpEnablingActive(ctx, tx, totpEnabling)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != service.PendingActive {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, mapPendingEnablingResultToError(pendingResult))
	}

	codeResult, err := s.verifyTotpEnablingCodes(ctx, tx, totpEnabling, param.ConfirmationCode, param.TotpCode)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if codeResult != service.CodeValid {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, mapCodeResultToError(codeResult))
	}

	if err := s.enableTotpAndConfirm(ctx, tx, totpEnabling); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) ResendEnableTotpCode(ctx context.Context, userId, enablingId int64) error {
	const op = "service.twofa.ResendEnableTotpCode"

	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	totpEnabling, err := s.totpEnablingRepo.GetByIDTx(ctx, tx, enablingId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleEnableGetError(err))
	}

	if totpEnabling.UserId != userId {
		return fmt.Errorf("%s: %w", op, service.ErrTotpEnablingAccessDenied)
	}

	pendingResult, err := s.ensureTotpEnablingActive(ctx, tx, totpEnabling)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != service.PendingActive {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, mapPendingEnablingResultToError(pendingResult))
	}

	confirmationCode, err := s.applyTotpEnablingResend(totpEnabling)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.totpEnablingRepo.UpdateTx(ctx, tx, totpEnabling); err != nil {
		return fmt.Errorf("%s: %w", op, handleEnableUpdateError(err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.emailWorker.SendConfirmationCode(ctx, user.Email, confirmationCode, emailpkg.PurposeEnableTotp); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}

	return nil
}

func (s *Service) StartDisableTotp(ctx context.Context, userId int64) (int64, error) {
	const op = "service.twofa.StartDisableTotp"

	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return 0, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if !user.TotpEnabled {
		return 0, fmt.Errorf("%s: %w", op, service.ErrTotpNotEnabled)
	}

	confirmationCode, err := service.GenerateConfirmationCode(s.cfg.PendingTotpDisabling.CodeLength)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	codeExpiresAt := time.Now().UTC().Add(s.cfg.PendingTotpDisabling.CodeTTL)
	expiresAt := time.Now().UTC().Add(s.cfg.PendingTotpDisabling.Ttl)

	param := &repo.CreateTotpDisablingParam{
		UserId:           userId,
		ConfirmationCode: confirmationCode,
		CodeExpiresAt:    codeExpiresAt,
		ExpiresAt:        expiresAt,
	}

	disablingId, err := s.totpDisablingRepo.Create(ctx, param)
	if err != nil {
		if !errors.Is(err, repo.ErrUserHasActiveTotpDisabling) {
			return 0, fmt.Errorf("%s: %w", op, handleDisableCreateError(err))
		}

		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()

		activeDisabling, err := s.totpDisablingRepo.GetUserActiveTx(ctx, tx, userId)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", op, handleDisableGetError(err))
		}

		pendingResult, err := s.ensureTotpDisablingActive(ctx, tx, activeDisabling)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}
		if pendingResult == service.PendingActive {
			return activeDisabling.DisablingId, nil
		}

		disablingId, err = s.totpDisablingRepo.CreateTx(ctx, tx, param)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", op, handleDisableCreateError(err))
		}

		if err := tx.Commit(); err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}
	}

	if err := s.emailWorker.SendConfirmationCode(ctx, user.Email, confirmationCode, emailpkg.PurposeDisableTotp); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}

	return disablingId, nil
}

func (s *Service) ConfirmDisableTotp(ctx context.Context, param *ConfirmDisableTotpParam) error {
	const op = "service.twofa.ConfirmDisableTotp"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	err := service.ValidateConfirmationCode(param.ConfirmationCode, s.cfg.PendingTotpDisabling.CodeLength)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	totpDisabling, err := s.totpDisablingRepo.GetByIDTx(ctx, tx, param.DisablingId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleDisableGetError(err))
	}

	if totpDisabling.UserId != param.UserId {
		return fmt.Errorf("%s: %w", op, service.ErrTotpDisablingAccessDenied)
	}

	pendingResult, err := s.ensureTotpDisablingActive(ctx, tx, totpDisabling)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != service.PendingActive {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, mapPendingDisablingResultToError(pendingResult))
	}

	user, err := s.userRepo.GetByIDTx(ctx, tx, param.UserId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if !user.TotpEnabled || user.TotpSecret == nil {
		return fmt.Errorf("%s: %w", op, service.ErrTotpNotEnabled)
	}

	totpCodeResult, codeResult, err := s.verifyTotpDisablingCodes(ctx, tx, totpDisabling,
		param.ConfirmationCode, param.TotpCode, user.TotpSecret)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if totpCodeResult != service.CodeValid {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, service.ErrInvalidTotpCode)
	}
	if codeResult != service.CodeValid {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, mapCodeResultToError(codeResult))
	}

	if err := s.disableTotpAndConfirm(ctx, tx, totpDisabling); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) ResendDisableTotpCode(ctx context.Context, userId, disablingId int64) error {
	const op = "service.twofa.ResendDisableTotpCode"

	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	totpDisabling, err := s.totpDisablingRepo.GetByIDTx(ctx, tx, disablingId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleDisableGetError(err))
	}

	if totpDisabling.UserId != userId {
		return fmt.Errorf("%s: %w", op, service.ErrTotpDisablingAccessDenied)
	}

	pendingResult, err := s.ensureTotpDisablingActive(ctx, tx, totpDisabling)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != service.PendingActive {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, mapPendingDisablingResultToError(pendingResult))
	}

	confirmationCode, err := s.applyTotpDisablingResend(totpDisabling)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.totpDisablingRepo.UpdateTx(ctx, tx, totpDisabling); err != nil {
		return fmt.Errorf("%s: %w", op, handleDisableUpdateError(err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.emailWorker.SendConfirmationCode(ctx, user.Email, confirmationCode, emailpkg.PurposeDisableTotp); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}

	return nil
}

func (s *Service) DisableTotpByAdmin(ctx context.Context, callerId, userId int64) error {
	const op = "service.twofa.DisableTotpByAdmin"

	isAdmin, err := s.userService.IsAdmin(ctx, callerId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if !isAdmin {
		return fmt.Errorf("%s: %w", op, service.ErrNotAdmin)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	user, err := s.userRepo.GetByIDTx(ctx, tx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if !user.TotpEnabled || user.TotpSecret == nil {
		return fmt.Errorf("%s: %w", op, service.ErrTotpNotEnabled)
	}

	if err := s.userRepo.DisableTotpTx(ctx, tx, userId); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		if errors.Is(err, repo.ErrTotpNotEnabled) {
			return service.ErrTotpNotEnabled
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) ValidateTotpCode(ctx context.Context, totpSecretEncrypted []byte, totpCode string) error {
	const op = "service.twofa.ValidateTotpCode"

	if totpSecretEncrypted == nil {
		return fmt.Errorf("%s: totpSecretEncrypted is nil", op)
	}

	totpSecret, err := s.encryptWorker.Decrypt(totpSecretEncrypted)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.totpWorker.ValidateCode(totpCode, string(totpSecret)); err != nil {
		if errors.Is(err, totp.ErrInvalidCode) {
			return fmt.Errorf("%s: %w", op, service.ErrInvalidTotpCode)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) ValidateTotpCodeForUser(ctx context.Context, userId int64, totpCode *string) error {
	const op = "service.twofa.ValidateTotpCodeForUser"

	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if !user.TotpEnabled {
		return nil
	}

	if totpCode == nil {
		return fmt.Errorf("%s: %w", op, service.ErrTotpCodeRequired)
	}

	return s.ValidateTotpCode(ctx, user.TotpSecret, *totpCode)
}

func (s *Service) ensureTotpEnablingActive(ctx context.Context, tx *sql.Tx, totpEnabling *entity.PendingTotpEnabling) (service.PendingCheckResult, error) {
	if totpEnabling.Status != entity.TotpEnablingStatusPending {
		if totpEnabling.Status == entity.TotpEnablingStatusConfirmed {
			return 0, service.ErrTotpEnablingConfirmed
		}
		if totpEnabling.Status == entity.TotpEnablingStatusCancelled {
			if totpEnabling.CancellationReason != nil {
				if *totpEnabling.CancellationReason == entity.CancellationReasonExpired {
					return 0, service.ErrTotpEnablingCancelledExpired
				}
				if *totpEnabling.CancellationReason == entity.CancellationReasonMaxAttempts {
					return 0, service.ErrTotpEnablingCancelledMaxAttempts
				}
			}
			return 0, service.ErrTotpEnablingCancelled
		}

		return 0, fmt.Errorf("unexpected totpEnabling status")
	}

	now := time.Now().UTC()
	if now.After(totpEnabling.ExpiresAt) {
		totpEnabling.Status = entity.TotpEnablingStatusCancelled

		totpEnabling.CancelledAt = &now

		reason := entity.CancellationReasonExpired
		totpEnabling.CancellationReason = &reason

		if err := s.totpEnablingRepo.UpdateTx(ctx, tx, totpEnabling); err != nil {
			return 0, handleEnableUpdateError(err)
		}

		return service.PendingExpired, nil
	}

	return service.PendingActive, nil
}

func (s *Service) ensureTotpDisablingActive(ctx context.Context, tx *sql.Tx, totpDisabling *entity.PendingTotpDisabling) (service.PendingCheckResult, error) {
	if totpDisabling.Status != entity.TotpDisablingStatusPending {
		if totpDisabling.Status == entity.TotpDisablingStatusConfirmed {
			return 0, service.ErrTotpDisablingConfirmed
		}
		if totpDisabling.Status == entity.TotpDisablingStatusCancelled {
			if totpDisabling.CancellationReason != nil {
				if *totpDisabling.CancellationReason == entity.CancellationReasonExpired {
					return 0, service.ErrTotpDisablingCancelledExpired
				}
				if *totpDisabling.CancellationReason == entity.CancellationReasonMaxAttempts {
					return 0, service.ErrTotpDisablingCancelledMaxAttempts
				}
			}
			return 0, service.ErrTotpDisablingCancelled
		}

		return 0, fmt.Errorf("unexpected totpDisabling status")
	}

	now := time.Now().UTC()
	if now.After(totpDisabling.ExpiresAt) {
		totpDisabling.Status = entity.TotpDisablingStatusCancelled

		totpDisabling.CancelledAt = &now

		reason := entity.CancellationReasonExpired
		totpDisabling.CancellationReason = &reason

		if err := s.totpDisablingRepo.UpdateTx(ctx, tx, totpDisabling); err != nil {
			return 0, handleDisableUpdateError(err)
		}

		return service.PendingExpired, nil
	}

	return service.PendingActive, nil
}

func (s *Service) verifyTotpEnablingCodes(ctx context.Context, tx *sql.Tx,
	totpEnabling *entity.PendingTotpEnabling, confirmationCode, totpCode string) (service.CodeCheckResult, error) {

	totpSecret, err := s.encryptWorker.Decrypt(totpEnabling.TotpSecret)
	if err != nil {
		return 0, err
	}

	if err := s.totpWorker.ValidateCode(totpCode, string(totpSecret)); err != nil {
		if errors.Is(err, totp.ErrInvalidCode) {
			return 0, service.ErrInvalidTotpCode
		}
		return 0, err
	}

	now := time.Now().UTC()

	if totpEnabling.ConfirmationCode == confirmationCode {
		if now.After(totpEnabling.CodeExpiresAt) {
			return 0, service.ErrConfirmationCodeExpired
		}

		return service.CodeValid, nil
	}

	totpEnabling.FailedAttempts++
	totpEnabling.LastAttemptAt = &now

	if totpEnabling.FailedAttempts >= s.cfg.PendingTotpEnabling.MaxAttempts {
		totpEnabling.Status = entity.TotpEnablingStatusCancelled

		totpEnabling.CancelledAt = &now

		reason := entity.CancellationReasonMaxAttempts
		totpEnabling.CancellationReason = &reason
	}

	if err := s.totpEnablingRepo.UpdateTx(ctx, tx, totpEnabling); err != nil {
		return 0, handleEnableUpdateError(err)
	}

	if totpEnabling.Status == entity.TotpEnablingStatusCancelled {
		return service.CodeMaxAttemptsExceeded, nil
	}

	return service.CodeInvalid, nil
}

func (s *Service) verifyTotpDisablingCodes(ctx context.Context, tx *sql.Tx,
	totpDisabling *entity.PendingTotpDisabling, confirmationCode, totpCode string, totpSecretEncrypted []byte) (service.CodeCheckResult, service.CodeCheckResult, error) {

	totpSecret, err := s.encryptWorker.Decrypt(totpSecretEncrypted)
	if err != nil {
		return 0, 0, err
	}

	if err := s.totpWorker.ValidateCode(totpCode, string(totpSecret)); err != nil {
		if errors.Is(err, totp.ErrInvalidCode) {
			if err := s.countTotpDisableFail(ctx, tx, totpDisabling); err != nil {
				return 0, 0, err
			}
			return service.CodeInvalid, 0, nil
		}
		return 0, 0, err
	}

	now := time.Now().UTC()

	if totpDisabling.ConfirmationCode == confirmationCode {
		if now.After(totpDisabling.CodeExpiresAt) {
			return 0, 0, service.ErrConfirmationCodeExpired
		}

		return service.CodeValid, service.CodeValid, nil
	}

	if err := s.countTotpDisableFail(ctx, tx, totpDisabling); err != nil {
		return 0, 0, err
	}

	if totpDisabling.Status == entity.TotpDisablingStatusCancelled {
		return 0, service.CodeMaxAttemptsExceeded, nil
	}

	return 0, service.CodeInvalid, nil
}

func (s *Service) countTotpDisableFail(ctx context.Context, tx *sql.Tx, totpDisabling *entity.PendingTotpDisabling) error {
	now := time.Now().UTC()

	totpDisabling.FailedAttempts++
	totpDisabling.LastAttemptAt = &now

	if totpDisabling.FailedAttempts >= s.cfg.PendingTotpDisabling.MaxAttempts {
		totpDisabling.Status = entity.TotpDisablingStatusCancelled

		totpDisabling.CancelledAt = &now

		reason := entity.CancellationReasonMaxAttempts
		totpDisabling.CancellationReason = &reason
	}

	if err := s.totpDisablingRepo.UpdateTx(ctx, tx, totpDisabling); err != nil {
		return handleDisableUpdateError(err)
	}

	return nil
}

func (s *Service) enableTotpAndConfirm(ctx context.Context, tx *sql.Tx, totpEnabling *entity.PendingTotpEnabling) error {
	if err := s.userRepo.EnableTotpTx(ctx, tx, totpEnabling.UserId, totpEnabling.TotpSecret); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		if errors.Is(err, repo.ErrTotpAlreadyEnabled) {
			return service.ErrTotpAlreadyEnabled
		}
		return err
	}

	totpEnabling.Status = entity.TotpEnablingStatusConfirmed
	now := time.Now().UTC()
	totpEnabling.ConfirmedAt = &now

	if err := s.totpEnablingRepo.UpdateTx(ctx, tx, totpEnabling); err != nil {
		return handleEnableUpdateError(err)
	}

	return nil
}

func (s *Service) disableTotpAndConfirm(ctx context.Context, tx *sql.Tx, totpDisabling *entity.PendingTotpDisabling) error {
	if err := s.userRepo.DisableTotpTx(ctx, tx, totpDisabling.UserId); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		if errors.Is(err, repo.ErrTotpNotEnabled) {
			return service.ErrTotpNotEnabled
		}
		return err
	}

	totpDisabling.Status = entity.TotpDisablingStatusConfirmed
	now := time.Now().UTC()
	totpDisabling.ConfirmedAt = &now

	if err := s.totpDisablingRepo.UpdateTx(ctx, tx, totpDisabling); err != nil {
		return handleDisableUpdateError(err)
	}

	return nil
}

func (s *Service) applyTotpEnablingResend(totpEnabling *entity.PendingTotpEnabling) (string, error) {
	if totpEnabling.ResendCount >= s.cfg.PendingTotpEnabling.MaxResends {
		return "", fmt.Errorf("%w: max %d resends", service.ErrResendLimitExceeded, s.cfg.PendingTotpEnabling.MaxResends)
	}

	if totpEnabling.LastResendAt != nil {
		diff := s.cfg.PendingTotpEnabling.ResendTimeout - time.Now().UTC().Sub(*totpEnabling.LastResendAt)
		if diff > 0 {
			return "", fmt.Errorf("%w, try after %d seconds", service.ErrResendTooFrequent, int(diff.Seconds()))
		}
	}

	confirmationCode, err := service.GenerateConfirmationCode(s.cfg.PendingTotpEnabling.CodeLength)
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	totpEnabling.ConfirmationCode = confirmationCode
	totpEnabling.CodeExpiresAt = now.Add(s.cfg.PendingTotpEnabling.CodeTTL)
	totpEnabling.ResendCount++
	totpEnabling.LastResendAt = &now

	return confirmationCode, nil
}

func (s *Service) applyTotpDisablingResend(totpDisabling *entity.PendingTotpDisabling) (string, error) {
	if totpDisabling.ResendCount >= s.cfg.PendingTotpDisabling.MaxResends {
		return "", fmt.Errorf("%w: max %d resends", service.ErrResendLimitExceeded, s.cfg.PendingTotpDisabling.MaxResends)
	}

	if totpDisabling.LastResendAt != nil {
		diff := s.cfg.PendingTotpDisabling.ResendTimeout - time.Now().UTC().Sub(*totpDisabling.LastResendAt)
		if diff > 0 {
			return "", fmt.Errorf("%w, try after %d seconds", service.ErrResendTooFrequent, int(diff.Seconds()))
		}
	}

	confirmationCode, err := service.GenerateConfirmationCode(s.cfg.PendingTotpDisabling.CodeLength)
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	totpDisabling.ConfirmationCode = confirmationCode
	totpDisabling.CodeExpiresAt = now.Add(s.cfg.PendingTotpDisabling.CodeTTL)
	totpDisabling.ResendCount++
	totpDisabling.LastResendAt = &now

	return confirmationCode, nil
}

func (s *Service) makeStartEnableTotpResp(totpEnabling *entity.PendingTotpEnabling, email string) (*StartEnableTotpResp, error) {
	totpSecret, err := s.encryptWorker.Decrypt(totpEnabling.TotpSecret)
	if err != nil {
		return nil, err
	}

	totpURL, err := s.totpWorker.GenerateURLFromSecret(s.cfg.PendingTotpEnabling.Issuer, email, string(totpSecret))
	if err != nil {
		return nil, err
	}

	return &StartEnableTotpResp{
		EnablingId: totpEnabling.EnablingId,
		TotpSecret: string(totpSecret),
		TotpURL:    totpURL,
	}, nil
}
