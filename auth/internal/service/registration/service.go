package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	emailpkg "github.com/yeagkor/scanner-demo/auth/pkg/email"
	"github.com/yeagkor/scanner-demo/internal/logger"
)

type Service struct {
	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	limiter service.FailsLimiter

	userRepo    UserRepository
	pendingRepo PendingRepository

	hashWorker  HashWorker
	emailWorker EmailWorker

	referralClient ReferralClient

	referralClaimOutbox ReferralClaimOutbox
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	limiter service.FailsLimiter, userRepo UserRepository, pendingRero PendingRepository,
	hashWorker HashWorker, emailWorker EmailWorker, referralClient ReferralClient,
	referralClaimOutbox ReferralClaimOutbox) *Service {
	return &Service{
		cfg:                 cfg,
		log:                 log,
		db:                  db,
		limiter:             limiter,
		userRepo:            userRepo,
		pendingRepo:         pendingRero,
		hashWorker:          hashWorker,
		emailWorker:         emailWorker,
		referralClient:      referralClient,
		referralClaimOutbox: referralClaimOutbox,
	}
}

func (s *Service) StartRegistration(ctx context.Context, param *StartRegistrationParam) (int64, error) {
	const op = "service.registration.StartRegistration"

	if param == nil {
		return 0, fmt.Errorf("%s: param is nil", op)
	}

	isBanned, _ := s.limiter.IsBanned(param.ClientIp)
	if isBanned {
		return 0, fmt.Errorf("%s: %w", op, service.ErrBannedByIp)
	}

	email, err := validateEmail(param.Email)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := service.ValidatePassword(param.Password); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	exists, err := s.userRepo.IsEmailExists(ctx, email)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if exists {
		s.limiter.OnFailure(param.ClientIp)
		return 0, fmt.Errorf("%s: %w", op, service.ErrEmailExists)
	}

	var referrerId *int64
	var referralToken *string
	if param.ReferralToken != nil {
		token := strings.TrimSpace(*param.ReferralToken)
		if token != "" {
			referrerIdInt, err := s.referralClient.GetReferrerIdByToken(ctx, token)
			if err != nil {
				s.log.Warn(fmt.Sprintf("%s: failed to get referrerId: %v", op, err))
			} else {
				referrerId = &referrerIdInt
				referralToken = &token
			}
		}
	}

	passhash, err := s.hashWorker.MakeHash(param.Password)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	confirmationCode, err := service.GenerateConfirmationCode(s.cfg.RegistrationCode.Length)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	codeExpiresAt := time.Now().UTC().Add(s.cfg.RegistrationCode.Ttl)
	expiresAt := time.Now().UTC().Add(s.cfg.PendingRegistration.Ttl)

	registrationId, err := s.pendingRepo.Create(ctx, &repo.CreateRegistrationParam{
		ReferrerId:       referrerId,
		ReferralToken:    referralToken,
		Email:            email,
		Passhash:         passhash,
		ConfirmationCode: confirmationCode,
		CodeExpiresAt:    codeExpiresAt,
		ExpiresAt:        expiresAt,
	})

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.emailWorker.SendConfirmationCode(ctx, email, confirmationCode, emailpkg.PurposeRegistration); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}

	return registrationId, nil
}

func (s *Service) ConfirmRegistration(ctx context.Context, param *ConfirmRegistrationParam) (int64, error) {
	const op = "service.registration.ConfirmRegistration"

	if param == nil {
		return 0, fmt.Errorf("%s: param is nil", op)
	}

	isBanned, _ := s.limiter.IsBanned(param.ClientIp)
	if isBanned {
		return 0, fmt.Errorf("%s: %w", op, service.ErrBannedByIp)
	}

	err := service.ValidateConfirmationCode(param.ConfirmationCode, s.cfg.RegistrationCode.Length)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	pendingReg, err := s.loadPendingForConfirm(ctx, tx, param.RegistrationId, param.ClientIp)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	pendingResult, err := s.ensurePendingActive(ctx, tx, pendingReg, param.ClientIp)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != service.PendingActive {
		if err := tx.Commit(); err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}
		return 0, mapPendingResultToError(pendingResult)
	}

	codeResult, err := s.verifyCodeOrHandleFailure(ctx, tx, pendingReg, param.ConfirmationCode, param.ClientIp)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	if codeResult != service.CodeValid {
		if err := tx.Commit(); err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}
		return 0, fmt.Errorf("%s: %w", op, mapCodeResultToError(codeResult))
	}

	userId, err := s.createUserAndConfirm(ctx, tx, pendingReg, param.ClientIp)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	s.limiter.OnSuccess(param.ClientIp)

	return userId, nil
}

