package client

import (
	"context"
	"fmt"
	"time"

	authv0 "github.com/yeagkor/scanner-demo/protos/gen/go/auth/v0"
	"github.com/yeagkor/scanner-demo/protos/gen/go/authctx"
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

func (c *AuthClient) GetUserReferralsCount(parent context.Context, userId int64) (int32, error) {
	const op = "client.auth.GetUserReferralsCount"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	ctxWithId := authctx.PutCallerId(ctx, userId)

	resp, err := c.client.GetUserReferralsCount(ctxWithId, &authv0.GetUserReferralsCountRequest{})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return resp.Count, nil
}

func (c *AuthClient) ValidateTotpCode(parent context.Context, userId int64, totpCode *string) error {
	const op = "client.auth.ValidateTotpCode"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	_, err := c.client.ValidateTotpCode(ctx, &authv0.ValidateTotpCodeRequest{
		UserId:   userId,
		TotpCode: totpCode,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return nil
}

func (c *AuthClient) IsAdmin(parent context.Context, userId int64) (bool, error) {
	const op = "client.auth.IsAdmin"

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
