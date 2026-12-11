package telegram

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
	"github.com/yeagkor/scanner-demo/internal/logger"
)

type Service struct {
	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	repo     Repository
	userRepo UserRepository

	twoFaService  service.TwoFaService
	userService   UserService
	outboxService TelegramOutboxService
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB,
	repo Repository, userRepo UserRepository, twoFaService service.TwoFaService,
	userService UserService, outboxService TelegramOutboxService) *Service {
	return &Service{
		cfg:           cfg,
		log:           log,
		db:            db,
		repo:          repo,
		userRepo:      userRepo,
		twoFaService:  twoFaService,
		userService:   userService,
		outboxService: outboxService,
	}
}

func (s *Service) StartTelegramLink(ctx context.Context, userId int64, totpCode *string) (string, error) {
	const op = "service.telegram.StartTelegramLink"

	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return "", fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if user.TelegramLinked {
		return "", service.ErrTelegramAlreadyLinked
	}

	if user.TotpEnabled {
		if totpCode == nil {
			return "", fmt.Errorf("%s: %w", op, service.ErrTotpCodeRequired)
		}
		if err := s.twoFaService.ValidateTotpCode(ctx, user.TotpSecret, *totpCode); err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}
	}

	token, tokenHash, err := service.GenerateToken()
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	pendingLink, err := s.repo.GetUserPendingTx(ctx, tx, userId)
	if err != nil {
		if !errors.Is(err, repo.ErrTelegramLinkNotFound) {
			return "", fmt.Errorf("%s: %w", op, err)
		}
		if err := s.createTx(ctx, tx, userId, tokenHash); err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}
		if err := tx.Commit(); err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}

		return token, nil
	}

	pendingLink.TokenHash = tokenHash
	pendingLink.ExpiresAt = time.Now().UTC().Add(s.cfg.PendingTelegramLink.Ttl)

	if err := s.repo.UpdateTx(ctx, tx, pendingLink); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return token, nil
}

func (s *Service) ConfirmTelegramLink(ctx context.Context, param *ConfirmTelegramLinkParam) error {
	const op = "service.telegram.ConfirmTelegramLink"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	tokenHash, err := service.HashToken(param.LinkToken)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	link, err := s.repo.GetByTokenHashTx(ctx, tx, tokenHash)
	if err != nil {
		if errors.Is(err, repo.ErrTelegramLinkNotFound) {
			return fmt.Errorf("%s: %w", op, service.ErrTelegramLinkNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	pendingResult, err := s.ensureLinkActive(ctx, tx, link)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if pendingResult != PendingActive {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		return mapPendingResultToError(pendingResult)
	}

	now := time.Now().UTC()
	link.Status = entity.LinkStatusConfirmed
	link.ConfirmedAt = &now

	if err := s.repo.UpdateTx(ctx, tx, link); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.linkTelegram(ctx, tx, link.UserId, param); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) UnlinkTelegramByUserId(ctx context.Context, userId int64, totpCode *string) error {
	const op = "service.telegram.UnlinkTelegramByUserId"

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

	if !user.TelegramLinked {
		return fmt.Errorf("%s: %w", op, service.ErrTelegramNotLinked)
	}

	if user.TotpEnabled {
		if totpCode == nil {
			return fmt.Errorf("%s: %w", op, service.ErrTotpCodeRequired)
		}
		if err := s.twoFaService.ValidateTotpCode(ctx, user.TotpSecret, *totpCode); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	if err := s.userRepo.UnlinkTelegramByIdTx(ctx, tx, userId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.outboxService.CreateOutboxTx(ctx, tx, userId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) UnlinkTelegramByTelegramUserId(ctx context.Context, telegramUserId int64) error {
	const op = "service.telegram.UnlinkTelegramByTelegramUserId"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	user, err := s.userRepo.GetByTelegramIDTx(ctx, tx, telegramUserId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	if !user.TelegramLinked {
		return fmt.Errorf("%s: %w", op, service.ErrTelegramNotLinked)
	}

	if err := s.userRepo.UnlinkTelegramByTelegramIdTx(ctx, tx, telegramUserId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.outboxService.CreateOutboxTx(ctx, tx, user.UserId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) UnlinkTelegramByAdmin(ctx context.Context, callerId, userId int64) error {
	const op = "service.telegram.UnlinkTelegramByAdmin"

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

	if !user.TelegramLinked {
		return fmt.Errorf("%s: %w", op, service.ErrTelegramNotLinked)
	}

	if err := s.userRepo.UnlinkTelegramByIdTx(ctx, tx, userId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.outboxService.CreateOutboxTx(ctx, tx, userId); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) GetTelegramLinked(ctx context.Context) ([]*UserWithTelegramLink, error) {
	const op = "service.telegram.GetTelegramLinked"

	users, err := s.userRepo.GetTelegramLinked(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return users, nil
}

func (s *Service) OnUsernamesUpdated(ctx context.Context, users []*UserWithTelegramLink) error {
	const op = "service.telegram.OnUsernamesUpdated"

	if len(users) == 0 {
		return nil
	}

	if err := s.userRepo.UpdateTelegramUsernames(ctx, users); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) createTx(ctx context.Context, tx *sql.Tx, userId int64, tokenHash []byte) error {
	expiresAt := time.Now().UTC().Add(s.cfg.PendingTelegramLink.Ttl)

	_, err := s.repo.CreateTx(ctx, tx, &repo.CreateTelegramLinkParam{
		UserId:    userId,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return service.ErrUserNotFound
		}
		if errors.Is(err, repo.ErrHasActivePendingTelegramLink) {
			return service.ErrHasActivePendingTelegramLink
		}

		return err
	}

	return nil
}

func (s *Service) ensureLinkActive(ctx context.Context, tx *sql.Tx, link *entity.PendingTelegramLink) (PendingCheckResult, error) {
	if link.Status != entity.LinkStatusPending {
		if link.Status == entity.LinkStatusConfirmed {
			return 0, service.ErrTelegramLinkConfirmed
		}
		if link.Status == entity.LinkStatusCancelled {
			return 0, service.ErrTelegramLinkCancelled
		}

		return 0, fmt.Errorf("unexpected link status")
	}

	now := time.Now().UTC()
	if now.After(link.ExpiresAt) {
		link.Status = entity.LinkStatusCancelled

		link.CancelledAt = &now

		if err := s.repo.UpdateTx(ctx, tx, link); err != nil {
			if errors.Is(err, repo.ErrTelegramLinkNotFound) {
				return 0, service.ErrTelegramLinkNotFound
			}
			return 0, err
		}

		return PendingExpired, nil
	}

	return PendingActive, nil
}

func (s *Service) linkTelegram(ctx context.Context, tx *sql.Tx, userId int64, param *ConfirmTelegramLinkParam) error {
	err := s.userRepo.LinkTelegramTx(ctx, tx, &repo.LinkTelegramParam{
		UserId:           userId,
		TelegramUserId:   param.TelegramUserId,
		TelegramChatId:   param.TelegramChatId,
		TelegramUsername: param.TelegramUsername,
	})
	if err != nil {
		if errors.Is(err, repo.ErrTelegramAlreadyLinked) {
			return service.ErrTelegramAlreadyLinked
		}
		if errors.Is(err, repo.ErrTelegramUserIdAlreadyExists) {
			return service.ErrTelegramUserIdAlreadyExists
		}
		if errors.Is(err, repo.ErrTelegramChatIdAlreadyExists) {
			return service.ErrTelegramChatIdAlreadyExists
		}
		return err
	}

	return nil
}
