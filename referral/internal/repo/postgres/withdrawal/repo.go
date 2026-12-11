package withdrawal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/referral/internal/entity"
	"github.com/yeagkor/scanner-demo/referral/internal/repo"
	"github.com/yeagkor/scanner-demo/referral/internal/repo/postgres"
	withdrawalservice "github.com/yeagkor/scanner-demo/referral/internal/service/withdrawal"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateCrypto(ctx context.Context, param *repo.CreateCryptoWithdrawalParam) (int64, error) {
	const op = "repo.postgres.withdrawal.CreateCrypto"

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	withdrawalId, err := r.createBase(ctx, tx, &repo.CreateWithdrawalParam{
		ReferrerId: param.ReferrerId,
		Method:     entity.WithdrawalMethodCrypto,
		AmountUSD:  param.AmountUSD,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := r.createCrypto(ctx, tx, withdrawalId, param); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawalId, nil
}

func (r *Repository) CreateCryptoTx(ctx context.Context, tx *sql.Tx, param *repo.CreateCryptoWithdrawalParam) (int64, error) {
	const op = "repo.postgres.withdrawal.CreateCryptoTx"

	withdrawalId, err := r.createBase(ctx, tx, &repo.CreateWithdrawalParam{
		ReferrerId: param.ReferrerId,
		Method:     entity.WithdrawalMethodCrypto,
		AmountUSD:  param.AmountUSD,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := r.createCrypto(ctx, tx, withdrawalId, param); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawalId, nil
}

func (r *Repository) Get(ctx context.Context, withdrawalId int64) (*entity.Withdrawal, error) {
	const op = "repo.postgres.withdrawal.Get"

	query := `
		SELECT withdrawal_id, referrer_id, processed_by, amount_usd,
		status, method, created_at, updated_at,
		completed_at, cancelled_at, cancellation_reason
		FROM referral_withdrawals WHERE withdrawal_id = $1`

	withdrawal, err := r.get(ctx, r.db, query, withdrawalId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawal, nil
}

func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, withdrawalId int64) (*entity.Withdrawal, error) {
	const op = "repo.postgres.withdrawal.GetTx"

	query := `
		SELECT withdrawal_id, referrer_id, processed_by, amount_usd,
		status, method, created_at, updated_at,
		completed_at, cancelled_at, cancellation_reason
		FROM referral_withdrawals WHERE withdrawal_id = $1
		FOR UPDATE`

	withdrawal, err := r.get(ctx, tx, query, withdrawalId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawal, nil
}

func (r *Repository) GetCrypto(ctx context.Context, withdrawalId int64) (*entity.CryptoWithdrawal, error) {
	const op = "repo.postgres.withdrawal.GetCrypto"

	query := `
		SELECT withdrawal_id, crypto_currency, crypto_network, to_address,
		amount_crypto, fee_crypto
		FROM referral_crypto_withdrawals
		WHERE withdrawal_id = $1`

	withdrawal, err := r.getCrypto(ctx, r.db, query, withdrawalId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawal, nil
}

func (r *Repository) GetCryptoTx(ctx context.Context, tx *sql.Tx, withdrawalId int64) (*entity.CryptoWithdrawal, error) {
	const op = "repo.postgres.withdrawal.GetCryptoTx"

	query := `
		SELECT withdrawal_id, crypto_currency, crypto_network, to_address,
		amount_crypto, fee_crypto
		FROM referral_crypto_withdrawals
		WHERE withdrawal_id = $1 FOR UPDATE`

	withdrawal, err := r.getCrypto(ctx, tx, query, withdrawalId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return withdrawal, nil
}

func (r *Repository) ListUserWithdrawalsUser(ctx context.Context, userId int64, limit, offset int) ([]withdrawalservice.WithdrawalUserView, int32, error) {
	const op = "repo.postgres.withdrawal.ListUserWithdrawalsUser"

	query := `
		SELECT w.withdrawal_id, w.amount_usd, w.status, w.method,
		w.created_at, w.completed_at, w.cancelled_at, w.cancellation_reason,
		cw.crypto_currency, cw.crypto_network, cw.to_address,
		cw.amount_crypto, cw.fee_crypto, COUNT(*) OVER () AS total
		FROM referral_withdrawals w
		LEFT JOIN referral_crypto_withdrawals cw ON cw.withdrawal_id = w.withdrawal_id AND w.method = 'crypto'
		WHERE w.referrer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		withdrawals []withdrawalservice.WithdrawalUserView
		total       int32
	)

	for rows.Next() {
		var w withdrawalservice.WithdrawalUserView
		var cw tempCryptoWithdrawalUser

		err := rows.Scan(&w.WithdrawalId, &w.AmountUSD, &w.Status, &w.Method,
			&w.CreatedAt, &w.CompletedAt, &w.CancelledAt, &w.CancellationReason,
			&cw.CryptoCurrency, &cw.CryptoNetwork, &cw.ToAddress,
			&cw.AmountCrypto, &cw.FeeCrypto, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		if w.Method == entity.WithdrawalMethodCrypto {
			if !isValidCryptoWithdrawalUser(cw) {
				continue
			}
			w.Crypto = &withdrawalservice.CryptoWithdrawalUserView{
				CryptoCurrency: *cw.CryptoCurrency,
				CryptoNetwork:  *cw.CryptoNetwork,
				ToAddress:      *cw.ToAddress,
				AmountCrypto:   cw.AmountCrypto,
				FeeCrypto:      cw.FeeCrypto,
			}
		}

		withdrawals = append(withdrawals, w)
	}

	return withdrawals, total, nil
}

func (r *Repository) ListUserWithdrawalsAdmin(ctx context.Context, userId int64, limit, offset int) ([]withdrawalservice.WithdrawalAdminView, int32, error) {
	const op = "repo.postgres.withdrawal.ListUserWithdrawalsAdmin"

	query := `
		SELECT w.withdrawal_id, w.referrer_id, w.processed_by,
		w.amount_usd, w.status, w.method, w.created_at, w.updated_at,
		w.completed_at, w.cancelled_at, w.cancellation_reason,
		cw.crypto_currency, cw.crypto_network, cw.to_address,
		cw.amount_crypto, cw.fee_crypto, COUNT(*) OVER () AS total
		FROM referral_withdrawals w
		LEFT JOIN referral_crypto_withdrawals cw ON cw.withdrawal_id = w.withdrawal_id AND w.method = 'crypto'
		WHERE w.referrer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		withdrawals []withdrawalservice.WithdrawalAdminView
		total       int32
	)

	for rows.Next() {
		var w withdrawalservice.WithdrawalAdminView
		var cw tempCryptoWithdrawalAdmin

		err := rows.Scan(&w.WithdrawalId, &w.ReferrerId, &w.ProcessedBy,
			&w.AmountUSD, &w.Status, &w.Method, &w.CreatedAt, &w.UpdatedAt,
			&w.CompletedAt, &w.CancelledAt, &w.CancellationReason,
			&cw.CryptoCurrency, &cw.CryptoNetwork, &cw.ToAddress,
			&cw.AmountCrypto, &cw.FeeCrypto, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		if w.Method == entity.WithdrawalMethodCrypto {
			if !isValidCryptoWithdrawalAdmin(cw) {
				continue
			}
			w.Crypto = &withdrawalservice.CryptoWithdrawalAdminView{
				CryptoCurrency: *cw.CryptoCurrency,
				CryptoNetwork:  *cw.CryptoNetwork,
				ToAddress:      *cw.ToAddress,
				AmountCrypto:   cw.AmountCrypto,
				FeeCrypto:      cw.FeeCrypto,
			}
		}

		withdrawals = append(withdrawals, w)
	}

	return withdrawals, total, nil
}

func (r *Repository) ListCreatedWithdrawals(ctx context.Context, limit, offset int) ([]withdrawalservice.WithdrawalAdminView, int32, error) {
	const op = "repo.postgres.withdrawal.ListCreatedWithdrawals"

	query := `
		SELECT w.withdrawal_id, w.referrer_id, w.processed_by,
		w.amount_usd, w.status, w.method, w.created_at, w.updated_at,
		w.completed_at, w.cancelled_at, w.cancellation_reason,
		cw.crypto_currency, cw.crypto_network, cw.to_address,
		cw.amount_crypto, cw.fee_crypto, COUNT(*) OVER () AS total
		FROM referral_withdrawals w
		LEFT JOIN referral_crypto_withdrawals cw ON cw.withdrawal_id = w.withdrawal_id AND w.method = 'crypto'
		WHERE w.status IN ('created', 'processing')
		ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var (
		withdrawals []withdrawalservice.WithdrawalAdminView
		total       int32
	)

	for rows.Next() {
		var w withdrawalservice.WithdrawalAdminView
		var cw tempCryptoWithdrawalAdmin

		err := rows.Scan(&w.WithdrawalId, &w.ReferrerId, &w.ProcessedBy,
			&w.AmountUSD, &w.Status, &w.Method, &w.CreatedAt, &w.UpdatedAt,
			&w.CompletedAt, &w.CancelledAt, &w.CancellationReason,
			&cw.CryptoCurrency, &cw.CryptoNetwork, &cw.ToAddress,
			&cw.AmountCrypto, &cw.FeeCrypto, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}

		if w.Method == entity.WithdrawalMethodCrypto {
			if !isValidCryptoWithdrawalAdmin(cw) {
				continue
			}
			w.Crypto = &withdrawalservice.CryptoWithdrawalAdminView{
				CryptoCurrency: *cw.CryptoCurrency,
				CryptoNetwork:  *cw.CryptoNetwork,
				ToAddress:      *cw.ToAddress,
				AmountCrypto:   cw.AmountCrypto,
				FeeCrypto:      cw.FeeCrypto,
			}
		}

		withdrawals = append(withdrawals, w)
	}

	return withdrawals, total, nil
}

func (r *Repository) Update(ctx context.Context, withdrawal *entity.Withdrawal) error {
	const op = "repo.postgres.withdrawal.Update"

	if err := r.update(ctx, r.db, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, withdrawal *entity.Withdrawal) error {
	const op = "repo.postgres.withdrawal.UpdateTx"

	if err := r.update(ctx, tx, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateCrypto(ctx context.Context, withdrawal *entity.CryptoWithdrawal) error {
	const op = "repo.postgres.withdrawal.UpdateCrypto"

	if err := r.updateCrypto(ctx, r.db, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) UpdateCryptoTx(ctx context.Context, tx *sql.Tx, withdrawal *entity.CryptoWithdrawal) error {
	const op = "repo.postgres.withdrawal.UpdateCryptoTx"

	if err := r.updateCrypto(ctx, tx, withdrawal); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) createBase(ctx context.Context, q postgres.Querier, param *repo.CreateWithdrawalParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	query := `
		INSERT INTO referral_withdrawals (referrer_id, status, method, amount_usd)
		VALUES ($1, $2, $3, $4) RETURNING withdrawal_id;`

	var withdrawalID int64
	err := q.QueryRowContext(ctx, query, param.ReferrerId, entity.WithdrawalStatusCreated, param.Method, param.AmountUSD).
		Scan(&withdrawalID)
	if err == nil {
		return withdrawalID, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			if pgErr.Constraint == "fk_referral_withdrawals_referrer" {
				return 0, repo.ErrReferrerNotFound
			}
		} else if pgErr.Code == postgres.CodeUniqueViolation {
			if pgErr.Constraint == "idx_unique_active_withdrawal_per_user" {
				return 0, repo.ErrUserHasActiveWithdrawal
			}
		}
	}

	return 0, err
}

func (r *Repository) createCrypto(ctx context.Context, q postgres.Querier, withdrawalId int64, param *repo.CreateCryptoWithdrawalParam) error {
	if param == nil {
		return errors.New("param is nil")
	}

	query := `
		INSERT INTO referral_crypto_withdrawals (withdrawal_id, crypto_currency, crypto_network, to_address)
		VALUES ($1, $2, $3, $4)`

	_, err := q.ExecContext(ctx, query, withdrawalId, param.CryptoCurrency, param.CryptoNetwork, param.ToAddress)
	if err == nil {
		return nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == postgres.CodeForeignKeyViolation {
			if pgErr.Constraint == "fk_referral_crypto_withdrawal" {
				return repo.ErrWithdrawalNotFound
			}
		}
	}

	return err
}

func (r *Repository) get(ctx context.Context, q postgres.Querier, query string, withdrawalId int64) (*entity.Withdrawal, error) {
	var withdrawal entity.Withdrawal

	err := q.QueryRowContext(ctx, query, withdrawalId).Scan(
		&withdrawal.WithdrawalId, &withdrawal.ReferrerId, &withdrawal.ProcessedBy, &withdrawal.AmountUSD,
		&withdrawal.Status, &withdrawal.Method, &withdrawal.CreatedAt, &withdrawal.UpdatedAt,
		&withdrawal.CompletedAt, &withdrawal.CancelledAt, &withdrawal.CancellationReason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrWithdrawalNotFound
		}
		return nil, err
	}

	return &withdrawal, nil
}

func (r *Repository) getCrypto(ctx context.Context, q postgres.Querier, query string, withdrawalId int64) (*entity.CryptoWithdrawal, error) {
	var withdrawal entity.CryptoWithdrawal
	err := q.QueryRowContext(ctx, query, withdrawalId).Scan(
		&withdrawal.WithdrawalId, &withdrawal.CryptoCurrency, &withdrawal.CryptoNetwork, &withdrawal.ToAddress,
		&withdrawal.AmountCrypto, &withdrawal.FeeCrypto)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrWithdrawalNotFound
		}
		return nil, err
	}

	return &withdrawal, nil
}

func (r *Repository) update(ctx context.Context, q postgres.Querier, withdrawal *entity.Withdrawal) error {
	query := `
		UPDATE referral_withdrawals SET
		processed_by = $1, status = $2, updated_at = now(),
		completed_at = $3, cancelled_at = $4, cancellation_reason = $5
		WHERE withdrawal_id = $6 AND status NOT IN ('completed', 'cancelled')`

	res, err := q.ExecContext(ctx, query, withdrawal.ProcessedBy, withdrawal.Status,
		withdrawal.CompletedAt, withdrawal.CancelledAt, withdrawal.CancellationReason,
		withdrawal.WithdrawalId)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == postgres.CodeForeignKeyViolation {
				if pgErr.Constraint == "fk_referral_withdrawals_processed" {
					return repo.ErrUserNotFound
				}
			}
		}
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return r.handleUpdateError(ctx, q, withdrawal.WithdrawalId)
	}

	return nil
}

func (r *Repository) updateCrypto(ctx context.Context, q postgres.Querier, withdrawal *entity.CryptoWithdrawal) error {
	query := `
		UPDATE referral_crypto_withdrawals SET
		amount_crypto = $1, fee_crypto = $2
		WHERE withdrawal_id = $3`

	res, err := q.ExecContext(ctx, query, withdrawal.AmountCrypto, withdrawal.FeeCrypto, withdrawal.WithdrawalId)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrWithdrawalNotFound
	}

	return nil
}

func (r *Repository) handleUpdateError(ctx context.Context, q postgres.Querier, withdrawalId int64) error {
	query := `SELECT status FROM referral_withdrawals WHERE withdrawal_id = $1`

	var status entity.WithdrawalStatus
	err := q.QueryRowContext(ctx, query, withdrawalId).Scan(&status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrWithdrawalNotFound
		}
		return err
	}

	if status == entity.WithdrawalStatusCompleted {
		return repo.ErrWithdrawalCompleted
	}
	if status == entity.WithdrawalStatusCancelled {
		return repo.ErrWithdrawalCancelled
	}

	return fmt.Errorf("unexpected update error")
}
