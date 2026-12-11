package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/protos/gen"
	"github.com/yeagkor/scanner-demo/protos/gen/go/authctx"
	subscriptionv0 "github.com/yeagkor/scanner-demo/protos/gen/go/subscription/v0"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
	planpricing "github.com/yeagkor/scanner-demo/subscription/internal/service/plan_pricing"
	subscriptionplan "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_plan"
	usersubscription "github.com/yeagkor/scanner-demo/subscription/internal/service/user_subscription"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type SubscriptionHandler struct {
	subscriptionv0.UnimplementedSubscriptionServiceServer

	log                 *logger.Logger
	subscriptionService SubscriptionService
}

func NewSubscriptionHandler(log *logger.Logger, subscriptionService SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		log:                 log,
		subscriptionService: subscriptionService,
	}
}

func (h *SubscriptionHandler) CreateSubscriptionPlan(ctx context.Context, req *subscriptionv0.CreateSubscriptionPlanRequest) (*subscriptionv0.CreateSubscriptionPlanResponse, error) {
	const op = "handler.subscription.CreateSubscriptionPlan"

	if err := validateCreateSubscriptionPlanReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	features, err := toRawJson(req.Features)
	if err != nil {
		h.log.Warn(fmt.Sprintf("%s: failed to convert to rawJson: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidFeatures)
	}
	limits, err := toRawJson(req.Limits)
	if err != nil {
		h.log.Warn(fmt.Sprintf("%s: failed to convert to rawJson: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidLimits)
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	planId, err := h.subscriptionService.CreateSubscriptionPlan(ctx, subscriptionplan.CreateParam{
		CreatedBy:    callerId,
		Name:         req.Name,
		Description:  req.Description,
		Tier:         req.Tier,
		DisplayOrder: req.DisplayOrder,
		Features:     features,
		Limits:       limits,
		IsActive:     req.IsActive,
	})
	if err == nil {
		return &subscriptionv0.CreateSubscriptionPlanResponse{
			PlanId: planId,
		}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}

	if errors.Is(err, service.ErrPlanNameAlreadyExists) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		return nil, status.Error(codes.AlreadyExists, gen.ErrPlanNameAlreadyExists)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) GetSubscriptionPlan(ctx context.Context, req *subscriptionv0.GetSubscriptionPlanRequest) (*subscriptionv0.SubscriptionPlan, error) {
	const op = "handler.subscription.GetSubscriptionPlan"

	if err := validateGetSubscriptionPlanReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	plan, err := h.subscriptionService.GetSubscriptionPlan(ctx, req.PlanId, callerId)
	if err == nil {
		protoPlan, err := toSubscriptionPlan(plan)
		if err != nil {
			h.log.Error(fmt.Sprintf("%s: %v", op, err))
			return nil, status.Error(codes.Internal, gen.ErrInternal)
		}

		return protoPlan, nil
	}
	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) ListSubscriptionPlans(ctx context.Context, req *subscriptionv0.ListSubscriptionPlansRequest) (*subscriptionv0.ListSubscriptionPlansResponse, error) {
	const op = "handler.subscription.ListSubscriptionPlans"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	plans, err := h.subscriptionService.ListSubscriptionPlans(ctx, callerId)
	if err != nil {
		if err := h.checkNotFoundError(err, op); err != nil {
			return nil, err
		}
		if err := h.checkNotAdminError(err, op); err != nil {
			return nil, err
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoPlans := make([]*subscriptionv0.SubscriptionPlan, len(plans))
	for i, plan := range plans {
		protoPlan, err := toSubscriptionPlan(&plan)
		if err != nil {
			h.log.Error(fmt.Sprintf("%s: %v", op, err))
			return nil, status.Error(codes.Internal, gen.ErrInternal)
		}

		protoPlans[i] = protoPlan
	}

	return &subscriptionv0.ListSubscriptionPlansResponse{
		Plans: protoPlans,
		Total: int32(len(protoPlans)),
	}, nil
}

func (h *SubscriptionHandler) UpdateSubscriptionPlan(ctx context.Context, req *subscriptionv0.UpdateSubscriptionPlanRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.UpdateSubscriptionPlan"

	if err := validateUpdateSubscriptionPlanReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	var features, limits *json.RawMessage
	if req.Features != nil {
		jsonFeatures, err := toRawJson(req.Features)
		if err != nil {
			h.log.Warn(fmt.Sprintf("%s: failed to convert to rawJson: %v", op, err))
			return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidFeatures)
		}
		features = &jsonFeatures
	}
	if req.Limits != nil {
		jsonLimits, err := toRawJson(req.Limits)
		if err != nil {
			h.log.Warn(fmt.Sprintf("%s: failed to convert to rawJson: %v", op, err))
			return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidLimits)
		}
		limits = &jsonLimits
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.subscriptionService.UpdateSubscriptionPlan(ctx, subscriptionplan.UpdateParam{
		PlanId:       req.PlanId,
		UpdatedBy:    callerId,
		Name:         req.Name,
		Description:  req.Description,
		Tier:         req.Tier,
		DisplayOrder: req.DisplayOrder,
		Features:     features,
		Limits:       limits,
		IsActive:     req.IsActive,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}
	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}
	if errors.Is(err, service.ErrPlanNameAlreadyExists) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		return nil, status.Error(codes.AlreadyExists, gen.ErrPlanNameAlreadyExists)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) DeleteSubscriptionPlan(ctx context.Context, req *subscriptionv0.DeleteSubscriptionPlanRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.DeleteSubscriptionPlan"

	if err := validateDeleteSubscriptionPlanReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.subscriptionService.DeleteSubscriptionPlan(ctx, callerId, req.PlanId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}
	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}
	if errors.Is(err, service.ErrPlanHasPricings) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		return nil, status.Error(codes.FailedPrecondition, gen.ErrPlanHasPricings)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) CreatePlanPricing(ctx context.Context, req *subscriptionv0.CreatePlanPricingRequest) (*subscriptionv0.CreatePlanPricingResponse, error) {
	const op = "handler.subscription.CreatePlanPricing"

	if err := validateCreatePlanPricingReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	pricingId, err := h.subscriptionService.CreatePlanPricing(ctx, planpricing.CreateParam{
		PlanId:           req.PlanId,
		CreatedBy:        callerId,
		Type:             req.Type,
		DurationDays:     req.DurationDays,
		PriceUSD:         req.PriceUsd,
		OriginalPriceUSD: req.OriginalPriceUsd,
		IsActive:         req.IsActive,
	})
	if err == nil {
		return &subscriptionv0.CreatePlanPricingResponse{
			PricingId: pricingId,
		}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkInvalidParamsError(err, op); err != nil {
		return nil, err
	}
	if errors.Is(err, service.ErrInvalidPlanPricingType) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidPlanPricingType)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) GetPlanPricing(ctx context.Context, req *subscriptionv0.GetPlanPricingRequest) (*subscriptionv0.PlanPricing, error) {
	const op = "handler.subscription.GetPlanPricing"

	if err := validateGetPlanPricingReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	pricing, err := h.subscriptionService.GetPlanPricing(ctx, req.PricingId, callerId)
	if err == nil {
		return toPlanPricing(pricing), nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) ListPlanPricings(ctx context.Context, req *subscriptionv0.ListPlanPricingsRequest) (*subscriptionv0.ListPlanPricingsResponse, error) {
	const op = "handler.subscription.ListPlanPricings"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	pricings, err := h.subscriptionService.ListPlanPricings(ctx, callerId)
	if err != nil {
		if err := h.checkNotFoundError(err, op); err != nil {
			return nil, err
		}
		if err := h.checkNotAdminError(err, op); err != nil {
			return nil, err
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoPricings := make([]*subscriptionv0.PlanPricing, len(pricings))
	for i, pricing := range pricings {
		protoPricings[i] = toPlanPricing(&pricing)
	}

	return &subscriptionv0.ListPlanPricingsResponse{
		Pricings: protoPricings,
		Total:    int32(len(protoPricings)),
	}, nil
}

func (h *SubscriptionHandler) UpdatePlanPricing(ctx context.Context, req *subscriptionv0.UpdatePlanPricingRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.UpdatePlanPricing"

	if err := validateUpdatePlanPricingReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.subscriptionService.UpdatePlanPricing(ctx, planpricing.UpdateParam{
		PricingId:        req.PricingId,
		UpdatedBy:        callerId,
		Type:             req.Type,
		DurationDays:     req.DurationDays,
		PriceUSD:         req.PriceUsd,
		OriginalPriceUSD: req.OriginalPriceUsd,
		IsActive:         req.IsActive,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkInvalidParamsError(err, op); err != nil {
		return nil, err
	}
	if errors.Is(err, service.ErrInvalidPlanPricingType) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidPlanPricingType)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) DeletePlanPricing(ctx context.Context, req *subscriptionv0.DeletePlanPricingRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.DeletePlanPricing"

	if err := validateDeletePlanPricingReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.subscriptionService.DeletePlanPricing(ctx, callerId, req.PricingId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}
	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}
	if errors.Is(err, service.ErrPricingHasSubscriptions) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		return nil, status.Error(codes.FailedPrecondition, gen.ErrPricingHasSubscriptions)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) GetSubscriptionRelation(ctx context.Context, req *subscriptionv0.GetSubscriptionRelationRequest) (*subscriptionv0.GetSubscriptionRelationResponse, error) {
	const op = "handler.subscription.GetSubscriptionRelation"

	if err := validateGetSubscriptionRelation(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	relation, err := h.subscriptionService.GetSubscriptionRelation(ctx, callerId, req.PricingId)
	if err == nil {
		return &subscriptionv0.GetSubscriptionRelationResponse{
			Relation: string(relation),
		}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) CreatePendingSubscription(ctx context.Context, req *subscriptionv0.CreatePendingSubscriptionRequest) (*subscriptionv0.CreatePendingSubscriptionResponse, error) {
	const op = "handler.subscription.CreatePendingSubscription"

	if err := validateCreatePendingSubscriptionReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	subscriptionId, price, err := h.subscriptionService.CreatePendingSubscription(ctx, usersubscription.CreatePendingParam{
		UserId:    callerId,
		PricingId: req.PricingId,
	})

	if err == nil {
		return &subscriptionv0.CreatePendingSubscriptionResponse{
			SubscriptionId: subscriptionId,
			Price:          price,
		}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) ConfirmPendingSubscription(ctx context.Context, req *subscriptionv0.ConfirmPendingSubscriptionRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.ConfirmPendingSubscription"

	if err := validateConfirmPendingSubscriptionReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.subscriptionService.ConfirmPendingSubscription(ctx, req.SubscriptionId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) CancelPendingSubscription(ctx context.Context, req *subscriptionv0.CancelPendingSubscriptionRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.CancelPendingSubscription"

	if err := validateCancelPendingSubscriptionReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.subscriptionService.CancelPendingSubscription(ctx, req.SubscriptionId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) OnPaymentSucceeded(ctx context.Context, req *subscriptionv0.OnPaymentRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.OnPaymentSucceeded"

	if err := validateOnPaymentReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.subscriptionService.OnPaymentSucceeded(ctx, req.SubscriptionId, req.PaymentId)

	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}

	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) OnPaymentFailed(ctx context.Context, req *subscriptionv0.OnPaymentRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.OnPaymentFailed"

	if err := validateOnPaymentReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.subscriptionService.OnPaymentFailed(ctx, req.SubscriptionId, req.PaymentId)

	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}

	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) GrantSubscription(ctx context.Context, req *subscriptionv0.GrantSubscriptionRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.GrantSubscription"

	if err := validateGrantSubscriptionReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.subscriptionService.GrantSubscription(ctx, usersubscription.GrantSubscriptionParam{
		UserId:    req.UserId,
		PricingId: req.PricingId,
		GrantedBy: callerId,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) GrantTrial(ctx context.Context, req *subscriptionv0.GrantTrialRequest) (*subscriptionv0.GrantTrialResponse, error) {
	const op = "handler.subscription.GrantTrial"

	if err := validateGrantTrialReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	subscriptionId, err := h.subscriptionService.GrantTrial(ctx, usersubscription.GrantTrialParam{
		UserId: req.UserId,
	})
	if err == nil {
		return &subscriptionv0.GrantTrialResponse{
			SubscriptionId: subscriptionId,
		}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) UpdateSubscription(ctx context.Context, req *subscriptionv0.UpdateSubscriptionRequest) (*emptypb.Empty, error) {
	const op = "handler.subscription.UpdateSubscription"

	if err := validateUpdateSubscriptionReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	var endDate *time.Time
	if req.EndDate != nil {
		endDateTime := req.EndDate.AsTime().UTC()
		endDate = &endDateTime
	}

	err = h.subscriptionService.UpdateSubscription(ctx, usersubscription.UpdateParam{
		SubscriptionId:     req.SubscriptionId,
		UpdatedBy:          callerId,
		Status:             req.Status,
		CancellationReason: req.CancellationReason,
		EndDate:            endDate,
	})

	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkInvalidUpdateSubscriptionParams(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotAdminError(err, op); err != nil {
		return nil, err
	}
	if errors.Is(err, service.ErrAlreadyHasActiveSubscription) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.FailedPrecondition, gen.ErrAlreadyHasActiveSubscription)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *SubscriptionHandler) ListAvailableSubscriptions(ctx context.Context, req *subscriptionv0.ListAvailableSubscriptionsRequest) (*subscriptionv0.ListAvailableSubscriptionsResponse, error) {
	const op = "handler.subscription.ListAvailableSubscriptions"

	subs, err := h.subscriptionService.ListAvailableSubscriptions(ctx)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return toListAvailableSubscriptionsResponse(subs), nil
}

func (h *SubscriptionHandler) ListSubscriptionsForAdmin(ctx context.Context, req *subscriptionv0.ListSubscriptionsForAdminRequest) (*subscriptionv0.ListSubscriptionsForAdminResponse, error) {
	const op = "handler.subscription.ListSubscriptionsForAdmin"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	subs, err := h.subscriptionService.ListSubscriptionsForAdmin(ctx, callerId)
	if err != nil {
		if err := h.checkNotAdminError(err, op); err != nil {
			return nil, err
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	resp, err := toListSubscriptionsForAdminResponse(subs)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return resp, nil
}

func (h *SubscriptionHandler) GetUserActiveSubscriptionForUser(ctx context.Context, req *subscriptionv0.GetUserActiveSubscriptionForUserRequest) (*subscriptionv0.UserSubscriptionUserView, error) {
	const op = "handler.subscription.GetUserActiveSubscriptionForUser"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	sub, err := h.subscriptionService.GetUserActiveSubscriptionForUser(ctx, callerId)
	if err != nil {
		if err := h.checkNotFoundError(err, op); err != nil {
			return nil, err
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return toUserSubscriptionUserView(sub), nil
}

func (h *SubscriptionHandler) GetUserActiveSubscriptionForAdmin(ctx context.Context, req *subscriptionv0.GetUserActiveSubscriptionForAdminRequest) (*subscriptionv0.UserSubscriptionAdminView, error) {
	const op = "handler.subscription.GetUserActiveSubscriptionForAdmin"

	if err := validateGetUserActiveSubscriptionForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	sub, err := h.subscriptionService.GetUserActiveSubscriptionForAdmin(ctx, req.UserId, callerId)
	if err != nil {
		if err := h.checkNotFoundError(err, op); err != nil {
			return nil, err
		}
		if err := h.checkNotAdminError(err, op); err != nil {
			return nil, err
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoSub, err := toUserSubscriptionAdminView(sub)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return protoSub, nil
}

func (h *SubscriptionHandler) ListUserSubscriptionsForUser(ctx context.Context, req *subscriptionv0.ListUserSubscriptionsForUserRequest) (*subscriptionv0.ListUserSubscriptionsForUserResponse, error) {
	const op = "handler.subscription.ListUserSubscriptionsForUser"

	if err := validateListUserSubscriptionsForUserReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	subs, total, err := h.subscriptionService.ListUserSubscriptionsForUser(ctx, callerId, req.Page, req.Limit)
	if err != nil {
		if errors.Is(err, service.ErrInvalidLimit) {
			return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoSubs := make([]*subscriptionv0.UserSubscriptionUserView, len(subs))
	for i := range subs {
		protoSubs[i] = toUserSubscriptionUserView(&subs[i])
	}

	return &subscriptionv0.ListUserSubscriptionsForUserResponse{
		Subscriptions: protoSubs,
		Total:         total,
	}, nil
}

func (h *SubscriptionHandler) ListUserSubscriptionsForAdmin(ctx context.Context, req *subscriptionv0.ListUserSubscriptionsForAdminRequest) (*subscriptionv0.ListUserSubscriptionsForAdminResponse, error) {
	const op = "handler.subscription.ListUserSubscriptionsForAdmin"

	if err := validateListUserSubscriptionsForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	subs, total, err := h.subscriptionService.ListUserSubscriptionsForAdmin(ctx, req.UserId, callerId, req.Page, req.Limit)
	if err != nil {
		if err := h.checkNotAdminError(err, op); err != nil {
			return nil, err
		}
		if errors.Is(err, service.ErrInvalidLimit) {
			return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoSubs := make([]*subscriptionv0.UserSubscriptionAdminView, len(subs))
	for i := range subs {
		protoSub, err := toUserSubscriptionAdminView(&subs[i])
		if err != nil {
			h.log.Error(fmt.Sprintf("%s: %v", op, err))
			return nil, status.Error(codes.Internal, gen.ErrInternal)
		}

		protoSubs[i] = protoSub
	}

	return &subscriptionv0.ListUserSubscriptionsForAdminResponse{
		Subscriptions: protoSubs,
		Total:         total,
	}, nil
}

func (h *SubscriptionHandler) GetUserActiveSubscriptionInfo(ctx context.Context, req *subscriptionv0.GetUserActiveSubscriptionInfoRequest) (*subscriptionv0.SubscriptionInfo, error) {
	const op = "handler.subscription.GetUserActiveSubscriptionInfo"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	info, err := h.subscriptionService.GetUserActiveSubscriptionInfo(ctx, callerId)
	if err != nil {
		if err := h.checkNotFoundError(err, op); err != nil {
			return nil, err
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	resp, err := toSubscriptionInfo(info)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return resp, nil
}

func (h *SubscriptionHandler) checkNotFoundError(err error, op string) error {
	if errors.Is(err, service.ErrSubscriptionNotFound) ||
		errors.Is(err, service.ErrUserNotFound) ||
		errors.Is(err, service.ErrPlanNotFound) ||
		errors.Is(err, service.ErrPricingNotFound) ||
		errors.Is(err, service.ErrPaymentNotFound) ||
		errors.Is(err, service.ErrGrantByNotFound) ||
		errors.Is(err, service.ErrCreatedByNotFound) ||
		errors.Is(err, service.ErrUpdatedByNotFound) ||
		errors.Is(err, service.ErrActiveSubscriptionNotFound) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrSubscriptionNotFound
		if errors.Is(err, service.ErrUserNotFound) {
			message = gen.ErrUserNotFound
		} else if errors.Is(err, service.ErrPlanNotFound) {
			message = gen.ErrPlanNotFound
		} else if errors.Is(err, service.ErrPricingNotFound) {
			message = gen.ErrPricingNotFound
		} else if errors.Is(err, service.ErrPaymentNotFound) {
			message = gen.ErrPaymentNotFound
		} else if errors.Is(err, service.ErrGrantByNotFound) {
			message = gen.ErrGrantByNotFound
		} else if errors.Is(err, service.ErrCreatedByNotFound) {
			message = gen.ErrCreatedByNotFound
		} else if errors.Is(err, service.ErrUpdatedByNotFound) {
			message = gen.ErrUpdatedByNotFound
		} else if errors.Is(err, service.ErrActiveSubscriptionNotFound) {
			message = gen.ErrActiveSubscriptionNotFound
		}

		return status.Error(codes.NotFound, message)
	}

	return nil
}

func (h *SubscriptionHandler) checkFailedPreconditionError(err error, op string) error {
	if errors.Is(err, service.ErrSubscriptionNotActive) ||
		errors.Is(err, service.ErrSubscriptionDowngradeNotAllowed) ||
		errors.Is(err, service.ErrAlreadyHasPendingSubscription) ||
		errors.Is(err, service.ErrAlreadyHasActiveSubscription) ||
		errors.Is(err, service.ErrSubscriptionAlreadyActive) ||
		errors.Is(err, service.ErrSubscriptionCancelled) ||
		errors.Is(err, service.ErrSubscriptionExpired) ||
		errors.Is(err, service.ErrSubscriptionPaymentFailed) ||
		errors.Is(err, service.ErrSubscriptionPending) ||
		errors.Is(err, service.ErrSubscriptionWaitingForPayment) ||
		errors.Is(err, service.ErrSubscriptionNotPending) ||
		errors.Is(err, service.ErrUnexpectedSubscriptionState) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrSubscriptionNotActive
		if errors.Is(err, service.ErrSubscriptionDowngradeNotAllowed) {
			message = gen.ErrSubscriptionDowngradeNotAllowed
		} else if errors.Is(err, service.ErrAlreadyHasPendingSubscription) {
			message = gen.ErrAlreadyHasPendingSubscription
		} else if errors.Is(err, service.ErrAlreadyHasActiveSubscription) {
			message = gen.ErrAlreadyHasActiveSubscription
		} else if errors.Is(err, service.ErrSubscriptionAlreadyActive) {
			message = gen.ErrSubscriptionAlreadyActive
		} else if errors.Is(err, service.ErrSubscriptionCancelled) {
			message = gen.ErrSubscriptionCancelled
		} else if errors.Is(err, service.ErrSubscriptionExpired) {
			message = gen.ErrSubscriptionExpired
		} else if errors.Is(err, service.ErrSubscriptionPaymentFailed) {
			message = gen.ErrSubscriptionPaymentFailed
		} else if errors.Is(err, service.ErrSubscriptionPending) {
			message = gen.ErrSubscriptionPending
		} else if errors.Is(err, service.ErrSubscriptionWaitingForPayment) {
			message = gen.ErrSubscriptionWaitingForPayment
		} else if errors.Is(err, service.ErrSubscriptionNotPending) {
			message = gen.ErrSubscriptionNotPending
		} else if errors.Is(err, service.ErrUnexpectedSubscriptionState) {
			message = gen.ErrUnexpectedSubscriptionState
		}

		return status.Error(codes.FailedPrecondition, message)
	}

	return nil
}

func (h *SubscriptionHandler) checkInvalidUpdateSubscriptionParams(err error, op string) error {
	if errors.Is(err, service.ErrInvalidSubscriptionStatus) ||
		errors.Is(err, service.ErrInvalidEndDate) ||
		errors.Is(err, service.ErrCancellationReasonIsRequired) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrInvalidSubscriptionStatus
		if errors.Is(err, service.ErrInvalidEndDate) {
			message = gen.ErrInvalidEndDate
		} else if errors.Is(err, service.ErrCancellationReasonIsRequired) {
			message = gen.ErrInvalidCancellationReason
		}

		return status.Error(codes.InvalidArgument, message)
	}

	return nil
}

func (h *SubscriptionHandler) checkNotAdminError(err error, op string) error {
	if errors.Is(err, service.ErrNotAdmin) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		return status.Error(codes.PermissionDenied, gen.ErrNotAdmin)
	}

	return nil
}

func (h *SubscriptionHandler) checkInvalidParamsError(err error, op string) error {
	if errors.Is(err, service.ErrInvalidParam) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return status.Error(codes.InvalidArgument, gen.ErrInvalidParam)
	}

	return nil
}

func (h *SubscriptionHandler) getAndValidateCallerId(ctx context.Context, op string) (int64, error) {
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
