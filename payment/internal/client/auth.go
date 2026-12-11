package client

import (
	"context"
	"fmt"
	"time"

	authv0 "github.com/yeagkor/scanner-demo/protos/gen/go/auth/v0"
	"google.golang.org/grpc"
)

type AuthClient struct {
	client  authv0.AuthServiceClient
	timeout time.Duration
}

func NewAuthClient(conn *grpc.ClientConn, timeout time.Duration) *AuthClient {
	return &AuthClient{
		client:  authv0.NewAuthServiceClient(conn),
		timeout: timeout,
	}
}

func (c *AuthClient) GetReferrerId(parent context.Context, userId int64) (*int64, error) {
	const op = "client.auth.GetReferrerId"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	resp, err := c.client.GetReferrerId(ctx, &authv0.GetReferrerIdRequest{
		UserId: userId,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return resp.ReferrerId, nil
}

func (c *AuthClient) IsAdmin(parent context.Context, userId int64) (bool, error) {
	const op = "client.AuthClient.IsAdmin"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	resp, err := c.client.IsAdmin(ctx, &authv0.IsAdminRequest{
		UserId: userId,
	})
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return resp.IsAdmin, nil
}
