package cryptopayment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/payment/internal/entity"
	"github.com/yeagkor/scanner-demo/payment/internal/repo"
	"github.com/yeagkor/scanner-demo/payment/internal/repo/postgres"
	cryptopayment "github.com/yeagkor/scanner-demo/payment/internal/service/crypto_payment"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, param *repo.CreateCryptoPaymentParam) (int64, error) {
	const op = "repo.cryptopayment.Create"

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	paymentId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return paymentId, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateCryptoPaymentParam) (int64, error) {
	const op = "repo.cryptopayment.CreateTx"

	paymentId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return paymentId, nil
}

func (r *Repository) GetById(ctx context.Context, paymentId int64) (*entity.CryptoPayment, error) {
	const op = "repo.cryptopayment.GetById"

	query := `
		SELECT
			p.payment_id, p.user_id, p.subscription_id,
			p.status, p.type, p.provider, p.amount, p.currency, p.referral_discount_percent,
			p.created_at, p.updated_at, p.next_check_at, p.paid_at, p.cancelled_at,
			p.provider_created_at, p.provider_expires_at, p.cancellation_reason,
			c.uuid, c.to_address, c.link,
			c.amount_crypto, c.amount_usd, c.amount_fiat, c.fiat,
			c.amount_to_pay, c.amount_to_pay_usd,
			c.amount_paid, c.amount_paid_usd,
			c.fee, c.fee_usd, c.service_fee, c.service_fee_usd,
			c.crypto_currency, c.crypto_network, c.provider_data
		FROM payments p
		JOIN crypto_payments c ON c.payment_id = p.payment_id
		WHERE p.payment_id = $1 AND p.type = $2;`

	payment, err := r.getById(ctx, r.db, query, paymentId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return payment, nil
}

func (r *Repository) GetByIdTx(ctx context.Context, tx *sql.Tx, paymentId int64) (*entity.CryptoPayment, error) {
	const op = "repo.cryptopayment.GetByIdTx"

	query := `
		SELECT
			p.payment_id, p.user_id, p.subscription_id,
			p.status, p.type, p.provider, p.amount, p.currency, p.referral_discount_percent,
			p.created_at, p.updated_at, p.next_check_at, p.paid_at, p.cancelled_at,
			p.provider_created_at, p.provider_expires_at, p.cancellation_reason,
			c.uuid, c.to_address, c.link,
			c.amount_crypto, c.amount_usd, c.amount_fiat, c.fiat,
			c.amount_to_pay, c.amount_to_pay_usd,
			c.amount_paid, c.amount_paid_usd,
			c.fee, c.fee_usd, c.service_fee, c.service_fee_usd,
			c.crypto_currency, c.crypto_network, c.provider_data
		FROM payments p
		JOIN crypto_payments c ON c.payment_id = p.payment_id
		WHERE p.payment_id = $1 AND p.type = $2 FOR UPDATE OF p;`

	payment, err := r.getById(ctx, tx, query, paymentId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return payment, nil
}

func (r *Repository) GetByUuid(ctx context.Context, uuid string) (*entity.CryptoPayment, error) {
	const op = "repo.cryptopayment.GetByUuid"

	query := `
		SELECT
			p.payment_id, p.user_id, p.subscription_id,
			p.status, p.type, p.provider, p.amount, p.currency, p.referral_discount_percent,
			p.created_at, p.updated_at, p.next_check_at, p.paid_at, p.cancelled_at,
			p.provider_created_at, p.provider_expires_at, p.cancellation_reason,
			c.uuid, c.to_address, c.link,
			c.amount_crypto, c.amount_usd, c.amount_fiat, c.fiat,
			c.amount_to_pay, c.amount_to_pay_usd,
			c.amount_paid, c.amount_paid_usd,
			c.fee, c.fee_usd, c.service_fee, c.service_fee_usd,
			c.crypto_currency, c.crypto_network, c.provider_data
		FROM payments p
		JOIN crypto_payments c ON c.payment_id = p.payment_id
		WHERE c.uuid = $1 AND p.type = $2;`

	payment, err := r.getByUuid(ctx, r.db, query, uuid)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return payment, nil
}

func (r *Repository) GetUserPaymentsForUser(ctx context.Context, userId int64, limit, offset int) ([]cryptopayment.PaymentUserView, int32, error) {
	const op = "repo.cryptopayment.GetPaymentsForUser"

	query := `
		SELECT payment_id, subscription_id, status, type, provider,
		amount, currency, paid_at, cancelled_at,
		provider_created_at, provider_expires_at, cancellation_reason,
		uuid, link, amount_to_pay, amount_to_pay_usd, amount_paid, amount_paid_usd,
		crypto_currency, crypto_network, COUNT(*) OVER () AS total
		FROM crypto_payments WHERE user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3;`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		payments []cryptopayment.PaymentUserView
		total    int32
	)
	for rows.Next() {
		var payment cryptopayment.PaymentUserView
		err := rows.Scan(&payment.PaymentId, &payment.SubscriptionId, &payment.Status, &payment.Type, &payment.Provider,
			&payment.Amount, &payment.Currency, &payment.PaidAt, &payment.CancelledAt,
			&payment.ProviderCreatedAt, &payment.ProviderExpiresAt, &payment.CancellationReason,
			&payment.Uuid, &payment.Link, &payment.AmountToPay, &payment.AmountToPayUSD, &payment.AmountPaid, &payment.AmountPaidUSD,
			&payment.CryptoCurrency, &payment.CryptoNetwork, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return payments, total, nil
}

func (r *Repository) GetUserPaymentsForAdmin(ctx context.Context, userId int64, limit, offset int) ([]cryptopayment.PaymentAdminView, int32, error) {
	const op = "repo.cryptopayment.GetPaymentsForAdmin"

	query := `
		SELECT payment_id, user_id, subscription_id, status, type, provider,
		amount, currency, created_at, updated_at, paid_at, cancelled_at,
		provider_created_at, provider_expires_at, cancellation_reason,
		uuid, to_address, link, amount_crypto, amount_usd, amount_fiat, fiat,
		amount_to_pay, amount_to_pay_usd, amount_paid, amount_paid_usd,
		fee, fee_usd, service_fee, service_fee_usd,
		crypto_currency, crypto_network, provider_data, COUNT(*) OVER () AS total
		FROM crypto_payments WHERE user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3;`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		payments []cryptopayment.PaymentAdminView
		total    int32
	)
	for rows.Next() {
		var payment cryptopayment.PaymentAdminView
		err := rows.Scan(&payment.PaymentId, &payment.UserId, &payment.SubscriptionId, &payment.Status, &payment.Type, &payment.Provider,
			&payment.Amount, &payment.Currency, &payment.CreatedAt, &payment.UpdatedAt, &payment.PaidAt, &payment.CancelledAt,
			&payment.ProviderCreatedAt, &payment.ProviderExpiresAt, &payment.CancellationReason,
			&payment.Uuid, &payment.ToAddress, &payment.Link, &payment.AmountCrypto, &payment.AmountUSD, &payment.AmountFiat, &payment.Fiat,
			&payment.AmountToPay, &payment.AmountToPayUSD, &payment.AmountPaid, &payment.AmountPaidUSD,
			&payment.Fee, &payment.FeeUSD, &payment.ServiceFee, &payment.ServiceFeeUSD,
			&payment.CryptoCurrency, &payment.CryptoNetwork, &payment.ProviderData, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return payments, total, nil
}

func (r *Repository) GetForCheckByProvider(ctx context.Context, provider string, limit int) ([]entity.CryptoPayment, error) {
	const op = "repo.cryptopayment.GetForCheckByProvider"

	query := `
		SELECT
			p.payment_id, p.user_id, p.subscription_id,
			p.status, p.type, p.provider, p.amount, p.currency, p.referral_discount_percent,
			p.created_at, p.updated_at, p.next_check_at, p.paid_at, p.cancelled_at,
			p.provider_created_at, p.provider_expires_at, p.cancellation_reason,
			c.uuid, c.to_address, c.link,
			c.amount_crypto, c.amount_usd, c.amount_fiat, c.fiat,
			c.amount_to_pay, c.amount_to_pay_usd,
			c.amount_paid, c.amount_paid_usd,
			c.fee, c.fee_usd, c.service_fee, c.service_fee_usd,
			c.crypto_currency, c.crypto_network, c.provider_data
		FROM payments p
		JOIN crypto_payments c ON c.payment_id = p.payment_id
		WHERE p.type = $1 AND p.provider = $2 AND p.status IN ('pending', 'partial_paid')
		AND p.next_check_at <= now()
		ORDER BY p.next_check_at, p.created_at LIMIT $3;`

	rows, err := r.db.QueryContext(ctx, query, entity.PaymentTypeCrypto, provider, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var payments []entity.CryptoPayment
	for rows.Next() {
		var payment entity.CryptoPayment
		err := rows.Scan(&payment.PaymentId, &payment.UserId, &payment.SubscriptionId,
			&payment.Status, &payment.Type, &payment.Provider, &payment.Amount, &payment.Currency, &payment.ReferralDiscountPercent,
			&payment.CreatedAt, &payment.UpdatedAt, &payment.NextCheckAt, &payment.PaidAt, &payment.CancelledAt,
			&payment.ProviderCreatedAt, &payment.ProviderExpiresAt, &payment.CancellationReason,
			&payment.Uuid, &payment.ToAddress, &payment.Link, &payment.AmountCrypto, &payment.AmountUSD, &payment.AmountFiat,
			&payment.Fiat, &payment.AmountToPay, &payment.AmountToPayUSD, &payment.AmountPaid, &payment.AmountPaidUSD,
			&payment.Fee, &payment.FeeUSD, &payment.ServiceFee, &payment.ServiceFeeUSD,
			&payment.CryptoCurrency, &payment.CryptoNetwork, &payment.ProviderData)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return payments, nil
}

func (r *Repository) Update(ctx context.Context, payment *entity.CryptoPayment) error {
	const op = "repo.cryptopayment.Update"

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	if err := r.update(ctx, tx, payment); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, payment *entity.CryptoPayment) error {
	const op = "repo.cryptopayment.UpdateTx"

	if err := r.update(ctx, tx, payment); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) create(ctx context.Context, q postgres.Querier, param *repo.CreateCryptoPaymentParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	paymentId, err := r.createBase(ctx, q, param)
	if err != nil {
		return 0, err
	}

	if err := r.createCrypto(ctx, q, paymentId, param); err != nil {
		return 0, err
	}

	return paymentId, nil
}

func (r *Repository) createBase(ctx context.Context, q postgres.Querier, param *repo.CreateCryptoPaymentParam) (int64, error) {
	query := `
		INSERT INTO payments (user_id, subscription_id, status, type, provider,
		amount, currency, referral_discount_percent, provider_created_at, provider_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING payment_id;`

	var referralDiscountPercent any
	if param.ReferralDiscountPercent > 0 {
		referralDiscountPercent = param.ReferralDiscountPercent
	}

	var paymentId int64
	err := q.QueryRowContext(ctx, query,
		param.UserId, param.SubscriptionId, entity.PaymentStatusPending, entity.PaymentTypeCrypto, param.Provider,
		param.Amount, param.Currency, referralDiscountPercent, param.ProviderCreatedAt, param.ProviderExpiresAt).Scan(&paymentId)
	if err == nil {
		return paymentId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_payments_user":
				return 0, repo.ErrUserNotFound
			case "fk_payments_subscription":
				return 0, repo.ErrSubscriptionNotFound
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			switch pgErr.Constraint {
			case "idx_unique_active_payment_per_user":
				return 0, repo.ErrUserHasActivePayment
			}
		} else if pgErr.Code == postgres.CodeCheckViolation {
			switch pgErr.Constraint {
			case "chk_payments_status":
				return 0, repo.ErrInvalidPaymentStatus
			case "chk_payments_type":
				return 0, repo.ErrInvalidPaymentType
			}
		}
	}

	return 0, err
}

func (r *Repository) createCrypto(ctx context.Context, q postgres.Querier, paymentId int64, param *repo.CreateCryptoPaymentParam) error {
	query := `
		INSERT INTO crypto_payments (payment_id, uuid, to_address, link,
		amount_usd, amount_fiat, fiat, fee_usd, service_fee_usd, provider_data)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING payment_id;`

	if param.ProviderData == nil {
		param.ProviderData = json.RawMessage("{}")
	}

	_, err := q.ExecContext(ctx, query,
		paymentId, param.Uuid, param.ToAddress, param.Link,
		param.AmountUSD, param.AmountFiat, param.Fiat, param.FeeUSD, param.ServiceFeeUSD, param.ProviderData)
	if err == nil {
		return nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			switch pgErr.Constraint {
			case "fk_crypto_payment":
				return repo.ErrPaymentNotFound
			}
		}
	}

	return err
}

func (r *Repository) getById(ctx context.Context, q postgres.Querier, query string, paymentId int64) (*entity.CryptoPayment, error) {
	var payment entity.CryptoPayment
	err := q.QueryRowContext(ctx, query, paymentId, entity.PaymentTypeCrypto).Scan(
		&payment.PaymentId, &payment.UserId, &payment.SubscriptionId,
		&payment.Status, &payment.Type, &payment.Provider, &payment.Amount, &payment.Currency, &payment.ReferralDiscountPercent,
		&payment.CreatedAt, &payment.UpdatedAt, &payment.NextCheckAt, &payment.PaidAt, &payment.CancelledAt,
		&payment.ProviderCreatedAt, &payment.ProviderExpiresAt, &payment.CancellationReason,
		&payment.Uuid, &payment.ToAddress, &payment.Link, &payment.AmountCrypto, &payment.AmountUSD, &payment.AmountFiat,
		&payment.Fiat, &payment.AmountToPay, &payment.AmountToPayUSD, &payment.AmountPaid, &payment.AmountPaidUSD,
		&payment.Fee, &payment.FeeUSD, &payment.ServiceFee, &payment.ServiceFeeUSD,
		&payment.CryptoCurrency, &payment.CryptoNetwork, &payment.ProviderData)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPaymentNotFound
		}
		return nil, err
	}

	return &payment, nil
}

func (r *Repository) getByUuid(ctx context.Context, q postgres.Querier, query, uuid string) (*entity.CryptoPayment, error) {
	var payment entity.CryptoPayment
	err := q.QueryRowContext(ctx, query, uuid, entity.PaymentTypeCrypto).Scan(
		&payment.PaymentId, &payment.UserId, &payment.SubscriptionId,
		&payment.Status, &payment.Type, &payment.Provider, &payment.Amount, &payment.Currency, &payment.ReferralDiscountPercent,
		&payment.CreatedAt, &payment.UpdatedAt, &payment.NextCheckAt, &payment.PaidAt, &payment.CancelledAt,
		&payment.ProviderCreatedAt, &payment.ProviderExpiresAt, &payment.CancellationReason,
		&payment.Uuid, &payment.ToAddress, &payment.Link, &payment.AmountCrypto, &payment.AmountUSD, &payment.AmountFiat,
		&payment.Fiat, &payment.AmountToPay, &payment.AmountToPayUSD, &payment.AmountPaid, &payment.AmountPaidUSD,
		&payment.Fee, &payment.FeeUSD, &payment.ServiceFee, &payment.ServiceFeeUSD,
		&payment.CryptoCurrency, &payment.CryptoNetwork, &payment.ProviderData)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrPaymentNotFound
		}
		return nil, err
	}

	return &payment, nil
}

