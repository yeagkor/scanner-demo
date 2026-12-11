package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
)

const (
	MaxLimit = 100

	CreatePaymentPause = 10 * time.Minute
	CleanupInterval    = time.Minute
)

var (
	validPaymentTypes = map[entity.PaymentType]struct{}{
		entity.PaymentTypeCrypto: struct{}{},
	}
)

type Repository interface {
	CheckActivePayment(ctx context.Context, userId int64) error
	GetPayment(ctx context.Context, paymentId int64) (*entity.Payment, error)
	GetUserPaymentsForUser(ctx context.Context, userId int64, limit, offset int) ([]PaymentUserView, int32, error)
	GetUserPaymentsForAdmin(ctx context.Context, userId int64, limit, offset int) ([]PaymentAdminView, int32, error)
	GetPaymentType(ctx context.Context, paymentId int64) (entity.PaymentType, error)
	HasPaymentForSubscription(ctx context.Context, subscriptionId int64) (bool, error)
	CancelPaymentTx(ctx context.Context, tx *sql.Tx, paymentId int64) error
}

type CreatePaymentParam struct {
	UserId        int64
	PlanPricingId int64
	PaymentType   string
	Provider      string
}

type HandlePostbackParam struct {
	PaymentType string
	Provider    string

	Uuid      string
	ToAddress string
	Token     string

	Status string

	AmountCrypto float64

	AmountToPay    float64
	AmountToPayUSD float64
	AmountPaid     float64
	AmountPaidUSD  float64

	Fee        float64
	ServiceFee float64

	CryptoCurrency string
	CryptoNetwork  string

	FinishedAt *time.Time
}

type CheckPaymentStatusParam struct {
	PaymentId int64
	CallerId  int64
}

type CryptoPaymentUserView struct {
	Uuid string
	Link string

	AmountToPay    *float64
	AmountToPayUSD *float64
	AmountPaid     *float64
	AmountPaidUSD  *float64

	CryptoCurrency *string
	CryptoNetwork  *string
}

type CryptoPaymentAdminView struct {
	Uuid      string
	ToAddress string
	Link      string

	AmountCrypto *float64
	AmountUSD    float64
	AmountFiat   float64
	Fiat         string

	AmountToPay    *float64
	AmountToPayUSD *float64
	AmountPaid     *float64
	AmountPaidUSD  *float64

	Fee           *float64
	FeeUSD        float64
	ServiceFee    *float64
	ServiceFeeUSD float64

	CryptoCurrency *string
	CryptoNetwork  *string

	ProviderData json.RawMessage
}

type PaymentUserView struct {
	PaymentId          int64
	SubscriptionId     int64
	Status             entity.PaymentStatus
	Type               entity.PaymentType
	Provider           string
	Amount             float64
	Currency           string
	PaidAt             *time.Time
	CancelledAt        *time.Time
	ProviderCreatedAt  *time.Time
	ProviderExpiresAt  *time.Time
	CancellationReason *string

	Crypto *CryptoPaymentUserView
}

type PaymentAdminView struct {
	PaymentId      int64
	UserId         int64
	SubscriptionId int64

	Status   entity.PaymentStatus
	Type     entity.PaymentType
	Provider string

	Amount   float64
	Currency string

	CreatedAt   time.Time
	UpdatedAt   time.Time
	PaidAt      *time.Time
	CancelledAt *time.Time

	ProviderCreatedAt *time.Time
	ProviderExpiresAt *time.Time

	CancellationReason *string

	Crypto *CryptoPaymentAdminView
}

func validatePaymentType(paymentType string) error {
	if _, exists := validPaymentTypes[entity.PaymentType(paymentType)]; !exists {
		return service.ErrInvalidPaymentType
	}

	return nil
}

func validateLimit(limit int) error {
	if limit > MaxLimit {
		return service.ErrInvalidLimit
	}

	return nil
}
