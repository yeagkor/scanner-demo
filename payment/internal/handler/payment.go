package handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/payment/internal/client"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
	paymentservice "github.com/yeagkor/scanner-demo/payment/internal/service/payment"
	"github.com/yeagkor/scanner-demo/protos/gen"
	"github.com/yeagkor/scanner-demo/protos/gen/go/authctx"
	paymentv0 "github.com/yeagkor/scanner-demo/protos/gen/go/payment/v0"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type PaymentHandler struct {
	paymentv0.UnimplementedPaymentServiceServer

	log            *logger.Logger
	paymentService PaymentService
}

func NewPaymentHandler(log *logger.Logger, paymentService PaymentService) *PaymentHandler {
	return &PaymentHandler{
		log:            log,
		paymentService: paymentService,
	}
}

func (h *PaymentHandler) CreatePayment(ctx context.Context, req *paymentv0.CreatePaymentRequest) (*paymentv0.CreatePaymentResponse, error) {
	const op = "handler.payment.CreatePayment"

	if err := validateCreatePaymentReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	link, err := h.paymentService.CreatePayment(ctx, &paymentservice.CreatePaymentParam{
		UserId:        callerId,
		PlanPricingId: req.PlanPricingId,
		PaymentType:   req.PaymentType,
		Provider:      req.Provider,
	})
	if err == nil {
		return &paymentv0.CreatePaymentResponse{
			Link: link,
		}, nil
	}

	if errors.Is(err, service.ErrCreatePaymentTooFrequently) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.ResourceExhausted, gen.ErrCreatePaymentTooFrequently)
	}

	if err := h.checkGRPCError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkInvalidArgumentError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(err, op); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *PaymentHandler) HandlePostback(ctx context.Context, req *paymentv0.HandlePostbackRequest) (*emptypb.Empty, error) {
	const op = "handler.payment.HandlePostback"

	if err := validateHandlePostbackReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	var finishedAt *time.Time
	if req.FinishedAt != nil {
		finishedAtTime := req.FinishedAt.AsTime().UTC()
		finishedAt = &finishedAtTime
	}

	err := h.paymentService.HandlePostback(ctx, &paymentservice.HandlePostbackParam{
		PaymentType:    req.PaymentType,
		Provider:       req.Provider,
		Uuid:           req.Uuid,
		ToAddress:      req.ToAddress,
		Token:          req.Token,
		Status:         req.Status,
		AmountCrypto:   req.AmountCrypto,
		AmountToPay:    req.AmountToPay,
		AmountToPayUSD: req.AmountToPayUsd,
		AmountPaid:     req.AmountPaid,
		AmountPaidUSD:  req.AmountPaidUsd,
		Fee:            req.Fee,
		ServiceFee:     req.ServiceFee,
		CryptoCurrency: req.CryptoCurrency,
		CryptoNetwork:  req.CryptoNetwork,
		FinishedAt:     finishedAt,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkInvalidArgumentError(err, op); err != nil {
		return nil, err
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

func (h *PaymentHandler) ListPaymentMethods(ctx context.Context, req *paymentv0.ListPaymentMethodsRequest) (*paymentv0.ListPaymentMethodsResponse, error) {
	const op = "handler.payment.ListPaymentMethods"

	methods, err := h.paymentService.ListPaymentMethods(ctx)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoMethods := make([]*paymentv0.PaymentMethod, len(methods))

	for i := range methods {
		protoMethods[i] = &paymentv0.PaymentMethod{
			PaymentType: methods[i].PaymentType,
			Provider:    methods[i].Provider,
		}
	}

	return &paymentv0.ListPaymentMethodsResponse{
		Methods: protoMethods,
	}, nil
}

func (h *PaymentHandler) CheckPaymentStatusForUser(ctx context.Context, req *paymentv0.CheckPaymentStatusRequest) (*paymentv0.CheckPaymentStatusResponse, error) {
	const op = "handler.payment.CheckPaymentStatusForUser"

	if err := validateCheckPaymentStatusReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	paymentStatus, err := h.paymentService.CheckPaymentStatusUser(ctx, paymentservice.CheckPaymentStatusParam{
		PaymentId: req.PaymentId,
		CallerId:  callerId,
	})
	if err == nil {
		protoStatus, err := toProtoPaymentStatus(paymentStatus)
		if err != nil {
			h.log.Error(fmt.Sprintf("%s: %v", op, err))
			return nil, status.Error(codes.Internal, gen.ErrInternal)
		}
		return &paymentv0.CheckPaymentStatusResponse{
			Status: protoStatus,
		}, nil
	}

	return nil, h.handleCheckPaymentStatusError(err, op)
}

func (h *PaymentHandler) CheckPaymentStatusForAdmin(ctx context.Context, req *paymentv0.CheckPaymentStatusRequest) (*paymentv0.CheckPaymentStatusResponse, error) {
	const op = "handler.payment.CheckPaymentStatusForAdmin"

	if err := validateCheckPaymentStatusReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	paymentStatus, err := h.paymentService.CheckPaymentStatusAdmin(ctx, paymentservice.CheckPaymentStatusParam{
		PaymentId: req.PaymentId,
		CallerId:  callerId,
	})
	if err == nil {
		protoStatus, err := toProtoPaymentStatus(paymentStatus)
		if err != nil {
			h.log.Error(fmt.Sprintf("%s: %v", op, err))
			return nil, status.Error(codes.Internal, gen.ErrInternal)
		}
		return &paymentv0.CheckPaymentStatusResponse{
			Status: protoStatus,
		}, nil
	}

	return nil, h.handleCheckPaymentStatusError(err, op)
}

func (h *PaymentHandler) ListUserPaymentsForUser(ctx context.Context, req *paymentv0.ListUserPaymentsForUserRequest) (*paymentv0.ListUserPaymentsForUserResponse, error) {
	const op = "handler.payment.ListUserPaymentsForUser"

	if err := validateListUserPaymentsForUserReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	payments, total, err := h.paymentService.ListUserPaymentsForUser(ctx, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		resp, err := toListUserPaymentsForUser(payments, total)
		if err != nil {
			h.log.Error(fmt.Sprintf("%s: %v", op, err))
			return nil, status.Error(codes.Internal, gen.ErrInternal)
		}
		return resp, nil
	}
	if errors.Is(err, service.ErrInvalidLimit) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *PaymentHandler) ListUserPaymentsForAdmin(ctx context.Context, req *paymentv0.ListUserPaymentsForAdminRequest) (*paymentv0.ListUserPaymentsForAdminResponse, error) {
	const op = "handler.payment.ListUserPaymentsForAdmin"

	if err := validateListUserPaymentsForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	payments, total, err := h.paymentService.ListUserPaymentsForAdmin(ctx, req.UserId, callerId, int(req.Page), int(req.Limit))
	if err == nil {
		resp, err := toListUserPaymentsForAdmin(payments, total)
		if err != nil {
			h.log.Error(fmt.Sprintf("%s: %v", op, err))
			return nil, status.Error(codes.Internal, gen.ErrInternal)
		}
		return resp, nil
	}
	if err := h.checkPermissionDeniedError(err, op); err != nil {
		return nil, err
	}
	if errors.Is(err, service.ErrInvalidLimit) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidLimit)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *PaymentHandler) CancelPaymentForUser(ctx context.Context, req *paymentv0.CancelPaymentRequest) (*emptypb.Empty, error) {
	const op = "handler.payment.CancelPaymentForUser"

	if err := validateCancelPaymentReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.paymentService.CancelPaymentUser(ctx, req.PaymentId, callerId)
	if err != nil {
		return nil, h.handleCancelPaymentError(err, op)
	}

	return &emptypb.Empty{}, nil
}

func (h *PaymentHandler) CancelPaymentForAdmin(ctx context.Context, req *paymentv0.CancelPaymentRequest) (*emptypb.Empty, error) {
	const op = "handler.payment.CancelPaymentForAdmin"

	if err := validateCancelPaymentReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.paymentService.CancelPaymentAdmin(ctx, req.PaymentId, callerId)
	if err != nil {
		return nil, h.handleCancelPaymentError(err, op)
	}

	return &emptypb.Empty{}, nil
}

func (h *PaymentHandler) HasPaymentForSubscription(ctx context.Context, req *paymentv0.HasPaymentForSubscriptionRequest) (*paymentv0.HasPaymentForSubscriptionResponse, error) {
	const op = "handler.payment.HasPaymentForSubscription"

	if err := validateHasPaymentForSubscription(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	exists, err := h.paymentService.HasPaymentForSubscription(ctx, req.SubscriptionId)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return &paymentv0.HasPaymentForSubscriptionResponse{
		Exists: exists,
	}, nil
}

func (h *PaymentHandler) handleCheckPaymentStatusError(err error, op string) error {
	if err := h.checkGRPCError(err, op); err != nil {
		return err
	}
	if err := h.checkNotFoundError(err, op); err != nil {
		return err
	}
	if err := h.checkPermissionDeniedError(err, op); err != nil {
		return err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return status.Error(codes.Internal, gen.ErrInternal)
}

func (h *PaymentHandler) handleCancelPaymentError(err error, op string) error {
	if err := h.checkGRPCError(err, op); err != nil {
		return err
	}
	if err := h.checkNotFoundError(err, op); err != nil {
		return err
	}
	if err := h.checkPermissionDeniedError(err, op); err != nil {
		return err
	}
	if err := h.checkFailedPreconditionError(err, op); err != nil {
		return err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return status.Error(codes.Internal, gen.ErrInternal)
}

func (h *PaymentHandler) checkGRPCError(err error, op string) error {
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

func (h *PaymentHandler) checkInvalidArgumentError(err error, op string) error {
	if errors.Is(err, service.ErrInvalidProvider) ||
		errors.Is(err, service.ErrInvalidPaymentType) ||
		errors.Is(err, service.ErrInvalidToken) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrInvalidProvider
		if errors.Is(err, service.ErrInvalidPaymentType) {
			message = gen.ErrInvalidPaymentType
		} else if errors.Is(err, service.ErrInvalidToken) {
			message = gen.ErrInvalidToken
		}

		return status.Error(codes.InvalidArgument, message)
	}

	return nil
}

func (h *PaymentHandler) checkNotFoundError(err error, op string) error {
	if errors.Is(err, service.ErrPaymentNotFound) ||
		errors.Is(err, service.ErrUserNotFound) ||
		errors.Is(err, service.ErrSubscriptionNotFound) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrPaymentNotFound
		if errors.Is(err, service.ErrUserNotFound) {
			message = gen.ErrUserNotFound
		} else if errors.Is(err, service.ErrSubscriptionNotFound) {
			message = gen.ErrSubscriptionNotFound
		}

		return status.Error(codes.NotFound, message)
	}

	return nil
}

func (h *PaymentHandler) checkFailedPreconditionError(err error, op string) error {
	if errors.Is(err, service.ErrUserHasActivePayment) ||
		errors.Is(err, service.ErrPaymentAlreadyPaid) ||
		errors.Is(err, service.ErrPaymentCancelled) ||
		errors.Is(err, service.ErrPaymentNotPending) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrUserHasActivePayment
		if errors.Is(err, service.ErrPaymentAlreadyPaid) {
			message = gen.ErrPaymentAlreadyPaid
		} else if errors.Is(err, service.ErrPaymentCancelled) {
			message = gen.ErrPaymentCancelled
		} else if errors.Is(err, service.ErrPaymentNotPending) {
			message = gen.ErrPaymentNotPending
		}

		return status.Error(codes.FailedPrecondition, message)
	}

	return nil
}

func (h *PaymentHandler) checkPermissionDeniedError(err error, op string) error {
	if errors.Is(err, service.ErrPaymentAccessDenied) ||
		errors.Is(err, service.ErrNotAdmin) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrPaymentAccessDenied
		if errors.Is(err, service.ErrNotAdmin) {
			message = gen.ErrNotAdmin
		}

		return status.Error(codes.PermissionDenied, message)
	}

	return nil
}

func (h *PaymentHandler) getAndValidateCallerId(ctx context.Context, op string) (int64, error) {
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
