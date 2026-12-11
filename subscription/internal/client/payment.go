package client

import (
	"context"
	"fmt"
	"time"

	paymentv0 "github.com/yeagkor/scanner-demo/protos/gen/go/payment/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type PaymentClient struct {
	client  paymentv0.PaymentServiceClient
	timeout time.Duration
}

func NewPaymentClient(conn *grpc.ClientConn, timeout time.Duration) *PaymentClient {
	return &PaymentClient{
		client:  paymentv0.NewPaymentServiceClient(conn),
		timeout: timeout,
	}
}

func (c *PaymentClient) HasPaymentForSubscription(parent context.Context, subscriptionId int64) (bool, error) {
	const op = "client.payment.HasPaymentForSubscription"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	resp, err := c.client.HasPaymentForSubscription(ctx, &paymentv0.HasPaymentForSubscriptionRequest{
		SubscriptionId: subscriptionId,
	})
	if err == nil {
		return resp.Exists, nil
	}

	stErr, ok := status.FromError(err)
	if !ok {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return false, fmt.Errorf("%s: %s", op, stErr.Message())
}
