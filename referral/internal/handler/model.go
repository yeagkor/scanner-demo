package handler

import (
	"context"

	"github.com/yeagkor/scanner-demo/protos/gen"
	referralv0 "github.com/yeagkor/scanner-demo/protos/gen/go/referral/v0"
	"github.com/yeagkor/scanner-demo/referral/internal/service/earning"
	"github.com/yeagkor/scanner-demo/referral/internal/service/profile"
	refereebenefit "github.com/yeagkor/scanner-demo/referral/internal/service/referee_benefit"
	refereeclaim "github.com/yeagkor/scanner-demo/referral/internal/service/referee_claim"
	"github.com/yeagkor/scanner-demo/referral/internal/service/referral"
	"github.com/yeagkor/scanner-demo/referral/internal/service/withdrawal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ReferralService interface {
	CreateProfile(ctx context.Context, userId int64) (*profile.CreateProfileResult, error)
	UpdateReferralTokenForAdmin(ctx context.Context, userId int64, referralToken string, callerId int64) error
	CreateEarning(ctx context.Context, param *earning.CreateParam) error
	GetUserStatsForUser(ctx context.Context, userId int64) (*referral.UserStats, error)
	GetUserStatsForAdmin(ctx context.Context, userId, callerId int64) (*referral.UserStats, error)
	GetReferrerIdByToken(ctx context.Context, referralToken string) (int64, error)
	GetUserProfileForUser(ctx context.Context, referrerId int64) (*profile.ProfileUserView, error)
	GetUserProfileForAdmin(ctx context.Context, referrerId, callerId int64) (*profile.ProfileAdminView, error)
	CreateRefereeBenefit(ctx context.Context, param refereebenefit.CreateParam) (int64, error)
	UpdateRefereeBenefit(ctx context.Context, param refereebenefit.UpdateParam) error
	GetRefereeBenefit(ctx context.Context, benefitId, callerId int64) (*refereebenefit.BenefitAdminView, error)
	GetRefereeBenefitByReferrer(ctx context.Context, referrerId, callerId int64) (*refereebenefit.BenefitAdminView, error)
	GetActiveRefereeBenefitByReferrer(ctx context.Context, referrerId int64) (*refereebenefit.BenefitAdminView, error)
	CreateRefereeClaim(ctx context.Context, param refereeclaim.CreateParam) (int64, error)
	GetAllocatedRefereeClaim(ctx context.Context, referredUserId int64) (*refereeclaim.ClaimView, error)
	ConsumeRefereeClaim(ctx context.Context, param refereeclaim.ConsumeParam) error
	GetRefereeClaimForAdmin(ctx context.Context, claimId, callerId int64) (*refereeclaim.ClaimAdminView, error)
	ListRefereeClaimsForAdmin(ctx context.Context, referrerId, callerId int64, page, limit int) ([]refereeclaim.ClaimAdminView, int32, error)
	ListUserEarningsUser(ctx context.Context, userId int64, page, limit int) ([]earning.EarningUserView, int32, error)
	ListUserEarningsAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]earning.EarningAdminView, int32, error)
	CreateWithdrawal(ctx context.Context, param *withdrawal.CreateWithdrawalParam) (int64, error)
	GetWithdrawalInfo(ctx context.Context) (*withdrawal.WithdrawalInfo, error)
	ListUserWithdrawalsUser(ctx context.Context, userId int64, page, limit int) ([]withdrawal.WithdrawalUserView, int32, error)
	ListUserWithdrawalsAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]withdrawal.WithdrawalAdminView, int32, error)
	ListCreatedWithdrawals(ctx context.Context, callerId int64, page, limit int) ([]withdrawal.WithdrawalAdminView, int32, error)
	ConfirmWithdrawal(ctx context.Context, param *withdrawal.ConfirmWithdrawalParam) error
	CancelWithdrawalUser(ctx context.Context, withdrawalId, callerId int64) error
	CancelWithdrawalAdmin(ctx context.Context, param *withdrawal.CancelWithdrawalParam) error
	MarkWithdrawalProcessing(ctx context.Context, withdrawalId, callerId int64) error
}

