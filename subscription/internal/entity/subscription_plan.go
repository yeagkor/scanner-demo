package entity

import (
	"encoding/json"
	"time"
)

type SubscriptionPlan struct {
	PlanId    int64
	CreatedBy *int64
	UpdatedBy *int64

	Name         string
	Description  string
	Tier         int32
	DisplayOrder int32

	Features json.RawMessage
	Limits   json.RawMessage

	IsActive bool

	CreatedAt time.Time
	UpdatedAt time.Time
}
