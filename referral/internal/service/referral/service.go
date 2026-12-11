package referral

import (
	"context"
	"fmt"

	"github.com/yeagkor/scanner-demo/referral/config"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
	"github.com/yeagkor/scanner-demo/referral/internal/service/earning"
	"github.com/yeagkor/scanner-demo/referral/internal/service/profile"
	refereebenefit "github.com/yeagkor/scanner-demo/referral/internal/service/referee_benefit"
	refereeclaim "github.com/yeagkor/scanner-demo/referral/internal/service/referee_claim"
	"github.com/yeagkor/scanner-demo/referral/internal/service/withdrawal"
)

type Service struct {
	cfg *config.Config

	profileService        *profile.Service
	earningService        *earning.Service
	withdrawalService     *withdrawal.Service
	refereeBenefitService *refereebenefit.Service
	refereeClaimService   *refereeclaim.Service

	authClient service.AuthClient
}

func NewService(cfg *config.Config, profileService *profile.Service, earningService *earning.Service,
	withdrawalService *withdrawal.Service, refereeBenefitService *refereebenefit.Service,
	refereeClaimService *refereeclaim.Service, authClient service.AuthClient) *Service {
	return &Service{
		cfg:                   cfg,
		profileService:        profileService,
		earningService:        earningService,
		withdrawalService:     withdrawalService,
		refereeBenefitService: refereeBenefitService,
		refereeClaimService:   refereeClaimService,
		authClient:            authClient,
	}
}

func (s *Service) CreateProfile(ctx context.Context, userId int64) (*profile.CreateProfileResult, error) {
	return s.profileService.CreateProfile(ctx, profile.CreateProfileParam{
		ReferrerId: userId,
	})
}

func (s *Service) UpdateReferralTokenForAdmin(ctx context.Context, userId int64, referralToken string, callerId int64) error {
	return s.profileService.UpdateReferralTokenForAdmin(ctx, profile.UpdateReferralTokenForAdminParam{
		ReferrerId:    userId,
		ReferralToken: referralToken,
		UpdatedBy:     callerId,
	})
}

func (s *Service) CreateEarning(ctx context.Context, param *earning.CreateParam) error {
	return s.earningService.CreateEarning(ctx, param)
}

func (s *Service) GetUserStatsForUser(ctx context.Context, userId int64) (*UserStats, error) {
	const op = "service.referral.GetUserStatsForUser"

	refProfile, err := s.profileService.GetUserProfileForUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	earningsStats, err := s.earningService.GetEarningsStats(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	referralsCount, err := s.authClient.GetUserReferralsCount(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &UserStats{
		AvailableUSD:        refProfile.AvailableUSD,
		PendingUSD:          earningsStats.PendingUSD,
		TotalEarnedUSD:      refProfile.TotalEarnedUSD,
		EarnedLast30Days:    earningsStats.EarnedLast30Days,
		TotalWithdrawnUSD:   refProfile.TotalWithdrawnUSD,
		ReferralsCount:      referralsCount,
		EarningsCount:       earningsStats.EarningsCount,
		CurrentPercent:      earningsStats.CurrentPercent,
		MinWithdrawalAmount: s.cfg.MinWithdrawalAmountUSD,
		MaxWithdrawalAmount: s.cfg.MaxWithdrawalAmountUSD,
	}, nil
}

func (s *Service) GetUserStatsForAdmin(ctx context.Context, userId, callerId int64) (*UserStats, error) {
	const op = "service.referral.GetUserStatsForAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	refProfile, err := s.profileService.GetUserProfileForUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	earningsStats, err := s.earningService.GetEarningsStats(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	referralsCount, err := s.authClient.GetUserReferralsCount(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &UserStats{
		AvailableUSD:        refProfile.AvailableUSD,
		PendingUSD:          earningsStats.PendingUSD,
		TotalEarnedUSD:      refProfile.TotalEarnedUSD,
		EarnedLast30Days:    earningsStats.EarnedLast30Days,
		TotalWithdrawnUSD:   refProfile.TotalWithdrawnUSD,
		ReferralsCount:      referralsCount,
		EarningsCount:       earningsStats.EarningsCount,
		CurrentPercent:      earningsStats.CurrentPercent,
		MinWithdrawalAmount: s.cfg.MinWithdrawalAmountUSD,
		MaxWithdrawalAmount: s.cfg.MaxWithdrawalAmountUSD,
	}, nil
}

func (s *Service) GetReferrerIdByToken(ctx context.Context, referralToken string) (int64, error) {
	return s.profileService.GetReferrerIdByToken(ctx, referralToken)
}

func (s *Service) GetUserProfileForUser(ctx context.Context, referrerId int64) (*profile.ProfileUserView, error) {
	return s.profileService.GetUserProfileForUser(ctx, referrerId)
}

func (s *Service) GetUserProfileForAdmin(ctx context.Context, referrerId, callerId int64) (*profile.ProfileAdminView, error) {
	return s.profileService.GetUserProfileForAdmin(ctx, referrerId, callerId)
}

func (s *Service) ListUserEarningsUser(ctx context.Context, userId int64, page, limit int) ([]earning.EarningUserView, int32, error) {
	return s.earningService.ListUserEarningsUser(ctx, userId, page, limit)
}

func (s *Service) ListUserEarningsAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]earning.EarningAdminView, int32, error) {
	return s.earningService.ListUserEarningsAdmin(ctx, userId, callerId, page, limit)
}

