package demoprovider

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/service/crypto_payment"
)

const Name = "demo"

const settlementDelaySeconds = 5

type Provider struct {
	db *sql.DB
}

func New(db *sql.DB) *Provider {
	return &Provider{db: db}
}

func (*Provider) CreatePayment(ctx context.Context, amount float64) (*cryptopayment.ProviderCreatePaymentResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	id := uuid.NewString()
	now := time.Now().UTC()

	return &cryptopayment.ProviderCreatePaymentResult{
		Uuid: id, CreatedAt: now, ExpiresAt: now.Add(time.Hour),
		Link: "https://checkout.example.test/" + id, AmountUSD: amount, AmountFiat: amount,
		Fiat: "USD", ProviderData: json.RawMessage(`{"simulated":true}`),
	}, nil
}

func (p *Provider) CancelPayment(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `
		UPDATE crypto_payments c
		SET provider_data = jsonb_set(c.provider_data, '{demo_cancelled_at}', to_jsonb(clock_timestamp()))
		FROM payments p
		WHERE c.payment_id = p.payment_id AND c.uuid = $1 AND p.provider = $2
		  AND p.status = 'pending'
		  AND NOT (c.provider_data ? 'demo_cancelled_at')
		  AND COALESCE(p.provider_created_at, p.created_at) + make_interval(secs => $3) > clock_timestamp()
	`, id, Name, settlementDelaySeconds)
	return err
}

func (*Provider) HandlePostback(context.Context, *cryptopayment.HandlePostbackParam) (*cryptopayment.ProviderCheckPaymentResult, error) {
	return nil, errors.New("the local demo provider settles by polling")
}

func (p *Provider) CheckPayment(ctx context.Context, id string) (*cryptopayment.ProviderCheckPaymentResult, error) {
	var amount float64
	var settlesAt time.Time
	var cancelledAt sql.NullTime
	var checkedAt time.Time
	err := p.db.QueryRowContext(ctx, `
		SELECT p.amount,
		       COALESCE(p.provider_created_at, p.created_at) + make_interval(secs => $3),
		       COALESCE((c.provider_data->>'demo_cancelled_at')::timestamptz, p.cancelled_at),
		       clock_timestamp()
		FROM crypto_payments c
		JOIN payments p ON p.payment_id = c.payment_id
		WHERE c.uuid = $1 AND p.provider = $2
		FOR UPDATE OF c
	`, id, Name, settlementDelaySeconds).Scan(&amount, &settlesAt, &cancelledAt, &checkedAt)
	if err != nil {
		return nil, err
	}

	result := &cryptopayment.ProviderCheckPaymentResult{
		Uuid: id, Status: entity.PaymentStatusPending, AmountToPayUSD: amount,
	}
	if cancelledAt.Valid {
		result.Status = entity.PaymentStatusCancelled
		result.CancelledAt = &cancelledAt.Time
		return result, nil
	}
	if !checkedAt.Before(settlesAt) {
		result.Status = entity.PaymentStatusPaid
		result.PaidAt = &settlesAt
		result.AmountPaidUSD = amount
	}
	return result, nil
}

func (p *Provider) CheckPayments(ctx context.Context, ids []string) ([]*cryptopayment.ProviderCheckPaymentResult, error) {
	results := make([]*cryptopayment.ProviderCheckPaymentResult, 0, len(ids))
	for _, id := range ids {
		result, err := p.CheckPayment(ctx, id)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}
