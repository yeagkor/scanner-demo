package handler

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yeagkor/scanner-demo/protos/gen"
	subscriptionv0 "github.com/yeagkor/scanner-demo/protos/gen/go/subscription/v0"
	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
	planpricing "github.com/yeagkor/scanner-demo/subscription/internal/service/plan_pricing"
	subscatalog "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_catalog"
	subscriptionplan "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_plan"
	usersubscription "github.com/yeagkor/scanner-demo/subscription/internal/service/user_subscription"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SubscriptionService interface {
	CreateSubscriptionPlan(ctx context.Context, param subscriptionplan.CreateParam) (int64, error)
	GetSubscriptionPlan(ctx context.Context, planId, callerId int64) (*entity.SubscriptionPlan, error)
	ListSubscriptionPlans(ctx context.Context, callerId int64) ([]entity.SubscriptionPlan, error)
	UpdateSubscriptionPlan(ctx context.Context, param subscriptionplan.UpdateParam) error
	DeleteSubscriptionPlan(ctx context.Context, callerId, planId int64) error

	CreatePlanPricing(ctx context.Context, param planpricing.CreateParam) (int64, error)
	GetPlanPricing(ctx context.Context, pricingId, callerId int64) (*entity.PlanPricing, error)
	ListPlanPricings(ctx context.Context, callerId int64) ([]entity.PlanPricing, error)
	UpdatePlanPricing(ctx context.Context, param planpricing.UpdateParam) error
	DeletePlanPricing(ctx context.Context, callerId, pricingId int64) error

	GetSubscriptionRelation(ctx context.Context, userId, pricing int64) (usersubscription.Relation, error)
	CreatePendingSubscription(ctx context.Context, param usersubscription.CreatePendingParam) (int64, float64, error)
	ConfirmPendingSubscription(ctx context.Context, subscriptionId int64) error
	CancelPendingSubscription(ctx context.Context, subscriptionId int64) error
	OnPaymentSucceeded(ctx context.Context, subscriptionId, paymentId int64) error
	OnPaymentFailed(ctx context.Context, subscriptionId, paymentId int64) error
	GrantSubscription(ctx context.Context, param usersubscription.GrantSubscriptionParam) error
	GrantTrial(ctx context.Context, param usersubscription.GrantTrialParam) (int64, error)
	UpdateSubscription(ctx context.Context, param usersubscription.UpdateParam) error

	ListAvailableSubscriptions(ctx context.Context) ([]subscatalog.AvailableSubscription, error)
	ListSubscriptionsForAdmin(ctx context.Context, callerId int64) ([]subscatalog.SubscriptionForAdmin, error)
	GetUserActiveSubscriptionForUser(ctx context.Context, userId int64) (*subscatalog.UserSubscriptionUserView, error)
	GetUserActiveSubscriptionForAdmin(ctx context.Context, userId, callerId int64) (*subscatalog.UserSubscriptionAdminView, error)
	ListUserSubscriptionsForUser(ctx context.Context, userId int64, page, limit int32) ([]subscatalog.UserSubscriptionUserView, int32, error)
	ListUserSubscriptionsForAdmin(ctx context.Context, userId, callerId int64, page, limit int32) ([]subscatalog.UserSubscriptionAdminView, int32, error)
	GetUserActiveSubscriptionInfo(ctx context.Context, userId int64) (*service.SubscriptionInfo, error)
}

func validateCreateSubscriptionPlanReq(req *subscriptionv0.CreateSubscriptionPlanRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Name == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidName)
	}
	if req.Description == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidDescription)
	}
	if req.Tier < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidTier)
	}
	if req.DisplayOrder < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidDisplayOrder)
	}

	return nil
}

func validateGetSubscriptionPlanReq(req *subscriptionv0.GetSubscriptionPlanRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PlanId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPlanId)
	}

	return nil
}

func validateUpdateSubscriptionPlanReq(req *subscriptionv0.UpdateSubscriptionPlanRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PlanId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPlanId)
	}
	if req.Name != nil {
		if *req.Name == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidName)
		}
	}
	if req.Description != nil {
		if *req.Description == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidDescription)
		}
	}
	if req.Tier != nil {
		if *req.Tier < 0 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidTier)
		}
	}
	if req.DisplayOrder != nil {
		if *req.DisplayOrder < 0 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidDisplayOrder)
		}
	}

	return nil
}

func validateDeleteSubscriptionPlanReq(req *subscriptionv0.DeleteSubscriptionPlanRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PlanId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPlanId)
	}

	return nil
}

