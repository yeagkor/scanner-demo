package credentials

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/internal/logger"
)

type Service struct {
	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	userRepo    UserRepository
	pendingRepo PendingRepository

	hashWorker  HashWorker
	emailWorker EmailWorker

	sessionService SessionService
	twoFaService   service.TwoFaService
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	userRepo UserRepository, pendingRepo PendingRepository, hashWorker HashWorker,
	emailWorker EmailWorker, sessionService SessionService, twoFaService service.TwoFaService) *Service {
	return &Service{
		cfg:            cfg,
		log:            log,
		db:             db,
		userRepo:       userRepo,
		pendingRepo:    pendingRepo,
		hashWorker:     hashWorker,
		emailWorker:    emailWorker,
		sessionService: sessionService,
		twoFaService:   twoFaService,
	}
}

func (s *Service) ChangePassword(ctx context.Context, param *ChangePasswordParam) (*ChangePasswordResp, error) {
	const op = "service.credentials.ChangePassword"

	if param == nil {
		return nil, fmt.Errorf("%s: param is nil", op)
	}

	if err := service.ValidateBrowserAndOs(param.Browser, param.Os); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if param.NewPassword == param.OldPassword {
		return nil, fmt.Errorf("%s: %w", op, service.ErrPasswordSameAsOld)
	}

	if err := service.ValidatePassword(param.NewPassword); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err := s.userRepo.GetByID(ctx, param.UserId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.hashWorker.CompareHashAndPassword(user.Passhash, param.OldPassword); err != nil {
		return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidOldPassword)
	}

	if user.TotpEnabled {
		if param.TotpCode == nil {
			return nil, fmt.Errorf("%s: %w", op, service.ErrTotpCodeRequired)
		}
		if err := s.twoFaService.ValidateTotpCode(ctx, user.TotpSecret, *param.TotpCode); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	passhash, err := s.hashWorker.MakeHash(param.NewPassword)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	if err := s.userRepo.UpdatePasswordTx(ctx, tx, param.UserId, passhash); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	revokedIds, err := s.sessionService.OnPasswordChanged(ctx, tx, param.UserId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	resp, err := s.sessionService.CreateSession(ctx, tx, user, param.ClientIp, param.Browser, param.Os)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(resp.RevokedSessionIds) != 0 {
		revokedIds = append(revokedIds, resp.RevokedSessionIds...)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &ChangePasswordResp{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		RevokedIds:   revokedIds,
	}, nil
}

func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	const op = "service.credentials.RequestPasswordReset"

	email, err := service.ValidateEmail(email)
	if err != nil {
		return nil
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			s.log.Warn(fmt.Sprintf("%s: %v: email: %s", op, service.ErrUserNotFound, email))
			return nil
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	token, tokenHash, err := service.GenerateToken()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	_, err = s.pendingRepo.CreateTx(ctx, tx, &repo.CreateResetParam{
		UserId:    user.UserId,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(s.cfg.PendingReset.Ttl),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	resetURL := fmt.Sprintf("%s?token=%s", s.cfg.PendingReset.BaseURL, url.QueryEscape(token))

	if err := s.emailWorker.SendResetURL(ctx, email, resetURL); err != nil {
		s.log.Error(fmt.Sprintf("%s: %v", op, err))
	}

	return nil
}

func (s *Service) VerifyResetToken(ctx context.Context, token string) error {
	const op = "service.credentials.VerifyResetToken"

	tokenHash, err := service.HashToken(token)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	pendingRes, err := s.loadPendingReset(ctx, tx, tokenHash)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	pendingResult, err := s.ensurePendingActive(ctx, tx, pendingRes)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != PendingActive {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		return mapPendingResultToError(pendingResult)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) ([]int64, error) {
	const op = "service.credentials.ResetPassword"

	tokenHash, err := service.HashToken(token)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := service.ValidatePassword(newPassword); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	pendingReset, err := s.loadPendingReset(ctx, tx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	pendingResult, err := s.ensurePendingActive(ctx, tx, pendingReset)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if pendingResult != PendingActive {
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return nil, mapPendingResultToError(pendingResult)
	}

	if err := s.changePassword(ctx, tx, pendingReset, newPassword); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.confirmPendingReset(ctx, tx, pendingReset); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	revokedIds, err := s.sessionService.OnPasswordChanged(ctx, tx, pendingReset.UserId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return revokedIds, nil
}

func (s *Service) loadPendingReset(ctx context.Context, tx *sql.Tx, tokenHash []byte) (*entity.PendingReset, error) {
	pendingRes, err := s.pendingRepo.GetByTokenHashTx(ctx, tx, tokenHash)
	if err != nil {
		if errors.Is(err, repo.ErrPendingNotFound) {
			return nil, service.ErrInvalidToken
		}
		return nil, err
	}

	return pendingRes, nil
}

func (s *Service) ensurePendingActive(ctx context.Context, tx *sql.Tx, pendingRes *entity.PendingReset) (PendingCheckResult, error) {
	if pendingRes.Status != entity.ResetStatusPending {
		if pendingRes.Status == entity.ResetStatusConfirmed {
			return 0, service.ErrRegistrationAlreadyConfirmed
		}
		if pendingRes.Status == entity.ResetStatusCancelled {
			if pendingRes.CancellationReason != nil {
				return 0, fmt.Errorf("%w: %s", service.ErrRegistrationCancelled, *pendingRes.CancellationReason)
			}
			return 0, service.ErrRegistrationCancelled
		}

		return 0, fmt.Errorf("unexpected pendingReset status")
	}

	now := time.Now().UTC()
	if now.After(pendingRes.ExpiresAt) {
		pendingRes.Status = entity.ResetStatusCancelled

		pendingRes.CancelledAt = &now

		reason := entity.CancellationReasonExpired
		pendingRes.CancellationReason = &reason

		if err := s.pendingRepo.UpdateTx(ctx, tx, pendingRes); err != nil {
			if errors.Is(err, repo.ErrPendingNotFound) {
				return 0, service.ErrResetNotFound
			}
			return 0, err
		}

		return PendingExpired, nil
	}

	return PendingActive, nil
}

func (s *Service) changePassword(ctx context.Context, tx *sql.Tx,
	pendingRes *entity.PendingReset, newPassword string) error {

	passhash, err := s.userRepo.GetPasswordHashTx(ctx, tx, pendingRes.UserId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		return err
	}

	if err := s.hashWorker.CompareHashAndPassword(passhash, newPassword); err == nil {
		return service.ErrPasswordSameAsOld
	}

	newPasshash, err := s.hashWorker.MakeHash(newPassword)
	if err != nil {
		return err
	}

	if err := s.userRepo.UpdatePasswordTx(ctx, tx, pendingRes.UserId, newPasshash); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		return err
	}

	return nil
}

func (s *Service) confirmPendingReset(ctx context.Context, tx *sql.Tx, pendingRes *entity.PendingReset) error {
	pendingRes.Status = entity.ResetStatusConfirmed
	now := time.Now().UTC()
	pendingRes.ConfirmedAt = &now

	if err := s.pendingRepo.UpdateTx(ctx, tx, pendingRes); err != nil {
		if errors.Is(err, repo.ErrPendingNotFound) {
			return service.ErrResetNotFound
		}
		return err
	}

	return nil
}
