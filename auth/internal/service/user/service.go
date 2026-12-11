package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/internal/logger"
)

type Service struct {
	cfg      *config.Config
	log      *logger.Logger
	userRepo Repository
}

func NewService(cfg *config.Config, log *logger.Logger,
	userRepo Repository) *Service {
	return &Service{
		cfg:      cfg,
		log:      log,
		userRepo: userRepo,
	}
}

func (s *Service) GetById(ctx context.Context, userId int64) (*UserView, error) {
	const op = "service.user.GetById"

	user, err := s.userRepo.GetByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &UserView{
		UserId:           user.UserId,
		Email:            user.Email,
		TelegramLinked:   user.TelegramLinked,
		TelegramUserId:   user.TelegramUserId,
		TelegramChatId:   user.TelegramChatId,
		TelegramUsername: user.TelegramUsername,
		TotpEnabled:      user.TotpEnabled,
		IsAdmin:          user.IsAdmin,
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}, nil
}

func (s *Service) GetByEmailForAdmin(ctx context.Context, email string, callerId int64) (*UserView, error) {
	const op = "service.user.GetByEmailForAdmin"

	email, err := validateEmail(email)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	isAdmin, err := s.IsAdmin(ctx, callerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if !isAdmin {
		return nil, fmt.Errorf("%s: %w", op, service.ErrNotAdmin)
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &UserView{
		UserId:           user.UserId,
		Email:            user.Email,
		TelegramLinked:   user.TelegramLinked,
		TelegramUserId:   user.TelegramUserId,
		TelegramChatId:   user.TelegramChatId,
		TelegramUsername: user.TelegramUsername,
		TotpEnabled:      user.TotpEnabled,
		IsAdmin:          user.IsAdmin,
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}, nil
}

func (s *Service) GetByEmail(ctx context.Context, email string) (*UserView, error) {
	const op = "service.user.GetByEmail"

	email, err := validateEmail(email)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &UserView{
		UserId:      user.UserId,
		Email:       user.Email,
		TotpEnabled: user.TotpEnabled,
		IsAdmin:     user.IsAdmin,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}, nil
}

func (s *Service) GetReferrerId(ctx context.Context, userId int64) (*int64, error) {
	const op = "service.user.GetReferrerId"

	referrerId, err := s.userRepo.GetReferrerIdByID(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return referrerId, nil
}

func (s *Service) GetUserReferralsCount(ctx context.Context, userId int64) (int32, error) {
	const op = "service.user.GetUserReferralsCount"

	count, err := s.userRepo.GetUserReferralsCount(ctx, userId)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (s *Service) GetUsersCountForAdmin(ctx context.Context, callerId int64) (int64, error) {
	const op = "service.user.GetUsersCountForAdmin"

	isAdmin, err := s.IsAdmin(ctx, callerId)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if !isAdmin {
		return 0, fmt.Errorf("%s: %w", op, service.ErrNotAdmin)
	}

	count, err := s.userRepo.GetUsersCount(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (s *Service) IsAdmin(ctx context.Context, userId int64) (bool, error) {
	const op = "service.user.IsAdmin"

	isAdmin, err := s.userRepo.IsAdmin(ctx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return false, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return isAdmin, nil
}
