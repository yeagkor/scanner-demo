package handler

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
	paymentservice "github.com/yeagkor/scanner-demo/payment/internal/service/payment"
	"github.com/yeagkor/scanner-demo/protos/gen"
	paymentv0 "github.com/yeagkor/scanner-demo/protos/gen/go/payment/v0"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentService interface {
	CreatePayment(ctx context.Context, param *paymentservice.CreatePaymentParam) (string, error)
	HandlePostback(ctx context.Context, param *paymentservice.HandlePostbackParam) error
	ListPaymentMethods(ctx context.Context) ([]service.PaymentMethod, error)
	CheckPaymentStatusUser(ctx context.Context, param paymentservice.CheckPaymentStatusParam) (entity.PaymentStatus, error)
	CheckPaymentStatusAdmin(ctx context.Context, param paymentservice.CheckPaymentStatusParam) (entity.PaymentStatus, error)
	ListUserPaymentsForUser(ctx context.Context, userId int64, page, limit int) ([]paymentservice.PaymentUserView, int32, error)
	ListUserPaymentsForAdmin(ctx context.Context, userId, callerId int64, page, limit int) ([]paymentservice.PaymentAdminView, int32, error)
	CancelPaymentUser(ctx context.Context, paymentId, callerId int64) error
	CancelPaymentAdmin(ctx context.Context, paymentId, callerId int64) error
	HasPaymentForSubscription(ctx context.Context, subscriptionId int64) (bool, error)
}

func validateCreatePaymentReq(req *paymentv0.CreatePaymentRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PlanPricingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPlanPricingId)
	}

	if req.PaymentType == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentType)
	}

	if req.Provider == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidProvider)
	}

	return nil
}

func validateHandlePostbackReq(req *paymentv0.HandlePostbackRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}
	if req.PaymentType == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentType)
	}
	if req.Provider == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidProvider)
	}
	if req.Uuid == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUuid)
	}
	if req.ToAddress == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidToAddress)
	}
	if req.Token == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidToken)
	}
	if req.Status == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidStatus)
	}
	if req.AmountCrypto <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidAmountCrypto)
	}
	if req.AmountToPay <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidAmountToPay)
	}
	if req.AmountToPayUsd <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidAmountToPayUSD)
	}
	if req.AmountPaid < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidAmountPaid)
	}
	if req.AmountPaidUsd < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidAmountPaidUSD)
	}
	if req.Fee < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidFee)
	}
	if req.ServiceFee < 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidServiceFee)
	}
	if req.CryptoCurrency == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidCryptoCurrency)
	}
	if req.CryptoNetwork == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidCryptoNetwork)
	}

	return nil
}

func validateCheckPaymentStatusReq(req *paymentv0.CheckPaymentStatusRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PaymentId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentId)
	}

	return nil
}

func validateListUserPaymentsForUserReq(req *paymentv0.ListUserPaymentsForUserRequest) error {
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

func validateListUserPaymentsForAdminReq(req *paymentv0.ListUserPaymentsForAdminRequest) error {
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

func validateCancelPaymentReq(req *paymentv0.CancelPaymentRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.PaymentId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPaymentId)
	}

	return nil
}

func validateHasPaymentForSubscription(req *paymentv0.HasPaymentForSubscriptionRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.SubscriptionId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidSubscriptionId)
	}

	return nil
}

func toProtoPaymentStatus(paymentStatus entity.PaymentStatus) (paymentv0.PaymentStatus, error) {
	switch paymentStatus {
	case entity.PaymentStatusPending:
		return paymentv0.PaymentStatus_PAYMENT_STATUS_PENDING, nil
	case entity.PaymentStatusPartialPaid:
		return paymentv0.PaymentStatus_PAYMENT_STATUS_PARTIAL_PAID, nil
	case entity.PaymentStatusPaid:
		return paymentv0.PaymentStatus_PAYMENT_STATUS_PAID, nil
	case entity.PaymentStatusCancelled:
		return paymentv0.PaymentStatus_PAYMENT_STATUS_CANCELLED, nil
	}

	return 0, fmt.Errorf("unexpected payment status: %s", paymentStatus)
}

func toCryptoPaymentUserView(payment *paymentservice.CryptoPaymentUserView) *paymentv0.CryptoPaymentUserView {
	if payment == nil {
		return nil
	}

	return &paymentv0.CryptoPaymentUserView{
		Uuid:           payment.Uuid,
		Link:           payment.Link,
		AmountToPay:    payment.AmountToPay,
		AmountToPayUsd: payment.AmountToPayUSD,
		AmountPaid:     payment.AmountPaid,
		AmountPaidUsd:  payment.AmountPaidUSD,
		CryptoCurrency: payment.CryptoCurrency,
		CryptoNetwork:  payment.CryptoNetwork,
	}
}