func validateCreatePlanPricingReq(req *subscriptionv0.CreatePlanPricingRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PlanId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPlanId)
	}
	if req.Type == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidType)
	}
	if req.DurationDays <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidDurationDays)
	}
	if req.PriceUsd < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPriceUSD)
	}
	if req.OriginalPriceUsd < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidOriginalPriceUSD)
	}
	if req.PriceUsd > req.OriginalPriceUsd {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPriceUSD)
	}

	return nil
}

func validateGetPlanPricingReq(req *subscriptionv0.GetPlanPricingRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PricingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPricingId)
	}

	return nil
}

func validateUpdatePlanPricingReq(req *subscriptionv0.UpdatePlanPricingRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PricingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPricingId)
	}
	if req.Type != nil {
		if *req.Type == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidType)
		}
	}
	if req.DurationDays != nil {
		if *req.DurationDays <= 0 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidDurationDays)
		}
	}
	if req.PriceUsd != nil {
		if *req.PriceUsd < 0 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidPriceUSD)
		}
	}
	if req.OriginalPriceUsd != nil {
		if *req.OriginalPriceUsd < 0 {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidOriginalPriceUSD)
		}
	}
	if req.PriceUsd != nil && req.OriginalPriceUsd != nil {
		if *req.PriceUsd > *req.OriginalPriceUsd {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidPriceUSD)
		}
	}

	return nil
}

func validateDeletePlanPricingReq(req *subscriptionv0.DeletePlanPricingRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PricingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPricingId)
	}

	return nil
}

func validateGetSubscriptionRelation(req *subscriptionv0.GetSubscriptionRelationRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PricingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPricingId)
	}

	return nil
}

func validateCreatePendingSubscriptionReq(req *subscriptionv0.CreatePendingSubscriptionRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PricingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPricingId)
	}

	return nil
}

func validateConfirmPendingSubscriptionReq(req *subscriptionv0.ConfirmPendingSubscriptionRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.SubscriptionId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidSubscriptionId)
	}

	return nil
}

func validateCancelPendingSubscriptionReq(req *subscriptionv0.CancelPendingSubscriptionRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.SubscriptionId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidSubscriptionId)
	}

	return nil
}

func validateOnPaymentReq(req *subscriptionv0.OnPaymentRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.SubscriptionId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidSubscriptionId)
	}

	if req.PaymentId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentId)
	}

	return nil
}

func validateGrantSubscriptionReq(req *subscriptionv0.GrantSubscriptionRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}
	if req.PricingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPricingId)
	}

	return nil
}

func validateGrantTrialReq(req *subscriptionv0.GrantTrialRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateUpdateSubscriptionReq(req *subscriptionv0.UpdateSubscriptionRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.SubscriptionId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidSubscriptionId)
	}

	if req.Status != nil {
		if *req.Status == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidStatus)
		}
	}

	if req.CancellationReason != nil {
		if *req.CancellationReason == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidCancellationReason)
		}
	}

	return nil
}