func validateCreateReferralEarningReq(req *referralv0.CreateReferralEarningRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.ReferrerId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferrerId)
	}
	if req.ReferredUserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferredUserId)
	}
	if req.PaymentId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentId)
	}
	if req.PaymentAmountUsd <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentAmountUSD)
	}

	return nil
}

func validateGetUserStatsForAdminReq(req *referralv0.GetUserStatsForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateGetReferrerIdByTokenReq(req *referralv0.GetReferrerIdByTokenRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.ReferralToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferralToken)
	}

	return nil
}

func validateGetReferralProfileForAdminReq(req *referralv0.GetReferralProfileForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateListUserEarningsForUserReq(req *referralv0.ListUserEarningsForUserRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Page <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPage)
	}
	if req.Limit <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	return nil
}

func validateListUserEarningsForAdminReq(req *referralv0.ListUserEarningsForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}
	if req.Page <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPage)
	}
	if req.Limit <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	return nil
}

func validateCreateWithdrawalReq(req *referralv0.CreateWithdrawalRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.AmountUsd <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidAmountUSD)
	}
	if req.Method == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilWithdrawalMethod)
	}
	if req.TotpCode != nil && *req.TotpCode == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
	}

	switch details := req.Method.(type) {
	case *referralv0.CreateWithdrawalRequest_Crypto:
		if details.Crypto == nil {
			return status.Error(codes.InvalidArgument, gen.ErrNilWithdrawalMethod)
		}
		if details.Crypto.CryptoCurrency == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidCryptoCurrency)
		}
		if details.Crypto.CryptoNetwork == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidCryptoNetwork)
		}
		if details.Crypto.ToAddress == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidToAddress)
		}

		return nil
	}

	return status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalMethod)
}

func validateListUserWithdrawalsForUserReq(req *referralv0.ListUserWithdrawalsForUserRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Page <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPage)
	}
	if req.Limit <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	return nil
}

func validateListUserWithdrawalsForAdminReq(req *referralv0.ListUserWithdrawalsForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}
	if req.Page <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPage)
	}
	if req.Limit <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	return nil
}

func validateListCreatedWithdrawalsReq(req *referralv0.ListCreatedWithdrawalsRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Page <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPage)
	}
	if req.Limit <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	return nil
}

func validateConfirmWithdrawalReq(req *referralv0.ConfirmWithdrawalRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.WithdrawalId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalId)
	}
	if req.Method == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilWithdrawalMethod)
	}

	switch details := req.Method.(type) {
	case *referralv0.ConfirmWithdrawalRequest_Crypto:
		if details.Crypto == nil {
			return status.Error(codes.InvalidArgument, gen.ErrNilWithdrawalMethod)
		}
		if details.Crypto.AmountCrypto <= 0 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidAmountCrypto)
		}
		if details.Crypto.FeeCrypto < 0 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidFeeCrypto)
		}

		return nil
	}

	return status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalMethod)
}

func validateCancelWithdrawalUserReq(req *referralv0.CancelWithdrawalUserRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.WithdrawalId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalId)
	}

	return nil
}

func validateCancelWithdrawalAdminReq(req *referralv0.CancelWithdrawalAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.WithdrawalId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalId)
	}

	if req.CancellationReason != nil {
		if *req.CancellationReason == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidCancellationReason)
		}
	}

	return nil
}

func validateMarkWithdrawalProcessingReq(req *referralv0.MarkWithdrawalProcessingRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.WithdrawalId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalId)
	}

	return nil
}