func (s *Service) CreateWithdrawal(ctx context.Context, param *withdrawal.CreateWithdrawalParam) (int64, error) {
	return s.withdrawalService.CreateWithdrawal(ctx, param)
}

func (s *Service) GetWithdrawalInfo(ctx context.Context) (*withdrawal.WithdrawalInfo, error) {
	return s.withdrawalService.GetWithdrawalInfo(ctx)
}

func (s *Service) ListUserWithdrawalsUser(ctx context.Context, userId int64, page, limit int) ([]withdrawal.WithdrawalUserView, int32, error) {
	return s.withdrawalService.ListUserWithdrawalsUser(ctx, userId, page, limit)
}

func (s *Service) ListUserWithdrawalsAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]withdrawal.WithdrawalAdminView, int32, error) {
	return s.withdrawalService.ListUserWithdrawalsAdmin(ctx, userId, callerId, page, limit)
}

func (s *Service) ListCreatedWithdrawals(ctx context.Context, calledId int64, page, limit int) ([]withdrawal.WithdrawalAdminView, int32, error) {
	return s.withdrawalService.ListCreatedWithdrawals(ctx, calledId, page, limit)
}

func (s *Service) ConfirmWithdrawal(ctx context.Context, param *withdrawal.ConfirmWithdrawalParam) error {
	return s.withdrawalService.ConfirmWithdrawal(ctx, param)
}

func (s *Service) CancelWithdrawalUser(ctx context.Context, withdrawalId, callerId int64) error {
	return s.withdrawalService.CancelWithdrawalUser(ctx, withdrawalId, callerId)
}

func (s *Service) CancelWithdrawalAdmin(ctx context.Context, param *withdrawal.CancelWithdrawalParam) error {
	return s.withdrawalService.CancelWithdrawalAdmin(ctx, param)
}

func (s *Service) MarkWithdrawalProcessing(ctx context.Context, withdrawalId, callerId int64) error {
	return s.withdrawalService.MarkWithdrawalProcessing(ctx, withdrawalId, callerId)
}

func (s *Service) CreateRefereeBenefit(ctx context.Context, param refereebenefit.CreateParam) (int64, error) {
	return s.refereeBenefitService.Create(ctx, param)
}

func (s *Service) UpdateRefereeBenefit(ctx context.Context, param refereebenefit.UpdateParam) error {
	return s.refereeBenefitService.Update(ctx, param)
}

func (s *Service) GetRefereeBenefit(ctx context.Context, benefitId, callerId int64) (*refereebenefit.BenefitAdminView, error) {
	return s.refereeBenefitService.Get(ctx, benefitId, callerId)
}

func (s *Service) GetRefereeBenefitByReferrer(ctx context.Context, referrerId, callerId int64) (*refereebenefit.BenefitAdminView, error) {
	return s.refereeBenefitService.GetByReferrerId(ctx, referrerId, callerId)
}

func (s *Service) GetActiveRefereeBenefitByReferrer(ctx context.Context, referrerId int64) (*refereebenefit.BenefitAdminView, error) {
	return s.refereeBenefitService.GetByReferrerIdForReferrer(ctx, referrerId)
}

func (s *Service) CreateRefereeClaim(ctx context.Context, param refereeclaim.CreateParam) (int64, error) {
	return s.refereeClaimService.Create(ctx, param)
}

func (s *Service) GetAllocatedRefereeClaim(ctx context.Context, referredUserId int64) (*refereeclaim.ClaimView, error) {
	return s.refereeClaimService.GetAllocated(ctx, referredUserId)
}

func (s *Service) ConsumeRefereeClaim(ctx context.Context, param refereeclaim.ConsumeParam) error {
	return s.refereeClaimService.Consume(ctx, param)
}

func (s *Service) GetRefereeClaimForAdmin(ctx context.Context, claimId, callerId int64) (*refereeclaim.ClaimAdminView, error) {
	return s.refereeClaimService.GetForAdmin(ctx, claimId, callerId)
}

func (s *Service) ListRefereeClaimsForAdmin(ctx context.Context, referrerId, callerId int64, page, limit int) ([]refereeclaim.ClaimAdminView, int32, error) {
	return s.refereeClaimService.ListForAdmin(ctx, referrerId, callerId, page, limit)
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