func (s *Service) ResendEmailConfirmation(ctx context.Context, registrationId int64, clientIp string) error {
	const op = "service.registration.ResendEmailConfirmation"

	isBanned, _ := s.limiter.IsBanned(clientIp)
	if isBanned {
		return fmt.Errorf("%s: %w", op, service.ErrBannedByIp)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	pendingReg, err := s.loadPendingForConfirm(ctx, tx, registrationId, clientIp)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	pendingResult, err := s.ensurePendingActive(ctx, tx, pendingReg, clientIp)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != service.PendingActive {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, mapPendingResultToError(pendingResult))
	}

	confirmationCode, err := s.applyResend(pendingReg, clientIp)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.pendingRepo.UpdateTx(ctx, tx, pendingReg); err != nil {
		if errors.Is(err, repo.ErrPendingNotFound) {
			s.limiter.OnFailure(clientIp)
			return fmt.Errorf("%s: %w", op, service.ErrRegistrationNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.emailWorker.SendConfirmationCode(ctx, pendingReg.Email, confirmationCode, emailpkg.PurposeRegistration); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}

	return nil
}

func (s *Service) loadPendingForConfirm(ctx context.Context, tx *sql.Tx, registrationId int64, clientIp string) (*entity.PendingRegistration, error) {
	pendingReg, err := s.pendingRepo.GetByIDTx(ctx, tx, registrationId)
	if err != nil {
		if errors.Is(err, repo.ErrPendingNotFound) {
			s.limiter.OnFailure(clientIp)
			return nil, service.ErrRegistrationNotFound
		}
		return nil, err
	}

	return pendingReg, nil
}

func (s *Service) ensurePendingActive(ctx context.Context, tx *sql.Tx, pendingReg *entity.PendingRegistration, clientIp string) (service.PendingCheckResult, error) {
	if pendingReg.Status != entity.RegistrationStatusPending {
		s.limiter.OnFailure(clientIp)

		if pendingReg.Status == entity.RegistrationStatusConfirmed {
			return 0, service.ErrRegistrationAlreadyConfirmed
		}
		if pendingReg.Status == entity.RegistrationStatusCancelled {
			if pendingReg.CancellationReason != nil {
				if *pendingReg.CancellationReason == entity.CancellationReasonExpired {
					return 0, service.ErrRegistrationCancelledExpired
				}
				if *pendingReg.CancellationReason == entity.CancellationReasonMaxAttempts {
					return 0, service.ErrRegistrationCancelledMaxAttempts
				}
			}
			return 0, service.ErrRegistrationCancelled
		}

		return 0, fmt.Errorf("unexpected pendingRegistration status")
	}

	now := time.Now().UTC()
	if now.After(pendingReg.ExpiresAt) {
		s.limiter.OnFailure(clientIp)

		pendingReg.Status = entity.RegistrationStatusCancelled

		pendingReg.CancelledAt = &now

		reason := entity.CancellationReasonExpired
		pendingReg.CancellationReason = &reason

		if err := s.pendingRepo.UpdateTx(ctx, tx, pendingReg); err != nil {
			if errors.Is(err, repo.ErrPendingNotFound) {
				return 0, service.ErrRegistrationNotFound
			}
			return 0, err
		}

		return service.PendingExpired, nil
	}

	return service.PendingActive, nil
}

func (s *Service) verifyCodeOrHandleFailure(ctx context.Context, tx *sql.Tx,
	pendingReg *entity.PendingRegistration, confirmationCode string, clientIp string) (service.CodeCheckResult, error) {

	now := time.Now().UTC()

	if pendingReg.ConfirmationCode == confirmationCode {
		if now.After(pendingReg.CodeExpiresAt) {
			s.limiter.OnFailure(clientIp)
			return 0, service.ErrConfirmationCodeExpired
		}

		return service.CodeValid, nil
	}

	s.limiter.OnFailure(clientIp)

	pendingReg.FailedAttempts++

	pendingReg.LastAttemptAt = &now

	if pendingReg.FailedAttempts >= s.cfg.PendingRegistration.MaxAttempts {
		pendingReg.Status = entity.RegistrationStatusCancelled

		pendingReg.CancelledAt = &now

		reason := entity.CancellationReasonMaxAttempts
		pendingReg.CancellationReason = &reason
	}

	if err := s.pendingRepo.UpdateTx(ctx, tx, pendingReg); err != nil {
		if errors.Is(err, repo.ErrPendingNotFound) {
			return 0, service.ErrRegistrationNotFound
		}
		return 0, err
	}

	if pendingReg.Status == entity.RegistrationStatusCancelled {
		return service.CodeMaxAttemptsExceeded, nil
	}

	return service.CodeInvalid, nil
}

func (s *Service) createUserAndConfirm(ctx context.Context, tx *sql.Tx, pendingReg *entity.PendingRegistration, clientIp string) (int64, error) {
	userId, err := s.userRepo.CreateTx(ctx, tx, &repo.CreateUserParam{
		ReferrerId:   pendingReg.ReferrerId,
		Email:        pendingReg.Email,
		PasswordHash: pendingReg.Passhash,
	})
	if err != nil {
		if errors.Is(err, repo.ErrReferrerNotFound) {
			return 0, service.ErrReferrerNotFound
		}
		if errors.Is(err, repo.ErrEmailExists) {
			s.limiter.OnFailure(clientIp)
			return 0, service.ErrUserAlreadyExists
		}
		return 0, err
	}

	pendingReg.Status = entity.RegistrationStatusConfirmed
	now := time.Now().UTC()
	pendingReg.ConfirmedAt = &now

	if err := s.pendingRepo.UpdateTx(ctx, tx, pendingReg); err != nil {
		if errors.Is(err, repo.ErrPendingNotFound) {
			return 0, service.ErrRegistrationNotFound
		}
		return 0, err
	}

	if pendingReg.ReferralToken != nil && *pendingReg.ReferralToken != "" {
		if err := s.referralClaimOutbox.CreateOutboxTx(ctx, tx, userId, *pendingReg.ReferralToken); err != nil {
			return 0, err
		}
	}

	return userId, nil
}

func (s *Service) applyResend(pendingReg *entity.PendingRegistration, clientIp string) (string, error) {
	if pendingReg.ResendCount >= s.cfg.PendingRegistration.MaxResends {
		s.limiter.OnFailure(clientIp)
		return "", fmt.Errorf("%w: max %d resends", service.ErrResendLimitExceeded, s.cfg.PendingRegistration.MaxResends)
	}

	if pendingReg.LastResendAt != nil {
		diff := s.cfg.PendingRegistration.ResendTimeout - time.Now().UTC().Sub(*pendingReg.LastResendAt)
		if diff > 0 {
			s.limiter.OnFailure(clientIp)
			return "", fmt.Errorf("%w, try after %d seconds", service.ErrResendTooFrequent, int(diff.Seconds()))
		}
	}

	confirmationCode, err := service.GenerateConfirmationCode(s.cfg.RegistrationCode.Length)
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	pendingReg.ConfirmationCode = confirmationCode
	pendingReg.CodeExpiresAt = now.Add(s.cfg.RegistrationCode.Ttl)
	pendingReg.ResendCount++
	pendingReg.LastResendAt = &now

	return confirmationCode, nil
}
