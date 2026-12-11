package client

import (
	"context"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/protos/gen"
	"github.com/yeagkor/scanner-demo/protos/gen/go/authctx"
	subscriptionv0 "github.com/yeagkor/scanner-demo/protos/gen/go/subscription/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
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

func (c *SubscriptionClient) GetUserActiveSubscriptionInfo(parent context.Context, userId int64) (*UserActiveSubscriptionInfo, error) {
	const op = "client.subscription.GetUserActiveSubscriptionForAdmin"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	ctxWithId := authctx.PutCallerId(ctx, userId)

	resp, err := c.client.GetUserActiveSubscriptionInfo(ctxWithId, &subscriptionv0.GetUserActiveSubscriptionInfoRequest{})
	if err == nil {
		info, err := toUserActiveSubscriptionInfo(resp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		return info, nil
	}

	stErr, ok := status.FromError(err)
	if !ok {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if stErr.Message() == gen.ErrActiveSubscriptionNotFound {
		return nil, fmt.Errorf("%s: %w", op, ErrActiveSubscriptionNotFound)
	}

	return nil, fmt.Errorf("%s: %w", op, makeGRPCError(err))
}
