package client

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yeagkor/scanner-demo/protos/gen"
	referralv0 "github.com/yeagkor/scanner-demo/protos/gen/go/referral/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrReferralBenefitNotFound      = errors.New("benefit not found")
	ErrReferralReferrerNotFound     = errors.New("referrer not found")
	ErrReferralReferredUserNotFound = errors.New("referred user not found")
	ErrReferralClaimAlreadyExists   = errors.New("claim already exists")
	ErrReferralInvalidToken         = errors.New("invalid referral token")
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

func (c *ReferralClient) GetReferrerIdByToken(parent context.Context, referralToken string) (int64, error) {
	const op = "client.referral.GetReferrerIdByToken"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	resp, err := c.client.GetReferrerIdByToken(ctx, &referralv0.GetReferrerIdByTokenRequest{
		ReferralToken: referralToken,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, makeGRPCError(err))
	}

	return resp.ReferrerId, nil
}

func (c *ReferralClient) CreateRefereeClaim(parent context.Context, referredUserId int64, referralToken string) (int64, error) {
	const op = "client.referral.CreateRefereeClaim"

	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()

	resp, err := c.client.CreateRefereeClaim(ctx, &referralv0.CreateRefereeClaimRequest{
		ReferredUserId: referredUserId,
		ReferralToken:  referralToken,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, mapReferralError(err))
	}

	return resp.ClaimId, nil
}

func mapReferralError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	switch st.Message() {
	case gen.ErrBenefitNotFound:
		return ErrReferralBenefitNotFound
	case gen.ErrReferrerNotFound:
		return ErrReferralReferrerNotFound
	case gen.ErrReferredUserNotFound:
		return ErrReferralReferredUserNotFound
	case gen.ErrClaimAlreadyExists:
		return ErrReferralClaimAlreadyExists
	}

	if st.Code() == codes.InvalidArgument {
		return ErrReferralInvalidToken
	}

	return &GRPCError{
		Code:    st.Code(),
		Message: st.Message(),
	}
}
