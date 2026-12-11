package handler

import (
	"context"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/protos/gen"
	referralv0 "github.com/yeagkor/scanner-demo/protos/gen/go/referral/v0"
	"github.com/yeagkor/scanner-demo/referral/internal/service"
	refereebenefit "github.com/yeagkor/scanner-demo/referral/internal/service/referee_benefit"
	refereeclaim "github.com/yeagkor/scanner-demo/referral/internal/service/referee_claim"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *ReferralHandler) CreateRefereeBenefit(ctx context.Context, req *referralv0.CreateRefereeBenefitRequest) (*referralv0.CreateRefereeBenefitResponse, error) {
	const op = "handler.referral.CreateRefereeBenefit"

	if err := validateCreateRefereeBenefitReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	benefitId, err := h.service.CreateRefereeBenefit(ctx, refereebenefit.CreateParam{
		ReferrerId:      req.ReferrerId,
		CreatedBy:       callerId,
		DiscountPercent: int(req.DiscountPercent),
	})
	if err == nil {
		return &referralv0.CreateRefereeBenefitResponse{BenefitId: benefitId}, nil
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

func (h *ReferralHandler) UpdateRefereeBenefit(ctx context.Context, req *referralv0.UpdateRefereeBenefitRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.UpdateRefereeBenefit"

	if err := validateUpdateRefereeBenefitReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	updateParam := refereebenefit.UpdateParam{
		BenefitId: req.BenefitId,
		UpdatedBy: callerId,
	}
	if req.DiscountPercent != nil {
		discountPercent := int(*req.DiscountPercent)
		updateParam.DiscountPercent = &discountPercent
	}
	if req.IsActive != nil {
		updateParam.IsActive = req.IsActive
	}

	err = h.service.UpdateRefereeBenefit(ctx, updateParam)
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

func (h *ReferralHandler) GetRefereeBenefit(ctx context.Context, req *referralv0.GetRefereeBenefitRequest) (*referralv0.RefereeBenefitAdminView, error) {
	const op = "handler.referral.GetRefereeBenefit"

	if err := validateGetRefereeBenefitReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	benefit, err := h.service.GetRefereeBenefit(ctx, req.BenefitId, callerId)
	if err == nil {
		return toRefereeBenefitAdminView(benefit), nil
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

func (h *ReferralHandler) GetActiveRefereeBenefitByReferrer(ctx context.Context, req *referralv0.GetActiveRefereeBenefitByReferrerRequest) (*referralv0.RefereeBenefitAdminView, error) {
	const op = "handler.referral.GetActiveRefereeBenefitByReferrer"

	if err := validateGetActiveRefereeBenefitByReferrerReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	benefit, err := h.service.GetActiveRefereeBenefitByReferrer(ctx, req.ReferrerId)
	if err == nil {
		return toRefereeBenefitAdminView(benefit), nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetRefereeBenefitByReferrer(ctx context.Context, req *referralv0.GetRefereeBenefitByReferrerRequest) (*referralv0.RefereeBenefitAdminView, error) {
	const op = "handler.referral.GetRefereeBenefitByReferrer"

	if err := validateGetRefereeBenefitByReferrerReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	benefit, err := h.service.GetRefereeBenefitByReferrer(ctx, req.ReferrerId, callerId)
	if err == nil {
		return toRefereeBenefitAdminView(benefit), nil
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

func (h *ReferralHandler) CreateRefereeClaim(ctx context.Context, req *referralv0.CreateRefereeClaimRequest) (*referralv0.CreateRefereeClaimResponse, error) {
	const op = "handler.referral.CreateRefereeClaim"

	if err := validateCreateRefereeClaimReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	claimId, err := h.service.CreateRefereeClaim(ctx, refereeclaim.CreateParam{
		ReferredUserId: req.ReferredUserId,
		ReferralToken:  req.ReferralToken,
	})
	if err == nil {
		return &referralv0.CreateRefereeClaimResponse{ClaimId: claimId}, nil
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

func (h *ReferralHandler) GetAllocatedRefereeClaim(ctx context.Context, req *referralv0.GetAllocatedRefereeClaimRequest) (*referralv0.RefereeClaimView, error) {
	const op = "handler.referral.GetAllocatedRefereeClaim"

	if err := validateGetAllocatedRefereeClaimReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	claim, err := h.service.GetAllocatedRefereeClaim(ctx, req.ReferredUserId)
	if err == nil {
		return toRefereeClaimView(claim), nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) ConsumeRefereeClaim(ctx context.Context, req *referralv0.ConsumeRefereeClaimRequest) (*emptypb.Empty, error) {
	const op = "handler.referral.ConsumeRefereeClaim"

	if err := validateConsumeRefereeClaimReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.service.ConsumeRefereeClaim(ctx, refereeclaim.ConsumeParam{
		ReferredUserId: req.ReferredUserId,
		PaymentId:      req.PaymentId,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkRefereeClaimFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkAlreadyExistsError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *ReferralHandler) GetRefereeClaimForAdmin(ctx context.Context, req *referralv0.GetRefereeClaimForAdminRequest) (*referralv0.RefereeClaimAdminView, error) {
	const op = "handler.referral.GetRefereeClaimForAdmin"

	if err := validateGetRefereeClaimForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	claim, err := h.service.GetRefereeClaimForAdmin(ctx, req.ClaimId, callerId)
	if err == nil {
		return toRefereeClaimAdminView(claim), nil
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

func (h *ReferralHandler) ListRefereeClaimsForAdmin(ctx context.Context, req *referralv0.ListRefereeClaimsForAdminRequest) (*referralv0.ListRefereeClaimsForAdminResponse, error) {
	const op = "handler.referral.ListRefereeClaimsForAdmin"

	if err := validateListRefereeClaimsForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	claims, total, err := h.service.ListRefereeClaimsForAdmin(ctx, req.ReferrerId, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		protoClaims := make([]*referralv0.RefereeClaimAdminView, len(claims))
		for i := range claims {
			protoClaims[i] = toRefereeClaimAdminView(&claims[i])
		}

		return &referralv0.ListRefereeClaimsForAdminResponse{
			Claims: protoClaims,
			Total:  total,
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

func (h *ReferralHandler) checkRefereeClaimFailedPreconditionError(op string, err error) error {
	if errors.Is(err, service.ErrClaimNotAllocated) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return status.Error(codes.FailedPrecondition, gen.ErrClaimNotAllocated)
	}

	return nil
}
