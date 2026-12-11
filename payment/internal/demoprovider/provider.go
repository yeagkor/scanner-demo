package demoprovider

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	cryptopayment "github.com/yeagkor/scanner-demo/payment/internal/service/crypto_payment"
)

const Name = "demo"

type Provider struct {
	db *sql.DB
}

func New(db *sql.DB) *Provider {
	return &Provider{db: db}
}

func (p *Provider) CreatePayment(ctx context.Context, amount float64) (*cryptopayment.ProviderCreatePaymentResult, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := p.db.ExecContext(ctx, `INSERT INTO demo_invoices (invoice_id, amount, settles_at)
		VALUES ($1, $2, $3)`, id, amount, now.Add(5*time.Second))
	if err != nil {
		return nil, err
	}

	return &cryptopayment.ProviderCreatePaymentResult{
		Uuid: id, CreatedAt: now, ExpiresAt: now.Add(time.Hour),
		Link: "https://checkout.example.test/" + id, AmountUSD: amount, AmountFiat: amount,
		Fiat: "USD", ProviderData: json.RawMessage(`{"simulated":true}`),
	}, nil
}

func (p *Provider) CancelPayment(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, `UPDATE demo_invoices SET cancelled_at = now()
		WHERE invoice_id = $1 AND cancelled_at IS NULL AND settles_at > now()`, id)
	return err
}

func (*Provider) HandlePostback(context.Context, *cryptopayment.HandlePostbackParam) (*cryptopayment.ProviderCheckPaymentResult, error) {
	return nil, errors.New("the local demo provider settles by polling")
}

func (p *Provider) CheckPayment(ctx context.Context, id string) (*cryptopayment.ProviderCheckPaymentResult, error) {
	var amount float64
	var settlesAt time.Time
	var cancelledAt sql.NullTime
	err := p.db.QueryRowContext(ctx, `SELECT amount, settles_at, cancelled_at
		FROM demo_invoices WHERE invoice_id = $1`, id).Scan(&amount, &settlesAt, &cancelledAt)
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
	if !time.Now().Before(settlesAt) {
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
