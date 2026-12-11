package client

import (
	"context"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/protos/gen"
	authv0 "github.com/yeagkor/scanner-demo/protos/gen/go/auth/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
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

func (c *AuthClient) IsAdmin(parent context.Context, userId int64) (bool, error) {
	const op = "client.AuthClient.IsAdmin"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	resp, err := c.client.IsAdmin(ctx, &authv0.IsAdminRequest{
		UserId: userId,
	})
	if err == nil {
		return resp.IsAdmin, nil
	}

	stErr, ok := status.FromError(err)
	if !ok {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	if stErr.Message() == gen.ErrUserNotFound {
		return false, ErrUserNotFound
	}

	return false, fmt.Errorf("%s: %s", op, stErr.Message())
}
