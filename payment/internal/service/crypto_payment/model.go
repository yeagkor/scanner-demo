package cryptopayment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/yeagkor/scanner-demo/payment/config"
	"github.com/yeagkor/scanner-demo/payment/internal/client"
	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/repo"
	"github.com/yeagkor/scanner-demo/payment/internal/service"
	paymentoutbox "github.com/yeagkor/scanner-demo/payment/internal/service/payment_outbox"
)

type Repository interface {
	Create(ctx context.Context, param *repo.CreateCryptoPaymentParam) (int64, error)
	GetById(ctx context.Context, paymentId int64) (*entity.CryptoPayment, error)
	GetByUuid(ctx context.Context, uuid string) (*entity.CryptoPayment, error)
	GetUserPaymentsForUser(ctx context.Context, userId int64, limit, offset int) ([]PaymentUserView, int32, error)
	GetUserPaymentsForAdmin(ctx context.Context, userId int64, limit, offset int) ([]PaymentAdminView, int32, error)
	GetForCheckByProvider(ctx context.Context, provider string, limit int) ([]entity.CryptoPayment, error)
	Update(ctx context.Context, payment *entity.CryptoPayment) error
	UpdateTx(ctx context.Context, tx *sql.Tx, payment *entity.CryptoPayment) error
}

type ProviderSettings struct {
	Provider PaymentProvider
	Cfg      config.ProviderConfig
}

type PaymentProvider interface {
	CreatePayment(ctx context.Context, amount float64) (*ProviderCreatePaymentResult, error)
	CancelPayment(ctx context.Context, uuid string) error
	HandlePostback(ctx context.Context, param *HandlePostbackParam) (*ProviderCheckPaymentResult, error)
	CheckPayment(ctx context.Context, uuid string) (*ProviderCheckPaymentResult, error)
	CheckPayments(ctx context.Context, uuids []string) ([]*ProviderCheckPaymentResult, error)
}

type PaymentOutboxService interface {
	CreateSubscriptionTx(ctx context.Context, tx *sql.Tx, param paymentoutbox.CreateSubscriptionParam) (int64, error)
	CreateReferralTx(ctx context.Context, tx *sql.Tx, param paymentoutbox.CreateReferralParam) (int64, error)
}

type ReferralClient interface {
	GetAllocatedRefereeClaim(ctx context.Context, userId int64) (*client.ClaimView, error)
	ConsumeRefereeClaim(ctx context.Context, referredUserId, paymentId int64) error
}

type CreatePaymentParam struct {
	UserId        int64
	PlanPricingId int64
	Provider      string
}

type HandlePostbackParam struct {
	Provider string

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

type ProviderCreatePaymentResult struct {
	CreatedAt time.Time
	ExpiresAt time.Time

	Uuid      string
	ToAddress string
	Link      string

	AmountUSD  float64
	AmountFiat float64
	Fiat       string

	FeeUSD        float64
	ServiceFeeUSD float64

	ProviderData json.RawMessage
}

type ProviderCheckPaymentResult struct {
	Status entity.PaymentStatus

	Uuid      string
	ToAddress string

	AmountCrypto float64

	AmountToPay    float64
	AmountToPayUSD float64
	AmountPaid     float64
	AmountPaidUSD  float64

	Fee        float64
	ServiceFee float64

	CryptoCurrency string
	CryptoNetwork  string

	PaidAt      *time.Time
	CancelledAt *time.Time
}

type PaymentUserView struct {
	PaymentId      int64
	SubscriptionId int64

	Status   entity.PaymentStatus
	Type     entity.PaymentType
	Provider string

	Amount   float64
	Currency string

	PaidAt      *time.Time
	CancelledAt *time.Time

	ProviderCreatedAt *time.Time
	ProviderExpiresAt *time.Time

	CancellationReason *string

	Uuid string
	Link string

	AmountToPay    *float64
	AmountToPayUSD *float64
	AmountPaid     *float64
	AmountPaidUSD  *float64

	CryptoCurrency *string
	CryptoNetwork  *string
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

func checkPaymentStatus(status entity.PaymentStatus) error {
	switch status {
	case entity.PaymentStatusPending:
		return nil
	case entity.PaymentStatusPartialPaid:
		return nil
	case entity.PaymentStatusPaid:
		return service.ErrPaymentAlreadyPaid
	case entity.PaymentStatusCancelled:
		return service.ErrPaymentCancelled
	default:
		return fmt.Errorf("unexpected payment status: %s", status)
	}
}

func makeCreateParam(serviceParam *CreatePaymentParam, subscriptionId int64, amount float64,
	referralDiscountPercent int, providerResult *ProviderCreatePaymentResult) *repo.CreateCryptoPaymentParam {
	if serviceParam == nil || providerResult == nil {
		return nil
	}

	return &repo.CreateCryptoPaymentParam{
		UserId:                  serviceParam.UserId,
		SubscriptionId:          subscriptionId,
		Provider:                serviceParam.Provider,
		Amount:                  amount,
		Currency:                providerResult.Fiat,
		ReferralDiscountPercent: referralDiscountPercent,
		ProviderCreatedAt:       providerResult.CreatedAt,
		ProviderExpiresAt:       providerResult.ExpiresAt,
		Uuid:                    providerResult.Uuid,
		ToAddress:               providerResult.ToAddress,
		Link:                    providerResult.Link,
		AmountUSD:               providerResult.AmountUSD,
		AmountFiat:              providerResult.AmountFiat,
		Fiat:                    providerResult.Fiat,
		FeeUSD:                  providerResult.FeeUSD,
		ServiceFeeUSD:           providerResult.ServiceFeeUSD,
		ProviderData:            providerResult.ProviderData,
	}
}

func handleCreateError(err error) error {
	return handleViolationError(err)
}

func handleGetError(err error) error {
	if errors.Is(err, repo.ErrPaymentNotFound) {
		return service.ErrPaymentNotFound
	}

	return err
}

func handleUpdateError(err error) error {
	if errors.Is(err, repo.ErrPaymentNotFound) {
		return service.ErrPaymentNotFound
	}
	if errors.Is(err, repo.ErrPaymentAlreadyPaid) {
		return service.ErrPaymentAlreadyPaid
	}
	if errors.Is(err, repo.ErrPaymentCancelled) {
		return service.ErrPaymentCancelled
	}

	return handleViolationError(err)
}

func handleViolationError(err error) error {
	if errors.Is(err, repo.ErrUserNotFound) {
		return service.ErrUserNotFound
	}
	if errors.Is(err, repo.ErrSubscriptionNotFound) {
		return service.ErrSubscriptionNotFound
	}
	if errors.Is(err, repo.ErrUserHasActivePayment) {
		return service.ErrUserHasActivePayment
	}
	if errors.Is(err, repo.ErrInvalidPaymentStatus) {
		return service.ErrInvalidPaymentStatus
	}
	if errors.Is(err, repo.ErrInvalidPaymentType) {
		return service.ErrInvalidPaymentType
	}

	return err
}

func greaterFloat(a, b float64) bool {
	const eps = 1e-8

	return a-b > eps
}

func applyReferralDiscount(price float64, discountPercent int) float64 {
	if discountPercent <= 0 {
		return price
	}

	discounted := price * (1 - float64(discountPercent)/100)
	return math.Round(discounted*100) / 100
}
