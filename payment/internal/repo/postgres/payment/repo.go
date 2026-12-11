package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/repo"
	"github.com/yeagkor/scanner-demo/payment/internal/repo/postgres"
	"github.com/yeagkor/scanner-demo/payment/internal/service/payment"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CheckActivePayment(ctx context.Context, userId int64) error {
	const op = "repo.postgres.payment.CheckActivePayment"

	query := `
		SELECT 1 FROM payments
		WHERE user_id = $1 AND status IN ($2, $3)`

	var exists int
	err := r.db.QueryRowContext(ctx, query, userId, entity.PaymentStatusPending, entity.PaymentStatusPartialPaid).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return fmt.Errorf("%s: %w", op, repo.ErrUserHasActivePayment)
}

func (r *Repository) GetPayment(ctx context.Context, paymentId int64) (*entity.Payment, error) {
	const op = "repo.postgres.payment.GetPayment"

	query := `
		SELECT payment_id, user_id, subscription_id, status, type, provider,
		amount, currency, created_at, updated_at, next_check_at, paid_at,
		cancelled_at, provider_created_at, provider_expires_at, cancellation_reason
		FROM payments WHERE payment_id = $1`

	var p entity.Payment
	err := r.db.QueryRowContext(ctx, query, paymentId).Scan(
		&p.PaymentId, &p.UserId, &p.SubscriptionId, &p.Status, &p.Type, &p.Provider,
		&p.Amount, &p.Currency, &p.CreatedAt, &p.UpdatedAt, &p.NextCheckAt, &p.PaidAt,
		&p.CancelledAt, &p.ProviderCreatedAt, &p.ProviderExpiresAt, &p.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPaymentNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &p, nil
}

func (r *Repository) GetUserPaymentsForUser(ctx context.Context, userId int64, limit, offset int) ([]payment.PaymentUserView, int32, error) {
	const op = "repo.postgres.payment.GetUserPaymentsForUser"

	query := `
		SELECT p.payment_id, p.subscription_id, p.status, p.type, p.provider,
		p.amount, p.currency, p.paid_at, p.cancelled_at,
		p.provider_created_at, p.provider_expires_at, p.cancellation_reason,
		cp.uuid, cp.link, cp.amount_to_pay, cp.amount_to_pay_usd,
		cp.amount_paid, cp.amount_paid_usd,
		cp.crypto_currency, cp.crypto_network, COUNT(*) OVER () AS total
		FROM payments p
		LEFT JOIN crypto_payments cp ON cp.payment_id = p.payment_id AND p.type = 'crypto'
		WHERE p.user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		payments []payment.PaymentUserView
		total    int32
	)

	for rows.Next() {
		var p payment.PaymentUserView
		var cp tempCryptoPaymentForUser

		err := rows.Scan(&p.PaymentId, &p.SubscriptionId, &p.Status, &p.Type, &p.Provider,
			&p.Amount, &p.Currency, &p.PaidAt, &p.CancelledAt,
			&p.ProviderCreatedAt, &p.ProviderExpiresAt, &p.CancellationReason,
			&cp.Uuid, &cp.Link, &cp.AmountToPay, &cp.AmountToPayUSD,
			&cp.AmountPaid, &cp.AmountPaidUSD,
			&cp.CryptoCurrency, &cp.CryptoNetwork, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		if p.Type == entity.PaymentTypeCrypto {
			if !isValidCryptoPaymentForUser(cp) {
				continue
			}
			p.Crypto = &payment.CryptoPaymentUserView{
				Uuid:           *cp.Uuid,
				Link:           *cp.Link,
				AmountToPay:    cp.AmountToPay,
				AmountToPayUSD: cp.AmountToPayUSD,
				AmountPaid:     cp.AmountPaid,
				AmountPaidUSD:  cp.AmountPaidUSD,
				CryptoCurrency: cp.CryptoCurrency,
				CryptoNetwork:  cp.CryptoNetwork,
			}
		}
		payments = append(payments, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return payments, total, nil
}

func (r *Repository) GetUserPaymentsForAdmin(ctx context.Context, userId int64, limit, offset int) ([]payment.PaymentAdminView, int32, error) {
	const op = "repo.postgres.payment.GetUserPaymentsForAdmin"

	query := `
		SELECT p.payment_id, p.user_id, p.subscription_id, p.status, p.type, p.provider,
		p.amount, p.currency, p.created_at, p.updated_at, p.paid_at, p.cancelled_at,
		p.provider_created_at, p.provider_expires_at, p.cancellation_reason,
		cp.uuid, cp.to_address, cp.link,
		cp.amount_crypto, cp.amount_usd, cp.amount_fiat, cp.fiat,
		cp.amount_to_pay, cp.amount_to_pay_usd, cp.amount_paid, cp.amount_paid_usd,
		cp.fee, cp.fee_usd, cp.service_fee, cp.service_fee_usd,
		cp.crypto_currency, cp.crypto_network, cp.provider_data, COUNT(*) OVER () AS total
		FROM payments p
		LEFT JOIN crypto_payments cp ON cp.payment_id = p.payment_id AND p.type = 'crypto'
		WHERE p.user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		payments []payment.PaymentAdminView
		total    int32
	)

	for rows.Next() {
		var p payment.PaymentAdminView
		var cp tempCryptoPaymentForAdmin

		err := rows.Scan(&p.PaymentId, &p.UserId, &p.SubscriptionId, &p.Status, &p.Type, &p.Provider,
			&p.Amount, &p.Currency, &p.CreatedAt, &p.UpdatedAt, &p.PaidAt, &p.CancelledAt,
			&p.ProviderCreatedAt, &p.ProviderExpiresAt, &p.CancellationReason,
			&cp.Uuid, &cp.ToAddress, &cp.Link,
			&cp.AmountCrypto, &cp.AmountUSD, &cp.AmountFiat, &cp.Fiat,
			&cp.AmountToPay, &cp.AmountToPayUSD, &cp.AmountPaid, &cp.AmountPaidUSD,
			&cp.Fee, &cp.FeeUSD, &cp.ServiceFee, &cp.ServiceFeeUSD,
			&cp.CryptoCurrency, &cp.CryptoNetwork, &cp.ProviderData, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		if p.Type == entity.PaymentTypeCrypto {
			if !isValidCryptoPaymentForAdmin(cp) {
				continue
			}
			p.Crypto = &payment.CryptoPaymentAdminView{
				Uuid:           *cp.Uuid,
				ToAddress:      *cp.ToAddress,
				Link:           *cp.Link,
				AmountCrypto:   cp.AmountCrypto,
				AmountUSD:      *cp.AmountUSD,
				AmountFiat:     *cp.AmountFiat,
				Fiat:           *cp.Fiat,
				AmountToPay:    cp.AmountToPay,
				AmountToPayUSD: cp.AmountToPayUSD,
				AmountPaid:     cp.AmountPaid,
				AmountPaidUSD:  cp.AmountPaidUSD,
				Fee:            cp.FeeUSD,
				FeeUSD:         *cp.FeeUSD,
				ServiceFee:     cp.ServiceFeeUSD,
				ServiceFeeUSD:  *cp.ServiceFeeUSD,
				CryptoCurrency: cp.CryptoCurrency,
				CryptoNetwork:  cp.CryptoNetwork,
				ProviderData:   *cp.ProviderData,
			}
		}
		payments = append(payments, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return payments, total, nil
}

func (r *Repository) GetPaymentType(ctx context.Context, paymentId int64) (entity.PaymentType, error) {
	const op = "repo.postgres.payment.GetPaymentType"

	query := `SELECT type FROM payments WHERE payment_id = $1`

	var paymentType entity.PaymentType
	err := r.db.QueryRowContext(ctx, query, paymentId).Scan(&paymentType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("%s: %w", op, repo.ErrPaymentNotFound)
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return paymentType, nil
}

func (r *Repository) HasPaymentForSubscription(ctx context.Context, subscriptionId int64) (bool, error) {
	const op = "repo.postgres.payment.HasPaymentForSubscription"

	query := `SELECT EXISTS (SELECT 1 FROM payments WHERE subscription_id = $1)`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, subscriptionId).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
}

func (r *Repository) CancelPaymentTx(ctx context.Context, tx *sql.Tx, paymentId int64) error {
	const op = "repo.postgres.payment.CancelPaymentTx"

	query := `
		UPDATE payments SET
		status = $1, updated_at = now(), cancelled_at = now()
		WHERE payment_id = $2 AND status IN ('pending');`

	res, err := tx.ExecContext(ctx, query, entity.PaymentStatusCancelled, paymentId)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		err = r.handleUpdateError(ctx, tx, paymentId)
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) handleUpdateError(ctx context.Context, q postgres.Querier, paymentId int64) error {
	query := `SELECT status FROM payments WHERE payment_id = $1;`

	var status entity.PaymentStatus
	err := q.QueryRowContext(ctx, query, paymentId).Scan(&status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrPaymentNotFound
		}
		return err
	}

	if status != entity.PaymentStatusPending {
		return repo.ErrPaymentNotPending
	}

	return fmt.Errorf("unexpected error: unexpected payment status: %s", status)
}