func toReferralUserStats(stats *referral.UserStats) *referralv0.ReferralUserStats {
	return &referralv0.ReferralUserStats{
		AvailableUsd:        stats.AvailableUSD,
		PendingUsd:          stats.PendingUSD,
		TotalEarnedUsd:      stats.TotalEarnedUSD,
		EarnedLast30Days:    stats.EarnedLast30Days,
		TotalWithdrawnUsd:   stats.TotalWithdrawnUSD,
		ReferralsCount:      stats.ReferralsCount,
		EarningsCount:       stats.EarningsCount,
		CurrentPercent:      stats.CurrentPercent,
		MinWithdrawalAmount: stats.MinWithdrawalAmount,
		MaxWithdrawalAmount: stats.MaxWithdrawalAmount,
	}
}

func toReferralProfileUserView(profile *profile.ProfileUserView) *referralv0.ReferralProfileUserView {
	return &referralv0.ReferralProfileUserView{
		ReferralUrl:       profile.ReferralURL,
		ReferralToken:     profile.ReferralToken,
		Status:            string(profile.Status),
		AvailableUsd:      profile.AvailableUSD,
		TotalEarnedUsd:    profile.TotalEarnedUSD,
		TotalWithdrawnUsd: profile.TotalWithdrawnUSD,
	}
}

func toReferralProfileAdminView(profile *profile.ProfileAdminView) *referralv0.ReferralProfileAdminView {
	return &referralv0.ReferralProfileAdminView{
		ReferrerId:        profile.ReferrerId,
		ReferralUrl:       profile.ReferralURL,
		ReferralToken:     profile.ReferralToken,
		Status:            string(profile.Status),
		AvailableUsd:      profile.AvailableUSD,
		TotalEarnedUsd:    profile.TotalEarnedUSD,
		TotalWithdrawnUsd: profile.TotalWithdrawnUSD,
		CreatedAt:         timestamppb.New(profile.CreatedAt),
		UpdatedAt:         timestamppb.New(profile.UpdatedAt),
	}
}

func toReferralEarningUserView(earning *earning.EarningUserView) *referralv0.ReferralEarningUserView {
	return &referralv0.ReferralEarningUserView{
		EarningId:        earning.EarningId,
		ReferredUserId:   earning.ReferredUserId,
		PaymentAmountUsd: earning.PaymentAmountUSD,
		Percent:          int32(earning.Percent),
		AmountUsd:        earning.AmountUSD,
		BalanceApplied:   earning.BalanceApplied,
		AvailableAt:      timestamppb.New(earning.AvailableAt),
		Reversed:         earning.Reversed,
	}
}

func toReferralEarningAdminView(earning *earning.EarningAdminView) *referralv0.ReferralEarningAdminView {
	var reversedAt *timestamppb.Timestamp
	if earning.ReversedAt != nil {
		reversedAt = timestamppb.New(*earning.ReversedAt)
	}

	return &referralv0.ReferralEarningAdminView{
		EarningId:        earning.EarningId,
		ReferrerId:       earning.ReferrerId,
		ReferredUserId:   earning.ReferredUserId,
		PaymentId:        earning.PaymentId,
		PaymentAmountUsd: earning.PaymentAmountUSD,
		Percent:          int32(earning.Percent),
		AmountUsd:        earning.AmountUSD,
		BalanceApplied:   earning.BalanceApplied,
		CreatedAt:        timestamppb.New(earning.CreatedAt),
		UpdatedAt:        timestamppb.New(earning.UpdatedAt),
		AvailableAt:      timestamppb.New(earning.AvailableAt),
		Reversed:         earning.Reversed,
		ReversedAt:       reversedAt,
	}
}

func toGetWithdrawalInfoResponse(info *withdrawal.WithdrawalInfo) *referralv0.GetWithdrawalInfoResponse {
	cryptoMethods := make(map[string]*referralv0.Networks, len(info.CryptoMethods))
	for coin, networks := range info.CryptoMethods {
		cryptoMethods[coin] = &referralv0.Networks{
			Networks: networks,
		}
	}

	return &referralv0.GetWithdrawalInfoResponse{
		MinWithdrawalAmount: info.MinWithdrawalAmount,
		MaxWithdrawalAmount: info.MaxWithdrawalAmount,
		CryptoMethods:       cryptoMethods,
	}
}