func validateGetUserActiveSubscriptionForAdminReq(req *subscriptionv0.GetUserActiveSubscriptionForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateListUserSubscriptionsForUserReq(req *subscriptionv0.ListUserSubscriptionsForUserRequest) error {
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

func validateListUserSubscriptionsForAdminReq(req *subscriptionv0.ListUserSubscriptionsForAdminRequest) error {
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

func toSubscriptionPlan(plan *entity.SubscriptionPlan) (*subscriptionv0.SubscriptionPlan, error) {
	if plan == nil {
		return nil, fmt.Errorf("plan is nil")
	}

	features, err := toStructPB(plan.Features)
	if err != nil {
		return nil, fmt.Errorf("failed to convert features to protobuf: %w", err)
	}
	limits, err := toStructPB(plan.Limits)
	if err != nil {
		return nil, fmt.Errorf("failed to convert limits to protobuf: %w", err)
	}

	return &subscriptionv0.SubscriptionPlan{
		PlanId:       plan.PlanId,
		CreatedBy:    plan.CreatedBy,
		UpdatedBy:    plan.UpdatedBy,
		Name:         plan.Name,
		Description:  plan.Description,
		Tier:         plan.Tier,
		DisplayOrder: plan.DisplayOrder,
		Features:     features,
		Limits:       limits,
		IsActive:     plan.IsActive,
		CreatedAt:    timestamppb.New(plan.CreatedAt),
		UpdatedAt:    timestamppb.New(plan.UpdatedAt),
	}, nil
}

func toPlanPricing(pricing *entity.PlanPricing) *subscriptionv0.PlanPricing {
	if pricing == nil {
		return nil
	}

	return &subscriptionv0.PlanPricing{
		PricingId:               pricing.PricingId,
		PlanId:                  pricing.PlanId,
		CreatedBy:               pricing.CreatedBy,
		UpdatedBy:               pricing.UpdatedBy,
		Type:                    string(pricing.Type),
		DurationDays:            pricing.DurationDays,
		PriceUsd:                pricing.PriceUSD,
		OriginalPriceUsd:        pricing.OriginalPriceUSD,
		MonthlyPriceUsd:         pricing.MonthlyPriceUSD,
		OriginalMonthlyPriceUsd: pricing.OriginalMonthlyPriceUSD,
		DiscountPercent:         pricing.DiscountPercent,
		DiscountAmountUsd:       pricing.DiscountAmountUSD,
		IsDiscounted:            pricing.IsDiscounted,
		IsActive:                pricing.IsActive,
		CreatedAt:               timestamppb.New(pricing.CreatedAt),
		UpdatedAt:               timestamppb.New(pricing.UpdatedAt),
	}
}

func toListAvailableSubscriptionsResponse(subs []subscatalog.AvailableSubscription) *subscriptionv0.ListAvailableSubscriptionsResponse {
	plans := make([]*subscriptionv0.PlanWithPricingsUserView, len(subs))
	for i := range subs {
		plan := subs[i].Plan

		plans[i] = &subscriptionv0.PlanWithPricingsUserView{}
		plans[i].Plan = &subscriptionv0.SubscriptionPlanUserView{
			PlanId:       plan.PlanId,
			Name:         plan.Name,
			Description:  plan.Description,
			Tier:         plan.Tier,
			DisplayOrder: plan.DisplayOrder,
		}
		plans[i].Pricings = make([]*subscriptionv0.PlanPricingUserView, len(subs[i].Pricings))
		for j := range subs[i].Pricings {
			pricing := subs[i].Pricings[j]

			plans[i].Pricings[j] = &subscriptionv0.PlanPricingUserView{
				PricingId:               pricing.PricingId,
				DurationDays:            pricing.DurationDays,
				PriceUsd:                pricing.PriceUSD,
				OriginalPriceUsd:        pricing.OriginalPriceUSD,
				MonthlyPriceUsd:         pricing.MonthlyPriceUSD,
				OriginalMonthlyPriceUsd: pricing.OriginalMonthlyPriceUSD,
				DiscountPercent:         pricing.DiscountPercent,
				DiscountAmountUsd:       pricing.DiscountAmountUSD,
				IsDiscounted:            pricing.IsDiscounted,
			}
		}
	}

	return &subscriptionv0.ListAvailableSubscriptionsResponse{
		Plans: plans,
	}
}

func toListSubscriptionsForAdminResponse(subs []subscatalog.SubscriptionForAdmin) (*subscriptionv0.ListSubscriptionsForAdminResponse, error) {
	plans := make([]*subscriptionv0.PlanWithPricingsAdminView, len(subs))
	for i := range subs {
		plan := subs[i].Plan

		features, err := toStructPB(plan.Features)
		if err != nil {
			return nil, fmt.Errorf("failed to convert features to protobuf: %w", err)
		}
		limits, err := toStructPB(plan.Limits)
		if err != nil {
			return nil, fmt.Errorf("failed to convert limits to protobuf: %w", err)
		}

		plans[i] = &subscriptionv0.PlanWithPricingsAdminView{}
		plans[i].Plan = &subscriptionv0.SubscriptionPlanAdminView{
			PlanId:       plan.PlanId,
			CreatedBy:    plan.CreatedBy,
			UpdatedBy:    plan.UpdatedBy,
			Name:         plan.Name,
			Description:  plan.Description,
			Tier:         plan.Tier,
			DisplayOrder: plan.DisplayOrder,
			Features:     features,
			Limits:       limits,
			IsActive:     plan.IsActive,
			CreatedAt:    timestamppb.New(plan.CreatedAt),
			UpdatedAt:    timestamppb.New(plan.UpdatedAt),
		}

		plans[i].Pricings = make([]*subscriptionv0.PlanPricingAdminView, len(subs[i].Pricings))
		for j := range subs[i].Pricings {
			pricing := subs[i].Pricings[j]

			plans[i].Pricings[j] = &subscriptionv0.PlanPricingAdminView{
				PricingId:               pricing.PricingId,
				CreatedBy:               pricing.CreatedBy,
				UpdatedBy:               pricing.UpdatedBy,
				Type:                    string(pricing.Type),
				DurationDays:            pricing.DurationDays,
				PriceUsd:                pricing.PriceUSD,
				OriginalPriceUsd:        pricing.OriginalPriceUSD,
				MonthlyPriceUsd:         pricing.MonthlyPriceUSD,
				OriginalMonthlyPriceUsd: pricing.OriginalMonthlyPriceUSD,
				DiscountPercent:         pricing.DiscountPercent,
				DiscountAmountUsd:       pricing.DiscountAmountUSD,
				IsDiscounted:            pricing.IsDiscounted,
				IsActive:                pricing.IsActive,
				CreatedAt:               timestamppb.New(pricing.CreatedAt),
				UpdatedAt:               timestamppb.New(pricing.UpdatedAt),
			}
		}
	}

	return &subscriptionv0.ListSubscriptionsForAdminResponse{
		Plans: plans,
	}, nil
}

func toSubscriptionPlanUserView(plan *subscatalog.SubscriptionPlanUserView) *subscriptionv0.SubscriptionPlanUserView {
	if plan == nil {
		return nil
	}

	return &subscriptionv0.SubscriptionPlanUserView{
		PlanId:       plan.PlanId,
		Name:         plan.Name,
		Description:  plan.Description,
		Tier:         plan.Tier,
		DisplayOrder: plan.DisplayOrder,
	}
}

func toSubscriptionPlanAdminView(plan *subscatalog.SubscriptionPlanAdminView) (*subscriptionv0.SubscriptionPlanAdminView, error) {
	if plan == nil {
		return nil, nil
	}

	features, err := toStructPB(plan.Features)
	if err != nil {
		return nil, fmt.Errorf("failed to convert features to protobuf: %w", err)
	}
	limits, err := toStructPB(plan.Limits)
	if err != nil {
		return nil, fmt.Errorf("failed to convert limits to protobuf: %w", err)
	}

	return &subscriptionv0.SubscriptionPlanAdminView{
		PlanId:       plan.PlanId,
		CreatedBy:    plan.CreatedBy,
		UpdatedBy:    plan.UpdatedBy,
		Name:         plan.Name,
		Description:  plan.Description,
		Tier:         plan.Tier,
		DisplayOrder: plan.DisplayOrder,
		Features:     features,
		Limits:       limits,
		IsActive:     plan.IsActive,
		CreatedAt:    timestamppb.New(plan.CreatedAt),
		UpdatedAt:    timestamppb.New(plan.UpdatedAt),
	}, nil
}

func toPlanPricingUserView(pricing *subscatalog.PlanPricingUserView) *subscriptionv0.PlanPricingUserView {
	if pricing == nil {
		return nil
	}

	return &subscriptionv0.PlanPricingUserView{
		PricingId:               pricing.PricingId,
		Plan:                    toSubscriptionPlanUserView(pricing.Plan),
		DurationDays:            pricing.DurationDays,
		PriceUsd:                pricing.PriceUSD,
		OriginalPriceUsd:        pricing.OriginalPriceUSD,
		MonthlyPriceUsd:         pricing.MonthlyPriceUSD,
		OriginalMonthlyPriceUsd: pricing.OriginalMonthlyPriceUSD,
		DiscountPercent:         pricing.DiscountPercent,
		DiscountAmountUsd:       pricing.DiscountAmountUSD,
		IsDiscounted:            pricing.IsDiscounted,
	}
}

func toPlanPricingAdminView(pricing *subscatalog.PlanPricingAdminView) (*subscriptionv0.PlanPricingAdminView, error) {
	if pricing == nil {
		return nil, nil
	}

	plan, err := toSubscriptionPlanAdminView(pricing.Plan)
	if err != nil {
		return nil, err
	}

	return &subscriptionv0.PlanPricingAdminView{
		PricingId:               pricing.PricingId,
		Plan:                    plan,
		CreatedBy:               pricing.CreatedBy,
		UpdatedBy:               pricing.UpdatedBy,
		Type:                    string(pricing.Type),
		DurationDays:            pricing.DurationDays,
		PriceUsd:                pricing.PriceUSD,
		OriginalPriceUsd:        pricing.OriginalPriceUSD,
		MonthlyPriceUsd:         pricing.MonthlyPriceUSD,
		OriginalMonthlyPriceUsd: pricing.OriginalMonthlyPriceUSD,
		DiscountPercent:         pricing.DiscountPercent,
		DiscountAmountUsd:       pricing.DiscountAmountUSD,
		IsDiscounted:            pricing.IsDiscounted,
		IsActive:                pricing.IsActive,
		CreatedAt:               timestamppb.New(pricing.CreatedAt),
		UpdatedAt:               timestamppb.New(pricing.UpdatedAt),
	}, nil
}

func toUserSubscriptionUserView(sub *subscatalog.UserSubscriptionUserView) *subscriptionv0.UserSubscriptionUserView {
	if sub == nil {
		return nil
	}

	var cancelledAt, startDate, endDate *timestamppb.Timestamp
	if sub.CancelledAt != nil {
		cancelledAt = timestamppb.New(*sub.CancelledAt)
	}
	if sub.StartDate != nil {
		startDate = timestamppb.New(*sub.StartDate)
	}
	if sub.EndDate != nil {
		endDate = timestamppb.New(*sub.EndDate)
	}

	return &subscriptionv0.UserSubscriptionUserView{
		SubscriptionId:     sub.SubscriptionId,
		Pricing:            toPlanPricingUserView(sub.Pricing),
		Status:             string(sub.Status),
		IsTrial:            sub.IsTrial,
		PriceUsd:           sub.PriceUSD,
		CancelledAt:        cancelledAt,
		StartDate:          startDate,
		EndDate:            endDate,
		CancellationReason: sub.CancellationReason,
	}
}

func toUserSubscriptionAdminView(sub *subscatalog.UserSubscriptionAdminView) (*subscriptionv0.UserSubscriptionAdminView, error) {
	if sub == nil {
		return nil, nil
	}

	pricing, err := toPlanPricingAdminView(sub.Pricing)
	if err != nil {
		return nil, err
	}

	var cancelledAt, startDate, endDate *timestamppb.Timestamp
	if sub.CancelledAt != nil {
		cancelledAt = timestamppb.New(*sub.CancelledAt)
	}
	if sub.StartDate != nil {
		startDate = timestamppb.New(*sub.StartDate)
	}
	if sub.EndDate != nil {
		endDate = timestamppb.New(*sub.EndDate)
	}

	return &subscriptionv0.UserSubscriptionAdminView{
		SubscriptionId:     sub.SubscriptionId,
		UserId:             sub.UserId,
		Pricing:            pricing,
		PaymentId:          sub.PaymentId,
		GrantedBy:          sub.GrantedBy,
		UpdatedBy:          sub.UpdatedBy,
		Status:             string(sub.Status),
		IsTrial:            sub.IsTrial,
		PriceUsd:           sub.PriceUSD,
		CreatedAt:          timestamppb.New(sub.CreatedAt),
		UpdatedAt:          timestamppb.New(sub.UpdatedAt),
		CancelledAt:        cancelledAt,
		StartDate:          startDate,
		EndDate:            endDate,
		CancellationReason: sub.CancellationReason,
	}, nil
}

func toSubscriptionInfo(info *service.SubscriptionInfo) (*subscriptionv0.SubscriptionInfo, error) {
	if info == nil {
		return nil, fmt.Errorf("info is nil")
	}

	features, err := toStructPB(info.Features)
	if err != nil {
		return nil, fmt.Errorf("failed to convert features to protobuf: %w", err)
	}
	limits, err := toStructPB(info.Limits)
	if err != nil {
		return nil, fmt.Errorf("failed to convert limits to protobuf: %w", err)
	}

	var endDate *timestamppb.Timestamp
	if info.EndDate != nil {
		endDate = timestamppb.New(*info.EndDate)
	}

	return &subscriptionv0.SubscriptionInfo{
		Features: features,
		Limits:   limits,
		EndDate:  endDate,
	}, nil
}

func toRawJson(s *structpb.Struct) (json.RawMessage, error) {
	if s == nil {
		return nil, fmt.Errorf("struct is nil")
	}

	b, err := protojson.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("failed to convert proto struct to json: %w", err)
	}

	return json.RawMessage(b), nil
}

func toStructPB(raw json.RawMessage) (*structpb.Struct, error) {
	if raw == nil {
		return nil, fmt.Errorf("json RawMessage is nil")
	}

	var s structpb.Struct
	if err := protojson.Unmarshal(raw, &s); err != nil {
		return nil, err
	}

	return &s, nil
}
