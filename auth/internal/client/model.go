package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	subscriptionv0 "github.com/yeagkor/scanner-demo/protos/gen/go/subscription/v0"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

var (
	ErrActiveSubscriptionNotFound = errors.New("active subscription not found")
)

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

	return &GRPCError{
		Code:    stErr.Code(),
		Message: stErr.Message(),
	}
}

type UserActiveSubscriptionInfo struct {
	Features json.RawMessage
	Limits   json.RawMessage
	EndDate  *time.Time
}

func toUserActiveSubscriptionInfo(info *subscriptionv0.SubscriptionInfo) (*UserActiveSubscriptionInfo, error) {
	if info == nil {
		return nil, fmt.Errorf("response is nil")
	}

	features, err := toRawJson(info.Features)
	if err != nil {
		return nil, err
	}
	limits, err := toRawJson(info.Limits)
	if err != nil {
		return nil, err
	}

	var endDate *time.Time
	if info.EndDate != nil {
		endDateTime := info.EndDate.AsTime().UTC()
		endDate = &endDateTime
	}

	return &UserActiveSubscriptionInfo{
		Features: features,
		Limits:   limits,
		EndDate:  endDate,
	}, nil
}

func toRawJson(s *structpb.Struct) (json.RawMessage, error) {
	if s == nil {
		return nil, fmt.Errorf("struct is nil")
	}

	b, err := protojson.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("failed to convert proto struct to json: %w", err)
	}

	return json.RawMessage(b), nil
}
