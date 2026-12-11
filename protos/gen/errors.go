package gen

const (
	ErrInternal             = "INTERNAL_ERROR"
	ErrNilRequest           = "NIL_REQUEST"
	ErrUserNotFound         = "USER_NOT_FOUND"
	ErrPaymentNotFound      = "PAYMENT_NOT_FOUND"
	ErrSubscriptionNotFound = "SUBSCRIPTION_NOT_FOUND"

	ErrInvalidPaymentId     = "INVALID_PAYMENT_ID"
	ErrInvalidUserId        = "INVALID_USER_ID"
	ErrInvalidCallerId      = "INVALID_CALLER_ID"
	ErrInvalidClientIp      = "INVALID_CLIENT_IP"
	ErrInvalidPage          = "INVALID_PAGE"
	ErrInvalidLimit         = "INVALID_LIMIT"
	ErrInvalidStatus        = "INVALID_STATUS"
	ErrInvalidReferralToken = "INVALID_REFERRAL_TOKEN"

	ErrNotAdmin = "NOT_ADMIN"

	ErrBannedByIp = "BANNED_BY_IP"

	ErrInvalidSubscriptionUuid = "INVALID_SUBSCRIPTION_UUID"
)
