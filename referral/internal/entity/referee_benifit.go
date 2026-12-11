package entity

import "time"

type RefereeBenifit struct {
	BenifitId  int64
	ReferrerId int64
	CreatedBy  int64
	UpdatedBy  int64

	DiscountPercent int
	IsActive        bool

	CreatedAt time.Time
	UpdatedAt time.Time
}
