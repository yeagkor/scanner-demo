package handler

import (
	"context"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/protos/gen"
	"github.com/yeagkor/scanner-demo/protos/gen/go/authctx"
	referralv0 "github.com/yeagkor/scanner-demo/protos/gen/go/referral/v0"
	"github.com/yeagkor/scanner-demo/referral/internal/client"
	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
	"github.com/yeagkor/scanner-demo/referral/internal/service/earning"
	"github.com/yeagkor/scanner-demo/referral/internal/service/withdrawal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type ReferralHandler struct {
	referralv0.UnimplementedReferralServiceServer

	log     *logger.Logger
	service ReferralService
}

func NewReferralHandler(log *logger.Logger, service ReferralService) *ReferralHandler {
	return &ReferralHandler{
		log:     log,
		service: service,
	}
}

func (h *ReferralHandler) CreateReferralProfile(ctx context.Context, req *referralv0.CreateReferralProfileRequest) (*referralv0.CreateReferralProfileResponse, error) {
	const op = "handler.referral.CreateReferralProfile"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	result, err := h.service.CreateProfile(ctx, callerId)
	if err == nil {
		return &referralv0.CreateReferralProfileResponse{
			ReferralToken: result.ReferralToken,
			ReferralUrl:   result.ReferralURL,
		}, nil
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkAlreadyExistsError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) UpdateReferralTokenForAdmin(ctx context.Context, req *referralv0.UpdateReferralTokenForAdminRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.UpdateReferralTokenForAdmin"

	if err := validateUpdateReferralTokenForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.service.UpdateReferralTokenForAdmin(ctx, req.UserId, req.ReferralToken, callerId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkAlreadyExistsError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) CreateReferralEarning(ctx context.Context, req *referralv0.CreateReferralEarningRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.CreateReferralEarning"

	if err := validateCreateReferralEarningReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.service.CreateEarning(ctx, &earning.CreateParam{
		ReferrerId:       req.ReferrerId,
		ReferredUserId:   req.ReferredUserId,
		PaymentId:        req.PaymentId,
		PaymentAmountUSD: req.PaymentAmountUsd,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkAlreadyExistsError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetUserStatsForUser(ctx context.Context, req *referralv0.GetUserStatsForUserRequest) (*referralv0.ReferralUserStats, error) {
	const op = "handler.referral.GetUserStatsForUser"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	stats, err := h.service.GetUserStatsForUser(ctx, callerId)
	if err == nil {
		return toReferralUserStats(stats), nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetUserStatsForAdmin(ctx context.Context, req *referralv0.GetUserStatsForAdminRequest) (*referralv0.ReferralUserStats, error) {
	const op = "handler.referral.GetUserStatsForAdmin"

	if err := validateGetUserStatsForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	stats, err := h.service.GetUserStatsForAdmin(ctx, req.UserId, callerId)
	if err == nil {
		return toReferralUserStats(stats), nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetReferrerIdByToken(ctx context.Context, req *referralv0.GetReferrerIdByTokenRequest) (*referralv0.GetReferrerIdByTokenResponse, error) {
	const op = "handler.referral.GetReferrerIdByToken"

	if err := validateGetReferrerIdByTokenReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	referrerId, err := h.service.GetReferrerIdByToken(ctx, req.ReferralToken)
	if err == nil {
		return &referralv0.GetReferrerIdByTokenResponse{
			ReferrerId: referrerId,
		}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetReferralProfileForUser(ctx context.Context, req *referralv0.GetReferralProfileForUserRequest) (*referralv0.ReferralProfileUserView, error) {
	const op = "handler.referral.GetReferralProfileForUser"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	profile, err := h.service.GetUserProfileForUser(ctx, callerId)
	if err == nil {
		return toReferralProfileUserView(profile), nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetReferralProfileForAdmin(ctx context.Context, req *referralv0.GetReferralProfileForAdminRequest) (*referralv0.ReferralProfileAdminView, error) {
	const op = "handler.referral.GetReferralProfileForAdmin"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	if err := validateGetReferralProfileForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	profile, err := h.service.GetUserProfileForAdmin(ctx, req.UserId, callerId)
	if err == nil {
		return toReferralProfileAdminView(profile), nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) ListUserEarningsForUser(ctx context.Context, req *referralv0.ListUserEarningsForUserRequest) (*referralv0.ListUserEarningsForUserResponse, error) {
	const op = "handler.referral.ListUserEarningsForUser"

	if err := validateListUserEarningsForUserReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	earnings, total, err := h.service.ListUserEarningsUser(ctx, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		protoEarnings := make([]*referralv0.ReferralEarningUserView, len(earnings))
		for i := range earnings {
			protoEarnings[i] = toReferralEarningUserView(&earnings[i])
		}

		return &referralv0.ListUserEarningsForUserResponse{
			Earnings: protoEarnings,
			Total:    total,
		}, nil
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) ListUserEarningsForAdmin(ctx context.Context, req *referralv0.ListUserEarningsForAdminRequest) (*referralv0.ListUserEarningsForAdminResponse, error) {
	const op = "handler.referral.ListUserEarningsForAdmin"

	if err := validateListUserEarningsForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	earnings, total, err := h.service.ListUserEarningsAdmin(ctx, req.UserId, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		protoEarnings := make([]*referralv0.ReferralEarningAdminView, len(earnings))
		for i := range earnings {
			protoEarnings[i] = toReferralEarningAdminView(&earnings[i])
		}

		return &referralv0.ListUserEarningsForAdminResponse{
			Earnings: protoEarnings,
			Total:    total,
		}, nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) CreateWithdrawal(ctx context.Context, req *referralv0.CreateWithdrawalRequest) (*referralv0.CreateWithdrawalResponse, error) {
	const op = "handler.referral.CreateWithdrawal"

	if err := validateCreateWithdrawalReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	createParam := &withdrawal.CreateWithdrawalParam{
		ReferrerId: callerId,
		AmountUSD:  req.AmountUsd,
		TotpCode:   req.TotpCode,
	}

	switch details := req.Method.(type) {
	case *referralv0.CreateWithdrawalRequest_Crypto:
		createParam.Method = entity.WithdrawalMethodCrypto
		createParam.CryptoDetails = &withdrawal.CreateCryptoWithdrawalDetails{
			CryptoCurrency: details.Crypto.CryptoCurrency,
			CryptoNetwork:  details.Crypto.CryptoNetwork,
			ToAddress:      details.Crypto.ToAddress,
		}
	default:
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalMethod)
	}

	withdrawalId, err := h.service.CreateWithdrawal(ctx, createParam)
	if err == nil {
		return &referralv0.CreateWithdrawalResponse{
			WithdrawalId: withdrawalId,
		}, nil
	}

	if errors.Is(err, service.ErrNotEnoughBalance) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.ResourceExhausted, gen.ErrNotEnoughBalance)
	}
	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetWithdrawalInfo(ctx context.Context, req *referralv0.GetWithdrawalInfoRequest) (*referralv0.GetWithdrawalInfoResponse, error) {
	const op = "handler.referral.GetWithdrawalInfo"

	info, err := h.service.GetWithdrawalInfo(ctx)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return toGetWithdrawalInfoResponse(info), nil
}

func (h *ReferralHandler) ListUserWithdrawalsForUser(ctx context.Context, req *referralv0.ListUserWithdrawalsForUserRequest) (*referralv0.ListUserWithdrawalsForUserResponse, error) {
	const op = "handler.referral.ListUserWithdrawalsForUser"

	if err := validateListUserWithdrawalsForUserReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	withdrawals, total, err := h.service.ListUserWithdrawalsUser(ctx, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		protoWithdrawals := make([]*referralv0.WithdrawalUserView, len(withdrawals))
		for i := range withdrawals {
			protoWithdrawals[i] = toWithdrawalUserView(&withdrawals[i])
		}

		return &referralv0.ListUserWithdrawalsForUserResponse{
			Withdrawals: protoWithdrawals,
			Total:       total,
		}, nil
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) ListUserWithdrawalsForAdmin(ctx context.Context, req *referralv0.ListUserWithdrawalsForAdminRequest) (*referralv0.ListUserWithdrawalsForAdminResponse, error) {
	const op = "handler.referral.ListUserWithdrawalsForAdmin"

	if err := validateListUserWithdrawalsForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	withdrawals, total, err := h.service.ListUserWithdrawalsAdmin(ctx, req.UserId, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		protoWithdrawals := make([]*referralv0.WithdrawalAdminView, len(withdrawals))
		for i := range withdrawals {
			protoWithdrawals[i] = toWithdrawalAdminView(&withdrawals[i])
		}

		return &referralv0.ListUserWithdrawalsForAdminResponse{
			Withdrawals: protoWithdrawals,
			Total:       total,
		}, nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) ListCreatedWithdrawals(ctx context.Context, req *referralv0.ListCreatedWithdrawalsRequest) (*referralv0.ListCreatedWithdrawalsResponse, error) {
	const op = "handler.referral.ListCreatedWithdrawals"

	if err := validateListCreatedWithdrawalsReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	withdrawals, total, err := h.service.ListCreatedWithdrawals(ctx, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		protoWithdrawals := make([]*referralv0.WithdrawalAdminView, len(withdrawals))
		for i := range withdrawals {
			protoWithdrawals[i] = toWithdrawalAdminView(&withdrawals[i])
		}

		return &referralv0.ListCreatedWithdrawalsResponse{
			Withdrawals: protoWithdrawals,
			Total:       total,
		}, nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) ConfirmWithdrawal(ctx context.Context, req *referralv0.ConfirmWithdrawalRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.ConfirmWithdrawal"

	if err := validateConfirmWithdrawalReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	confirmParam := &withdrawal.ConfirmWithdrawalParam{
		WithdrawalId: req.WithdrawalId,
		CallerId:     callerId,
	}

	switch details := req.Method.(type) {
	case *referralv0.ConfirmWithdrawalRequest_Crypto:
		confirmParam.CryptoDetails = &withdrawal.ConfirmCryptoWithdrawalDetails{
			AmountCrypto: details.Crypto.AmountCrypto,
			FeeCrypto:    details.Crypto.FeeCrypto,
		}
	default:
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidWithdrawalMethod)
	}

	err = h.service.ConfirmWithdrawal(ctx, confirmParam)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) CancelWithdrawalUser(ctx context.Context, req *referralv0.CancelWithdrawalUserRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.CancelWithdrawalUser"

	if err := validateCancelWithdrawalUserReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.service.CancelWithdrawalUser(ctx, req.WithdrawalId, callerId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) CancelWithdrawalAdmin(ctx context.Context, req *referralv0.CancelWithdrawalAdminRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.CancelWithdrawalAdmin"

	if err := validateCancelWithdrawalAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.service.CancelWithdrawalAdmin(ctx, &withdrawal.CancelWithdrawalParam{
		WithdrawalId:       req.WithdrawalId,
		CallerId:           callerId,
		CancellationReason: req.CancellationReason,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) MarkWithdrawalProcessing(ctx context.Context, req *referralv0.MarkWithdrawalProcessingRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.MarkWithdrawalProcessing"

	if err := validateMarkWithdrawalProcessingReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.service.MarkWithdrawalProcessing(ctx, req.WithdrawalId, callerId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) getAndValidateCallerId(ctx context.Context, op string) (int64, error) {
	callerId, err := authctx.GetCallerId(ctx)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return 0, status.Error(codes.Unauthenticated, err.Error())
	}

	if callerId <= 0 {
		h.log.Error(fmt.Sprintf("%s: validate failed: %v", op, gen.ErrInvalidCallerId))
		return 0, status.Error(codes.InvalidArgument, gen.ErrInvalidCallerId)
	}

	return callerId, nil
}

func (h *ReferralHandler) checkGRPCError(op string, err error) error {
	var grpcError client.GRPCError
	if errors.As(err, &grpcError) {
		if grpcError.Code == codes.Internal {
			h.log.Error(fmt.Sprintf("%s: %s", op, grpcError.Message))
		} else {
			h.log.Warn(fmt.Sprintf("%s: %s", op, grpcError.Message))
		}

		return status.Error(grpcError.Code, grpcError.Message)
	}

	return nil
}

func (h *ReferralHandler) checkInvalidArgumentError(op string, err error) error {
	if errors.Is(err, service.ErrInvalidLimit) ||
		errors.Is(err, service.ErrInvalidPage) ||
		errors.Is(err, service.ErrInvalidWithdrawalMethod) ||
		errors.Is(err, service.ErrAmountUSDLessMin) ||
		errors.Is(err, service.ErrAmountUSDMoreMax) ||
		errors.Is(err, service.ErrUnsupportedCryptoCurrency) ||
		errors.Is(err, service.ErrUnsupportedCryptoNetwork) ||
		errors.Is(err, service.ErrInvalidReferralToken) ||
		errors.Is(err, service.ErrInvalidDiscountPercent) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrInvalidLimit
		if errors.Is(err, service.ErrInvalidPage) {
			message = gen.ErrInvalidPage
		} else if errors.Is(err, service.ErrInvalidWithdrawalMethod) {
			message = gen.ErrInvalidWithdrawalMethod
		} else if errors.Is(err, service.ErrAmountUSDLessMin) {
			message = gen.ErrAmountUSDLessMin
		} else if errors.Is(err, service.ErrAmountUSDMoreMax) {
			message = gen.ErrAmountUSDMoreMax
		} else if errors.Is(err, service.ErrUnsupportedCryptoCurrency) {
			message = gen.ErrUnsupportedCryptoCurrency
		} else if errors.Is(err, service.ErrUnsupportedCryptoNetwork) {
			message = gen.ErrUnsupportedCryptoNetwork
		} else if errors.Is(err, service.ErrInvalidReferralToken) {
			message = gen.ErrInvalidReferralToken
		} else if errors.Is(err, service.ErrInvalidDiscountPercent) {
			message = gen.ErrInvalidDiscountPercent
		}

		return status.Error(codes.InvalidArgument, message)
	}

	return nil
}

func (h *ReferralHandler) checkNotFoundError(op string, err error) error {
	if errors.Is(err, service.ErrUserNotFound) ||
		errors.Is(err, service.ErrReferrerNotFound) ||
		errors.Is(err, service.ErrReferredUserNotFound) ||
		errors.Is(err, service.ErrProfileNotFound) ||
		errors.Is(err, service.ErrEarningNotFound) ||
		errors.Is(err, service.ErrWithdrawalNotFound) ||
		errors.Is(err, service.ErrBenefitNotFound) ||
		errors.Is(err, service.ErrClaimNotFound) ||
		errors.Is(err, service.ErrCreatedByNotFound) ||
		errors.Is(err, service.ErrUpdatedByNotFound) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrUserNotFound
		if errors.Is(err, service.ErrReferrerNotFound) {
			message = gen.ErrReferrerNotFound
		} else if errors.Is(err, service.ErrReferredUserNotFound) {
			message = gen.ErrReferredUserNotFound
		} else if errors.Is(err, service.ErrProfileNotFound) {
			message = gen.ErrProfileNotFound
		} else if errors.Is(err, service.ErrEarningNotFound) {
			message = gen.ErrEarningNotFound
		} else if errors.Is(err, service.ErrWithdrawalNotFound) {
			message = gen.ErrWithdrawalNotFound
		} else if errors.Is(err, service.ErrBenefitNotFound) {
			message = gen.ErrBenefitNotFound
		} else if errors.Is(err, service.ErrClaimNotFound) {
			message = gen.ErrClaimNotFound
		} else if errors.Is(err, service.ErrCreatedByNotFound) {
			message = gen.ErrCreatedByNotFound
		} else if errors.Is(err, service.ErrUpdatedByNotFound) {
			message = gen.ErrUpdatedByNotFound
		}

		return status.Error(codes.NotFound, message)
	}

	return nil
}

func (h *ReferralHandler) checkFailedPreconditionError(op string, err error) error {
	if errors.Is(err, service.ErrUserHasActiveWithdrawal) ||
		errors.Is(err, service.ErrWithdrawalStatusNotCreated) ||
		errors.Is(err, service.ErrWithdrawalStatusNotProcessing) ||
		errors.Is(err, service.ErrWithdrawalCompleted) ||
		errors.Is(err, service.ErrWithdrawalCancelled) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrUserHasActiveWithdrawal
		if errors.Is(err, service.ErrWithdrawalStatusNotCreated) {
			message = gen.ErrWithdrawalStatusNotCreated
		} else if errors.Is(err, service.ErrWithdrawalStatusNotProcessing) {
			message = gen.ErrWithdrawalStatusNotProcessing
		} else if errors.Is(err, service.ErrWithdrawalCompleted) {
			message = gen.ErrWithdrawalCompleted
		} else if errors.Is(err, service.ErrWithdrawalCancelled) {
			message = gen.ErrWithdrawalCancelled
		}

		return status.Error(codes.FailedPrecondition, message)
	}

	return nil
}

func (h *ReferralHandler) checkAlreadyExistsError(op string, err error) error {
	if errors.Is(err, service.ErrProfileAlreadyExists) ||
		errors.Is(err, service.ErrEarningAlreadyExists) ||
		errors.Is(err, service.ErrReferralTokenAlreadyExists) ||
		errors.Is(err, service.ErrBenefitAlreadyExists) ||
		errors.Is(err, service.ErrClaimAlreadyExists) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrProfileAlreadyExists
		if errors.Is(err, service.ErrEarningAlreadyExists) {
			message = gen.ErrEarningAlreadyExists
		} else if errors.Is(err, service.ErrReferralTokenAlreadyExists) {
			message = gen.ErrReferralTokenAlreadyExists
		} else if errors.Is(err, service.ErrBenefitAlreadyExists) {
			message = gen.ErrBenefitAlreadyExists
		} else if errors.Is(err, service.ErrClaimAlreadyExists) {
			message = gen.ErrClaimAlreadyExists
		}

		return status.Error(codes.AlreadyExists, message)
	}

	return nil
}

func (h *ReferralHandler) checkPermissionDeniedError(op string, err error) error {
	if errors.Is(err, service.ErrNotAdmin) ||
		errors.Is(err, service.ErrWithdrawalAccessDenied) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrNotAdmin
		if errors.Is(err, service.ErrWithdrawalAccessDenied) {
			message = gen.ErrWithdrawalAccessDenied
		}

		return status.Error(codes.PermissionDenied, message)
	}

	return nil
}