func toCryptoPaymentAdminView(payment *paymentservice.CryptoPaymentAdminView) (*paymentv0.CryptoPaymentAdminView, error) {
	if payment == nil {
		return nil, nil
	}

	providerData, err := toStructPB(payment.ProviderData)
	if err != nil {
		return nil, err
	}

	return &paymentv0.CryptoPaymentAdminView{
		Uuid:           payment.Uuid,
		ToAddress:      payment.ToAddress,
		Link:           payment.Link,
		AmountCrypto:   payment.AmountCrypto,
		AmountUsd:      payment.AmountUSD,
		AmountFiat:     payment.AmountFiat,
		Fiat:           payment.Fiat,
		AmountToPay:    payment.AmountToPay,
		AmountToPayUsd: payment.AmountToPayUSD,
		AmountPaid:     payment.AmountPaid,
		AmountPaidUsd:  payment.AmountPaidUSD,
		Fee:            payment.Fee,
		FeeUsd:         payment.FeeUSD,
		ServiceFee:     payment.ServiceFee,
		ServiceFeeUsd:  payment.ServiceFeeUSD,
		CryptoCurrency: payment.CryptoCurrency,
		CryptoNetwork:  payment.CryptoNetwork,
		ProviderData:   providerData,
	}, nil
}

func toPaymentUserView(payment *paymentservice.PaymentUserView) (*paymentv0.PaymentUserView, error) {
	var paidAt, cancelledAt, providerCreatedAt, providerExpiresAt *timestamppb.Timestamp

	if payment.PaidAt != nil {
		paidAt = timestamppb.New(*payment.PaidAt)
	}
	if payment.CancelledAt != nil {
		cancelledAt = timestamppb.New(*payment.CancelledAt)
	}
	if payment.ProviderCreatedAt != nil {
		providerCreatedAt = timestamppb.New(*payment.ProviderCreatedAt)
	}
	if payment.ProviderExpiresAt != nil {
		providerExpiresAt = timestamppb.New(*payment.ProviderExpiresAt)
	}

	protoStatus, err := toProtoPaymentStatus(payment.Status)
	if err != nil {
		return nil, err
	}

	return &paymentv0.PaymentUserView{
		PaymentId:          payment.PaymentId,
		SubscriptionId:     payment.SubscriptionId,
		Status:             protoStatus,
		Type:               string(payment.Type),
		Provider:           payment.Provider,
		Amount:             payment.Amount,
		Currency:           payment.Currency,
		PaidAt:             paidAt,
		CancelledAt:        cancelledAt,
		ProviderCreatedAt:  providerCreatedAt,
		ProviderExpiresAt:  providerExpiresAt,
		CancellationReason: payment.CancellationReason,
		Crypto:             toCryptoPaymentUserView(payment.Crypto),
	}, nil
}

func toPaymentAdminView(payment *paymentservice.PaymentAdminView) (*paymentv0.PaymentAdminView, error) {
	var paidAt, cancelledAt, providerCreatedAt, providerExpiresAt *timestamppb.Timestamp

	if payment.PaidAt != nil {
		paidAt = timestamppb.New(*payment.PaidAt)
	}
	if payment.CancelledAt != nil {
		cancelledAt = timestamppb.New(*payment.CancelledAt)
	}
	if payment.ProviderCreatedAt != nil {
		providerCreatedAt = timestamppb.New(*payment.ProviderCreatedAt)
	}
	if payment.ProviderExpiresAt != nil {
		providerExpiresAt = timestamppb.New(*payment.ProviderExpiresAt)
	}

	protoStatus, err := toProtoPaymentStatus(payment.Status)
	if err != nil {
		return nil, err
	}

	cryptoPayment, err := toCryptoPaymentAdminView(payment.Crypto)
	if err != nil {
		return nil, err
	}

	return &paymentv0.PaymentAdminView{
		PaymentId:          payment.PaymentId,
		UserId:             payment.UserId,
		SubscriptionId:     payment.SubscriptionId,
		Status:             protoStatus,
		Type:               string(payment.Type),
		Provider:           payment.Provider,
		Amount:             payment.Amount,
		Currency:           payment.Currency,
		CreatedAt:          timestamppb.New(payment.CreatedAt),
		UpdatedAt:          timestamppb.New(payment.UpdatedAt),
		PaidAt:             paidAt,
		CancelledAt:        cancelledAt,
		ProviderCreatedAt:  providerCreatedAt,
		ProviderExpiresAt:  providerExpiresAt,
		CancellationReason: payment.CancellationReason,
		Crypto:             cryptoPayment,
	}, nil
}

func toListUserPaymentsForUser(payments []paymentservice.PaymentUserView, total int32) (*paymentv0.ListUserPaymentsForUserResponse, error) {
	resp := &paymentv0.ListUserPaymentsForUserResponse{}

	resp.Payments = make([]*paymentv0.PaymentUserView, len(payments))
	for i := range payments {
		payment, err := toPaymentUserView(&payments[i])
		if err != nil {
			return nil, err
		}
		resp.Payments[i] = payment
	}

	resp.Total = total

	return resp, nil
}

func toListUserPaymentsForAdmin(payments []paymentservice.PaymentAdminView, total int32) (*paymentv0.ListUserPaymentsForAdminResponse, error) {
	resp := &paymentv0.ListUserPaymentsForAdminResponse{}

	resp.Payments = make([]*paymentv0.PaymentAdminView, len(payments))
	for i := range payments {
		payment, err := toPaymentAdminView(&payments[i])
		if err != nil {
			return nil, err
		}
		resp.Payments[i] = payment
	}

	resp.Total = total

	return resp, nil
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
