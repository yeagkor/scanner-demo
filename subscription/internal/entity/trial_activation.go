package entity

type TrialActivation struct {
	ActivationId   int64
	UserId         int64
	SubscriptionId int64

	TelegramUserId   int64
	TelegramUsername string
}
