package profile

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/referral/config"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
)

type Service struct {
	db  *sql.DB
	cfg *config.Config
	log *logger.Logger

	repo       Repository
	authClient service.AuthClient
}

func NewService(db *sql.DB, cfg *config.Config, log *logger.Logger,
	repo Repository, authClient service.AuthClient) *Service {
	return &Service{
		db:         db,
		cfg:        cfg,
		log:        log,
		repo:       repo,
		authClient: authClient,
	}
}

func (s *Service) CreateProfile(ctx context.Context, param CreateProfileParam) (*CreateProfileResult, error) {
	const op = "service.profile.CreateProfile"

	referralToken, err := generateReferralToken()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	err = s.repo.Create(ctx, &repo.CreateProfileParam{
		ReferrerId:    param.ReferrerId,
		ReferralToken: referralToken,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleCreateError(err))
	}

	return &CreateProfileResult{
		ReferralToken: referralToken,
		ReferralURL:   s.makeReferralURL(referralToken),
	}, nil
}

func (s *Service) UpdateReferralTokenForAdmin(ctx context.Context, param UpdateReferralTokenForAdminParam) error {
	const op = "service.profile.UpdateReferralTokenForAdmin"

	if err := s.checkIsAdmin(ctx, param.UpdatedBy); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := ValidateReferralToken(param.ReferralToken); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	referralToken := NormalizeReferralToken(param.ReferralToken)

	profile, err := s.repo.GetUserProfile(ctx, param.ReferrerId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	if profile.ReferralToken == referralToken {
		return nil
	}

	if err := s.repo.UpdateReferralToken(ctx, param.ReferrerId, referralToken); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	return nil
}

func (s *Service) GetReferrerIdByToken(ctx context.Context, referralToken string) (int64, error) {
	const op = "service.profile.GetReferrerIdByToken"

	if err := ValidateReferralToken(referralToken); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	referrerId, err := s.repo.GetReferrerIdByToken(ctx, referralToken)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return referrerId, nil
}

func (s *Service) GetUserProfileForUser(ctx context.Context, referrerId int64) (*ProfileUserView, error) {
	const op = "service.profile.GetUserProfileForUser"

	profile, err := s.repo.GetUserProfile(ctx, referrerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return &ProfileUserView{
		ReferralURL:       s.makeReferralURL(profile.ReferralToken),
		ReferralToken:     profile.ReferralToken,
		Status:            profile.Status,
		AvailableUSD:      profile.AvailableUSD,
		TotalEarnedUSD:    profile.TotalEarnedUSD,
		TotalWithdrawnUSD: profile.TotalWithdrawnUSD,
	}, nil
}

func (s *Service) GetUserProfileForAdmin(ctx context.Context, referrerId, callerId int64) (*ProfileAdminView, error) {
	const op = "service.profile.GetUserProfileForAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	profile, err := s.repo.GetUserProfile(ctx, referrerId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, handleGetError(err))
	}

	return &ProfileAdminView{
		ReferrerId:        profile.ReferrerId,
		ReferralURL:       s.makeReferralURL(profile.ReferralToken),
		ReferralToken:     profile.ReferralToken,
		Status:            profile.Status,
		AvailableUSD:      profile.AvailableUSD,
		TotalEarnedUSD:    profile.TotalEarnedUSD,
		TotalWithdrawnUSD: profile.TotalWithdrawnUSD,
		CreatedAt:         profile.CreatedAt,
		UpdatedAt:         profile.UpdatedAt,
	}, nil
}

func (s *Service) IncreaseBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "service.profile.IncreaseBalanceTx"

	if err := s.repo.IncreaseBalanceTx(ctx, tx, referrerId, amountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	return nil
}

func (s *Service) RefundBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "service.profile.RefundBalanceTx"

	if err := s.repo.RefundBalanceTx(ctx, tx, referrerId, amountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	return nil
}

func (s *Service) DeductBalanceTx(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "service.profile.DeductBalanceTx"

	if err := s.repo.DeductBalanceTx(ctx, tx, referrerId, amountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	return nil
}

func (s *Service) IncreaseTotalWithdrawn(ctx context.Context, tx *sql.Tx, referrerId int64, amountUSD float64) error {
	const op = "service.profile.IncreaseTotalWithdrawn"

	if err := s.repo.IncreaseTotalWithdrawn(ctx, tx, referrerId, amountUSD); err != nil {
		return fmt.Errorf("%s: %w", op, handleUpdateError(err))
	}

	return nil
}

func (s *Service) makeReferralURL(referralToken string) string {
	return fmt.Sprintf("%s?ref=%s", s.cfg.BaseURL, url.QueryEscape(referralToken))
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