func toCryptoWithdrawalUserView(withdrawal *withdrawal.CryptoWithdrawalUserView) *referralv0.CryptoWithdrawalUserView {
	if withdrawal == nil {
		return nil
	}

	return &referralv0.CryptoWithdrawalUserView{
		CryptoCurrency: withdrawal.CryptoCurrency,
		CryptoNetwork:  withdrawal.CryptoNetwork,
		ToAddress:      withdrawal.ToAddress,
		AmountCrypto:   withdrawal.AmountCrypto,
		FeeCrypto:      withdrawal.FeeCrypto,
	}
}

func toCryptoWithdrawalAdminView(withdrawal *withdrawal.CryptoWithdrawalAdminView) *referralv0.CryptoWithdrawalAdminView {
	if withdrawal == nil {
		return nil
	}

	return &referralv0.CryptoWithdrawalAdminView{
		CryptoCurrency: withdrawal.CryptoCurrency,
		CryptoNetwork:  withdrawal.CryptoNetwork,
		ToAddress:      withdrawal.ToAddress,
		AmountCrypto:   withdrawal.AmountCrypto,
		FeeCrypto:      withdrawal.FeeCrypto,
	}
}

func toWithdrawalUserView(withdrawal *withdrawal.WithdrawalUserView) *referralv0.WithdrawalUserView {
	var completedAt, cancelledAt *timestamppb.Timestamp

	if withdrawal.CompletedAt != nil {
		completedAt = timestamppb.New(*withdrawal.CompletedAt)
	}
	if withdrawal.CancelledAt != nil {
		cancelledAt = timestamppb.New(*withdrawal.CancelledAt)
	}

	return &referralv0.WithdrawalUserView{
		WithdrawalId:       withdrawal.WithdrawalId,
		AmountUsd:          withdrawal.AmountUSD,
		Status:             string(withdrawal.Status),
		Method:             string(withdrawal.Method),
		CreatedAt:          timestamppb.New(withdrawal.CreatedAt),
		CompletedAt:        completedAt,
		CancelledAt:        cancelledAt,
		CancellationReason: withdrawal.CancellationReason,
		Crypto:             toCryptoWithdrawalUserView(withdrawal.Crypto),
	}
}

func toWithdrawalAdminView(withdrawal *withdrawal.WithdrawalAdminView) *referralv0.WithdrawalAdminView {
	var completedAt, cancelledAt *timestamppb.Timestamp

	if withdrawal.CompletedAt != nil {
		completedAt = timestamppb.New(*withdrawal.CompletedAt)
	}
	if withdrawal.CancelledAt != nil {
		cancelledAt = timestamppb.New(*withdrawal.CancelledAt)
	}

	return &referralv0.WithdrawalAdminView{
		WithdrawalId:       withdrawal.WithdrawalId,
		ReferrerId:         withdrawal.ReferrerId,
		ProcessedBy:        withdrawal.ProcessedBy,
		AmountUsd:          withdrawal.AmountUSD,
		Status:             string(withdrawal.Status),
		Method:             string(withdrawal.Method),
		CreatedAt:          timestamppb.New(withdrawal.CreatedAt),
		UpdatedAt:          timestamppb.New(withdrawal.UpdatedAt),
		CompletedAt:        completedAt,
		CancelledAt:        cancelledAt,
		CancellationReason: withdrawal.CancellationReason,
		Crypto:             toCryptoWithdrawalAdminView(withdrawal.Crypto),
	}
}

func validateUpdateReferralTokenForAdminReq(req *referralv0.UpdateReferralTokenForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}
	if req.ReferralToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferralToken)
	}

	return nil
}

func validateCreateRefereeBenefitReq(req *referralv0.CreateRefereeBenefitRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ReferrerId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferrerId)
	}
	if req.DiscountPercent <= 0 || req.DiscountPercent > 100 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidDiscountPercent)
	}

	return nil
}

func validateUpdateRefereeBenefitReq(req *referralv0.UpdateRefereeBenefitRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.BenefitId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidBenefitId)
	}
	if req.DiscountPercent != nil {
		if *req.DiscountPercent <= 0 || *req.DiscountPercent > 100 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidDiscountPercent)
		}
	}

	return nil
}

