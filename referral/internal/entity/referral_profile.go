package entity

import "time"

type ProfileStatus string

const (
	ProfileStatusActive    ProfileStatus = "active"
	ProfileStatusSuspended ProfileStatus = "suspended"
	ProfileStatusClosed    ProfileStatus = "closed"
)

type ReferralProfile struct {
	ReferrerId int64

	ReferralToken string

	Status ProfileStatus

	AvailableUSD      float64
	TotalEarnedUSD    float64
	TotalWithdrawnUSD float64

	CreatedAt time.Time
	UpdatedAt time.Time
}
