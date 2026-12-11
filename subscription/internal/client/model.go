package client

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/yeagkor/scanner-demo/subscription/internal/entity"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type OnSubscriptionEventParam struct {
	SubscriptionId int64
	UserId         int64

	Event entity.OutboxEvent

	StartDate *time.Time
	EndDate   *time.Time

	CuLimit     *int64
	MaxSessions *int32

	Features json.RawMessage
	Limits   json.RawMessage
}

func toStructPB(raw json.RawMessage) (*structpb.Struct, error) {
	if raw == nil {
		return nil, nil
	}

	var s structpb.Struct
	if err := protojson.Unmarshal(raw, &s); err != nil {
		return nil, err
	}

	return &s, nil
}