func validateGetRefereeBenefitReq(req *referralv0.GetRefereeBenefitRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.BenefitId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidBenefitId)
	}

	return nil
}

func validateGetActiveRefereeBenefitByReferrerReq(req *referralv0.GetActiveRefereeBenefitByReferrerRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ReferrerId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferrerId)
	}

	return nil
}

func validateGetRefereeBenefitByReferrerReq(req *referralv0.GetRefereeBenefitByReferrerRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ReferrerId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferrerId)
	}

	return nil
}

func validateCreateRefereeClaimReq(req *referralv0.CreateRefereeClaimRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ReferredUserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferredUserId)
	}
	if req.ReferralToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferralToken)
	}

	return nil
}

func validateGetAllocatedRefereeClaimReq(req *referralv0.GetAllocatedRefereeClaimRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ReferredUserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferredUserId)
	}

	return nil
}

func validateConsumeRefereeClaimReq(req *referralv0.ConsumeRefereeClaimRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ReferredUserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferredUserId)
	}
	if req.PaymentId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentId)
	}

	return nil
}

func validateGetRefereeClaimForAdminReq(req *referralv0.GetRefereeClaimForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ClaimId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidClaimId)
	}

	return nil
}

func validateListRefereeClaimsForAdminReq(req *referralv0.ListRefereeClaimsForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.ReferrerId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidReferrerId)
	}
	if req.Page <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPage)
	}
	if req.Limit <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	return nil
}

func toRefereeBenefitAdminView(benefit *refereebenefit.BenefitAdminView) *referralv0.RefereeBenefitAdminView {
	return &referralv0.RefereeBenefitAdminView{
		BenefitId:       benefit.BenefitId,
		ReferrerId:      benefit.ReferrerId,
		CreatedBy:       benefit.CreatedBy,
		UpdatedBy:       benefit.UpdatedBy,
		DiscountPercent: int32(benefit.DiscountPercent),
		IsActive:        benefit.IsActive,
		CreatedAt:       timestamppb.New(benefit.CreatedAt),
		UpdatedAt:       timestamppb.New(benefit.UpdatedAt),
	}
}

func toRefereeClaimView(claim *refereeclaim.ClaimView) *referralv0.RefereeClaimView {
	var consumedAt *timestamppb.Timestamp
	if claim.ConsumedAt != nil {
		consumedAt = timestamppb.New(*claim.ConsumedAt)
	}

	return &referralv0.RefereeClaimView{
		ClaimId:         claim.ClaimId,
		ReferredUserId:  claim.ReferredUserId,
		ReferrerId:      claim.ReferrerId,
		ReferralToken:   claim.ReferralToken,
		DiscountPercent: int32(claim.DiscountPercent),
		Status:          string(claim.Status),
		CreatedAt:       timestamppb.New(claim.CreatedAt),
		UpdatedAt:       timestamppb.New(claim.UpdatedAt),
		ConsumedAt:      consumedAt,
	}
}

func toRefereeClaimAdminView(claim *refereeclaim.ClaimAdminView) *referralv0.RefereeClaimAdminView {
	var consumedAt *timestamppb.Timestamp
	if claim.ConsumedAt != nil {
		consumedAt = timestamppb.New(*claim.ConsumedAt)
	}

	return &referralv0.RefereeClaimAdminView{
		ClaimId:           claim.ClaimId,
		ReferredUserId:    claim.ReferredUserId,
		ReferrerId:        claim.ReferrerId,
		ConsumedPaymentId: claim.ConsumedPaymentId,
		ReferralToken:     claim.ReferralToken,
		DiscountPercent:   int32(claim.DiscountPercent),
		Status:            string(claim.Status),
		CreatedAt:         timestamppb.New(claim.CreatedAt),
		UpdatedAt:         timestamppb.New(claim.UpdatedAt),
		ConsumedAt:        consumedAt,
	}
}
