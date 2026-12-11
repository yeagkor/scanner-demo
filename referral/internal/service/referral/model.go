package referral

type UserStats struct {
	AvailableUSD      float64
	PendingUSD        float64
	TotalEarnedUSD    float64
	EarnedLast30Days  float64
	TotalWithdrawnUSD float64

	ReferralsCount int32
	EarningsCount  int32

	CurrentPercent int32

	MinWithdrawalAmount float64
	MaxWithdrawalAmount float64
}
