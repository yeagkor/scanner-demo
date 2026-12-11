package client

import (
	"context"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/protos/gen"
	referralv0 "github.com/yeagkor/scanner-demo/protos/gen/go/referral/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type ReferralClient struct {
	client  referralv0.ReferralServiceClient
	timeout time.Duration
}

func NewReferralClient(conn *grpc.ClientConn, timeout time.Duration) *ReferralClient {
	return &ReferralClient{
		client:  referralv0.NewReferralServiceClient(conn),
		timeout: timeout,
	}
}

func (c *ReferralClient) CreateReferralEarning(parent context.Context, param CreateReferralEarningParam) error {
	const op = "client.referral.CreateReferralEarning"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	_, err := c.client.CreateReferralEarning(ctx, &referralv0.CreateReferralEarningRequest{
		ReferrerId:       param.ReferrerId,
		ReferredUserId:   param.ReferredUserId,
		PaymentId:        param.PaymentId,
		PaymentAmountUsd: param.PaymentAmountUSD,
	})
	if err == nil {
		return nil
	}

	stErr, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%s: %w", op, err)
	}

	if stErr.Message() == gen.ErrEarningAlreadyExists {
		return fmt.Errorf("%s: %w", op, ErrEarningAlreadyExists)
	}

	return fmt.Errorf("%s: %s", op, stErr.Message())
}

func (c *ReferralClient) GetAllocatedRefereeClaim(parent context.Context, userId int64) (*ClaimView, error) {
	const op = "client.referral.GetAllocatedRefereeClaim"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	resp, err := c.client.GetAllocatedRefereeClaim(ctx, &referralv0.GetAllocatedRefereeClaimRequest{
		ReferredUserId: userId,
	})
	if err != nil {
		stErr, ok := status.FromError(err)
		if !ok {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		if stErr.Message() == gen.ErrClaimNotFound {
			return nil, fmt.Errorf("%s: %w", op, ErrAllocatedClaimNotFound)
		}

		return nil, fmt.Errorf("%s: %s", op, stErr.Message())
	}

	claim, err := toClaimView(resp)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claim, nil
}

func (c *ReferralClient) ConsumeRefereeClaim(parent context.Context, referredUserId, paymentId int64) error {
	const op = "client.referral.ConsumeRefereeClaim"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	_, err := c.client.ConsumeRefereeClaim(ctx, &referralv0.ConsumeRefereeClaimRequest{
		ReferredUserId: referredUserId,
		PaymentId:      paymentId,
	})
	if err == nil {
		return nil
	}

	stErr, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%s: %w", op, err)
	}

	switch stErr.Message() {
	case gen.ErrClaimNotFound:
		return fmt.Errorf("%s: %w", op, ErrAllocatedClaimNotFound)
	case gen.ErrClaimNotAllocated:
		return fmt.Errorf("%s: %w", op, ErrClaimNotAllocated)
	}

	return fmt.Errorf("%s: %s", op, stErr.Message())
}
