package client

import (
	"errors"
	"time"

	referralv0 "github.com/yeagkor/scanner-demo/protos/gen/go/referral/v0"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrEarningAlreadyExists   = errors.New("earning already exists")
	ErrAllocatedClaimNotFound = errors.New("allocated claim not found")
	ErrClaimNotAllocated      = errors.New("claim not allocated")
)

type CreateReferralEarningParam struct {
	PaymentId        int64
	ReferrerId       int64
	ReferredUserId   int64
	PaymentAmountUSD float64
}

type ClaimView struct {
	ClaimId         int64
	ReferredUserId  int64
	ReferrerId      int64
	ReferralToken   string
	DiscountPercent int
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	ConsumedAt      *time.Time
}

type GRPCError struct {
	Code    codes.Code
	Message string
}

func (e GRPCError) Error() string {
	return e.Message
}

func makeGRPCError(err error) error {
	stErr, ok := status.FromError(err)
	if !ok {
		return err
	}

	return GRPCError{
		Code:    stErr.Code(),
		Message: stErr.Message(),
	}
}

func toClaimView(claim *referralv0.RefereeClaimView) (*ClaimView, error) {
	if claim == nil {
		return nil, nil
	}

	var createdAt, updatedAt time.Time
	if claim.CreatedAt == nil || claim.UpdatedAt == nil {
		return nil, errors.New("createdAt or updatedAt is nil")
	}
	createdAt = claim.CreatedAt.AsTime().UTC()
	updatedAt = claim.UpdatedAt.AsTime().UTC()

	var consumedAt *time.Time
	if claim.ConsumedAt != nil {
		consumedAtTime := claim.ConsumedAt.AsTime().UTC()
		consumedAt = &consumedAtTime
	}

	return &ClaimView{
		ClaimId:         claim.ClaimId,
		ReferredUserId:  claim.ReferredUserId,
		ReferrerId:      claim.ReferrerId,
		ReferralToken:   claim.ReferralToken,
		DiscountPercent: int(claim.DiscountPercent),
		Status:          claim.Status,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
		ConsumedAt:      consumedAt,
	}, nil
}
