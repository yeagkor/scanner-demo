package client

import (
	"context"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/protos/gen/go/authctx"
	subscriptionv0 "github.com/yeagkor/scanner-demo/protos/gen/go/subscription/v0"
	"google.golang.org/grpc"
)

type SubscriptionClient struct {
	client  subscriptionv0.SubscriptionServiceClient
	timeout time.Duration
}

func NewSubscriptionClient(conn *grpc.ClientConn, timeout time.Duration) *SubscriptionClient {
	return &SubscriptionClient{
		client:  subscriptionv0.NewSubscriptionServiceClient(conn),
		timeout: timeout,
	}
}

func (c *SubscriptionClient) CreatePendingSubscription(parent context.Context, userId, pricingId int64) (int64, float64, error) {
	const op = "client.SubscriptionClient.CreatePendingSubscription"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	ctxWithId := authctx.PutCallerId(ctx, userId)

	resp, err := c.client.CreatePendingSubscription(ctxWithId, &subscriptionv0.CreatePendingSubscriptionRequest{
		PricingId: pricingId,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return resp.SubscriptionId, resp.Price, nil
}

func (c *SubscriptionClient) ConfirmPendingSubscription(parent context.Context, subscriptionId int64) error {
	const op = "client.SubscriptionClient.ConfirmPendingSubscription"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	_, err := c.client.ConfirmPendingSubscription(ctx, &subscriptionv0.ConfirmPendingSubscriptionRequest{
		SubscriptionId: subscriptionId,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return nil
}

func (c *SubscriptionClient) CancelPendingSubscription(parent context.Context, subscriptionId int64) error {
	const op = "client.SubscriptionClient.CancelPendingSubscription"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	_, err := c.client.CancelPendingSubscription(ctx, &subscriptionv0.CancelPendingSubscriptionRequest{
		SubscriptionId: subscriptionId,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return nil
}

func (c *SubscriptionClient) OnPaymentSucceeded(parent context.Context, subscriptionId, paymentId int64) error {
	const op = "client.SubscriptionClient.OnPaymentSucceeded"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	_, err := c.client.OnPaymentSucceeded(ctx, &subscriptionv0.OnPaymentRequest{
		SubscriptionId: subscriptionId,
		PaymentId:      paymentId,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return nil
}

func (c *SubscriptionClient) OnPaymentFailed(parent context.Context, subscriptionId, paymentId int64) error {
	const op = "client.SubscriptionClient.OnPaymentFailed"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	_, err := c.client.OnPaymentFailed(ctx, &subscriptionv0.OnPaymentRequest{
		SubscriptionId: subscriptionId,
		PaymentId:      paymentId,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return nil
}
