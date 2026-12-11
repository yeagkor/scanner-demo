package subscription

import (
	"context"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"github.com/yeagkor/scanner-demo/subscription/internal/service"
	planpricing "github.com/yeagkor/scanner-demo/subscription/internal/service/plan_pricing"
	subscatalog "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_catalog"
	subscriptionplan "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_plan"
	usersubscription "github.com/yeagkor/scanner-demo/subscription/internal/service/user_subscription"
)

type Service struct {
	planService         *subscriptionplan.Service
	pricingService      *planpricing.Service
	subscriptionService *usersubscription.Service
	catalogService      *subscatalog.Service
}

func NewService(planService *subscriptionplan.Service, pricingService *planpricing.Service,
	subscriptionService *usersubscription.Service, catalogService *subscatalog.Service) *Service {

	return &Service{
		planService:         planService,
		pricingService:      pricingService,
		subscriptionService: subscriptionService,
		catalogService:      catalogService,
	}
}

func (s *Service) CreateSubscriptionPlan(ctx context.Context, param subscriptionplan.CreateParam) (int64, error) {
	return s.planService.Create(ctx, param)
}

func (s *Service) GetSubscriptionPlan(ctx context.Context, planId, callerId int64) (*entity.SubscriptionPlan, error) {
	return s.planService.Get(ctx, planId, callerId)
}

func (s *Service) ListSubscriptionPlans(ctx context.Context, callerId int64) ([]entity.SubscriptionPlan, error) {
	return s.planService.ListAll(ctx, callerId)
}

func (s *Service) UpdateSubscriptionPlan(ctx context.Context, param subscriptionplan.UpdateParam) error {
	return s.planService.Update(ctx, param)
}

func (s *Service) DeleteSubscriptionPlan(ctx context.Context, callerId, planId int64) error {
	return s.planService.Delete(ctx, callerId, planId)
}

func (s *Service) CreatePlanPricing(ctx context.Context, param planpricing.CreateParam) (int64, error) {
	return s.pricingService.Create(ctx, param)
}

func (s *Service) GetPlanPricing(ctx context.Context, pricingId, callerId int64) (*entity.PlanPricing, error) {
	return s.pricingService.Get(ctx, pricingId, callerId)
}

func (s *Service) ListPlanPricings(ctx context.Context, callerId int64) ([]entity.PlanPricing, error) {
	return s.pricingService.ListAll(ctx, callerId)
}

func (s *Service) UpdatePlanPricing(ctx context.Context, param planpricing.UpdateParam) error {
	return s.pricingService.Update(ctx, param)
}

func (s *Service) DeletePlanPricing(ctx context.Context, callerId, pricingId int64) error {
	return s.pricingService.Delete(ctx, callerId, pricingId)
}

func (s *Service) GetSubscriptionRelation(ctx context.Context, userId, pricing int64) (usersubscription.Relation, error) {
	return s.subscriptionService.GetRelation(ctx, userId, pricing)
}

func (s *Service) CreatePendingSubscription(ctx context.Context, param usersubscription.CreatePendingParam) (int64, float64, error) {
	return s.subscriptionService.CreatePending(ctx, param)
}

func (s *Service) ConfirmPendingSubscription(ctx context.Context, subscriptionId int64) error {
	return s.subscriptionService.ConfirmPending(ctx, subscriptionId)
}

func (s *Service) CancelPendingSubscription(ctx context.Context, subscriptionId int64) error {
	return s.subscriptionService.CancelPending(ctx, subscriptionId)
}

func (s *Service) OnPaymentSucceeded(ctx context.Context, subscriptionId, paymentId int64) error {
	return s.subscriptionService.OnPaymentSucceeded(ctx, subscriptionId, paymentId)
}

func (s *Service) OnPaymentFailed(ctx context.Context, subscriptionId, paymentId int64) error {
	return s.subscriptionService.OnPaymentFailed(ctx, subscriptionId, paymentId)
}

func (s *Service) GrantSubscription(ctx context.Context, param usersubscription.GrantSubscriptionParam) error {
	return s.subscriptionService.GrantSubscription(ctx, param)
}

func (s *Service) GrantTrial(ctx context.Context, param usersubscription.GrantTrialParam) (int64, error) {
	return s.subscriptionService.GrantTrial(ctx, param)
}

func (s *Service) UpdateSubscription(ctx context.Context, param usersubscription.UpdateParam) error {
	return s.subscriptionService.Update(ctx, param)
}

func (s *Service) ListAvailableSubscriptions(ctx context.Context) ([]subscatalog.AvailableSubscription, error) {
	return s.catalogService.ListAvailableSubscriptions(ctx)
}

func (s *Service) ListSubscriptionsForAdmin(ctx context.Context, callerId int64) ([]subscatalog.SubscriptionForAdmin, error) {
	return s.catalogService.ListSubscriptionsForAdmin(ctx, callerId)
}

func (s *Service) GetUserActiveSubscriptionForUser(ctx context.Context, userId int64) (*subscatalog.UserSubscriptionUserView, error) {
	return s.catalogService.GetUserActiveSubscriptionForUser(ctx, userId)
}

func (s *Service) GetUserActiveSubscriptionForAdmin(ctx context.Context, userId, callerId int64) (*subscatalog.UserSubscriptionAdminView, error) {
	return s.catalogService.GetUserActiveSubscriptionForAdmin(ctx, userId, callerId)
}

func (s *Service) ListUserSubscriptionsForUser(ctx context.Context, userId int64, page, limit int32) ([]subscatalog.UserSubscriptionUserView, int32, error) {
	return s.catalogService.ListUserSubscriptionsForUser(ctx, userId, page, limit)
}

func (s *Service) ListUserSubscriptionsForAdmin(ctx context.Context, userId, callerId int64, page, limit int32) ([]subscatalog.UserSubscriptionAdminView, int32, error) {
	return s.catalogService.ListUserSubscriptionsForAdmin(ctx, userId, callerId, page, limit)
}

func (s *Service) GetUserActiveSubscriptionInfo(ctx context.Context, userId int64) (*service.SubscriptionInfo, error) {
	return s.catalogService.GetUserActiveSubscriptionInfo(ctx, userId)
}