func (r *Repository) update(ctx context.Context, q postgres.Querier, payment *entity.CryptoPayment) error {
	if err := r.updateBase(ctx, q, payment); err != nil {
		return err
	}

	if err := r.updateCrypto(ctx, q, payment); err != nil {
		return err
	}

	return nil
}

func (r *Repository) updateBase(ctx context.Context, q postgres.Querier, payment *entity.CryptoPayment) error {
	query := `
		UPDATE payments SET
		status = $1, updated_at = now(), next_check_at = $2, paid_at = $3, cancelled_at = $4,
		provider_expires_at = $5, cancellation_reason = $6
		WHERE payment_id = $7 AND status NOT IN ('paid', 'cancelled') AND type = $8`

	res, err := q.ExecContext(ctx, query,
		payment.Status, payment.NextCheckAt, payment.PaidAt, payment.CancelledAt,
		payment.ProviderExpiresAt, payment.CancellationReason,
		payment.PaymentId, entity.PaymentTypeCrypto)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return r.handleUpdateError(ctx, q, payment.PaymentId)
	}

	return nil
}

func (r *Repository) updateCrypto(ctx context.Context, q postgres.Querier, payment *entity.CryptoPayment) error {
	query := `
		UPDATE crypto_payments SET
		to_address = $1, amount_crypto = $2, amount_to_pay = $3, amount_to_pay_usd = $4,
		amount_paid = $5, amount_paid_usd = $6, fee = $7, service_fee = $8,
		crypto_currency = $9, crypto_network = $10, provider_data = $11
		WHERE payment_id = $12`

	_, err := q.ExecContext(ctx, query,
		payment.ToAddress, payment.AmountCrypto, payment.AmountToPay, payment.AmountToPayUSD,
		payment.AmountPaid, payment.AmountPaidUSD, payment.Fee, payment.ServiceFee,
		payment.CryptoCurrency, payment.CryptoNetwork, payment.ProviderData,
		payment.PaymentId)
	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) handleUpdateError(ctx context.Context, q postgres.Querier, paymentId int64) error {
	query := `SELECT status, type FROM payments WHERE payment_id = $1;`

	var status, paymentType string
	err := q.QueryRowContext(ctx, query, paymentId).Scan(&status, &paymentType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrPaymentNotFound
		}
		return err
	}

	if paymentType != string(entity.PaymentTypeCrypto) {
		return repo.ErrPaymentNotCrypto
	}

	if status == string(entity.PaymentStatusPaid) {
		return repo.ErrPaymentAlreadyPaid
	}
	if status == string(entity.PaymentStatusCancelled) {
		return repo.ErrPaymentCancelled
	}

	return fmt.Errorf("unexpected error: unexpected payment status: %s", status)
}
