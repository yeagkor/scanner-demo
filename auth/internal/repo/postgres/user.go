package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service/telegram"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(ctx context.Context, param *repo.CreateUserParam) (int64, error) {
	const op = "repo.postgres.user.Create"

	userId, err := r.create(ctx, r.db, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return userId, nil
}

func (r *UserRepository) CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateUserParam) (int64, error) {
	const op = "repo.postgres.user.CreateTx"

	userId, err := r.create(ctx, tx, param)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return userId, nil
}

func (r *UserRepository) GetByID(ctx context.Context, userId int64) (*entity.User, error) {
	const op = "repo.postgres.user.GetByID"

	query := `
		SELECT user_id, referrer_id, email, passhash,
		       telegram_linked, telegram_user_id, telegram_chat_id, telegram_username, telegram_linked_at,
		       totp_secret, totp_enabled, is_admin, created_at, updated_at
		FROM users WHERE user_id = $1`

	user, err := r.getById(ctx, r.db, query, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (r *UserRepository) GetByIDTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.User, error) {
	const op = "repo.postgres.user.GetByIDTx"

	query := `
		SELECT user_id, referrer_id, email, passhash,
		       telegram_linked, telegram_user_id, telegram_chat_id, telegram_username, telegram_linked_at,
		       totp_secret, totp_enabled, is_admin, created_at, updated_at
		FROM users WHERE user_id = $1 FOR UPDATE`

	user, err := r.getById(ctx, tx, query, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (r *UserRepository) GetByTelegramIDTx(ctx context.Context, tx *sql.Tx, telegramUserId int64) (*entity.User, error) {
	const op = "repo.postgres.user.GetByTelegramIDTx"

	query := `
		SELECT user_id, referrer_id, email, passhash,
		       telegram_linked, telegram_user_id, telegram_chat_id, telegram_username, telegram_linked_at,
		       totp_secret, totp_enabled, is_admin, created_at, updated_at
		FROM users WHERE telegram_user_id = $1 FOR UPDATE;`

	var user entity.User
	err := tx.QueryRowContext(ctx, query, telegramUserId).Scan(
		&user.UserId, &user.ReferrerId, &user.Email, &user.Passhash,
		&user.TelegramLinked, &user.TelegramUserId, &user.TelegramChatId, &user.TelegramUsername, &user.TelegramLinkedAt,
		&user.TotpSecret, &user.TotpEnabled, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	const op = "repo.postgres.user.GetByEmail"

	query := `
		SELECT user_id, referrer_id, email, passhash,
		       telegram_linked, telegram_user_id, telegram_chat_id, telegram_username, telegram_linked_at,
		       totp_secret, totp_enabled, is_admin, created_at, updated_at
		FROM users WHERE email = $1`

	var user entity.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.UserId, &user.ReferrerId, &user.Email, &user.Passhash,
		&user.TelegramLinked, &user.TelegramUserId, &user.TelegramChatId, &user.TelegramUsername, &user.TelegramLinkedAt,
		&user.TotpSecret, &user.TotpEnabled, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &user, nil
}

func (r *UserRepository) GetTelegramLinked(ctx context.Context) ([]*telegram.UserWithTelegramLink, error) {
	const op = "repo.postgres.user.GetTelegramLinked"

	query := `
		SELECT user_id, telegram_user_id, telegram_chat_id, telegram_username
		FROM users WHERE telegram_linked = true;`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var users []*telegram.UserWithTelegramLink
	for rows.Next() {
		var user telegram.UserWithTelegramLink
		err := rows.Scan(&user.UserId, &user.TelegramUserId, &user.TelegramChatId, &user.TelegramUsername)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return users, nil
}

func (r *UserRepository) GetReferrerIdByID(ctx context.Context, userId int64) (*int64, error) {
	const op = "repo.postgres.user.GetReferrerIdByID"

	query := `SELECT referrer_id FROM users WHERE user_id = $1`

	var referrerId *int64
	err := r.db.QueryRowContext(ctx, query, userId).Scan(&referrerId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, repo.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return referrerId, nil
}

func (r *UserRepository) GetUserReferralsCount(ctx context.Context, userId int64) (int32, error) {
	const op = "repo.postgres.user.GetUserReferralsCount"

	query := `SELECT COUNT(*) FROM users WHERE referrer_id = $1`

	var count int32
	err := r.db.QueryRowContext(ctx, query, userId).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (r *UserRepository) GetPasswordHash(ctx context.Context, userId int64) ([]byte, error) {
	const op = "repo.postgres.user.GetPasswordHash"

	passhash, err := r.getPasswordHash(ctx, r.db, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return passhash, nil
}

func (r *UserRepository) GetPasswordHashTx(ctx context.Context, tx *sql.Tx, userId int64) ([]byte, error) {
	const op = "repo.postgres.user.GetPasswordHashTx"

	passhash, err := r.getPasswordHash(ctx, tx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return passhash, nil
}

func (r *UserRepository) GetUsersCount(ctx context.Context) (int64, error) {
	const op = "repo.postgres.user.GetUsersCount"

	query := `SELECT COUNT(*) FROM users`

	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (r *UserRepository) IsAdmin(ctx context.Context, userId int64) (bool, error) {
	const op = "repo.postgres.user.IsAdmin"

	var isAdmin bool
	err := r.db.QueryRowContext(ctx,
		`SELECT is_admin FROM users WHERE user_id = $1`,
		userId).Scan(&isAdmin)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf("%s: %w", op, repo.ErrUserNotFound)
		}

		return false, fmt.Errorf("%s: %w", op, err)
	}

	return isAdmin, nil
}

func (r *UserRepository) IsEmailExists(ctx context.Context, email string) (bool, error) {
	const op = "repo.postgres.user.IsEmailExists"

	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`,
		email).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
}

func (r *UserRepository) Update(ctx context.Context, user *entity.User) error {
	const op = "repo.postgres.user.Update"

	if err := r.update(ctx, r.db, user); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) UpdateTx(ctx context.Context, tx *sql.Tx, user *entity.User) error {
	const op = "repo.postgres.user.UpdateTx"

	if err := r.update(ctx, tx, user); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userId int64, passwordHash []byte) error {
	const op = "repo.postgres.user.UpdatePassword"

	if err := r.updatePassword(ctx, r.db, userId, passwordHash); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) UpdatePasswordTx(ctx context.Context, tx *sql.Tx, userId int64, passwordHash []byte) error {
	const op = "repo.postgres.user.UpdatePasswordTx"

	if err := r.updatePassword(ctx, tx, userId, passwordHash); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) UpdateTelegramUsernames(ctx context.Context, users []*telegram.UserWithTelegramLink) error {
	const op = "repo.postgres.user.UpdateTelegramUsernames"

	query := `
		UPDATE users SET
		telegram_username = data.telegram_username, updated_at = now()
		FROM (VALUES %s) AS data(user_id, telegram_username)
		WHERE users.user_id = data.user_id AND users.telegram_linked = true;`

	valueStrings := make([]string, len(users))
	valueArgs := make([]interface{}, 0, len(users)*2)

	for i, user := range users {
		valueStrings[i] = fmt.Sprintf("($%d, $%d)", i*2+1, i*2+2)
		valueArgs = append(valueArgs, user.UserId, user.TelegramUsername)
	}

	fullQuery := fmt.Sprintf(query, strings.Join(valueStrings, ","))

	_, err := r.db.ExecContext(ctx, fullQuery, valueArgs...)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) EnableTotpTx(ctx context.Context, tx *sql.Tx, userId int64, totpSecret []byte) error {
	const op = "repo.postgres.user.EnableTotpTx"

	query := `
		UPDATE users SET
		totp_secret = $1, totp_enabled = true,
		updated_at = now()
		WHERE user_id = $2 AND NOT totp_enabled;`

	res, err := tx.ExecContext(ctx, query,
		totpSecret, userId)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, r.handleEnableTotpError(ctx, tx, userId))
	}

	return nil
}

func (r *UserRepository) DisableTotpTx(ctx context.Context, tx *sql.Tx, userId int64) error {
	const op = "repo.postgres.user.DisableTotpTx"

	query := `
		UPDATE users SET
		totp_secret = null, totp_enabled = false,
		updated_at = now()
		WHERE user_id = $1 AND totp_enabled;`

	res, err := tx.ExecContext(ctx, query, userId)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, r.handleDisableTotpError(ctx, tx, userId))
	}

	return nil
}

func (r *UserRepository) LinkTelegramTx(ctx context.Context, tx *sql.Tx, param *repo.LinkTelegramParam) error {
	const op = "repo.postgres.user.LinkTelegramTx"

	if param == nil {
		return fmt.Errorf("%s: param is nil", op)
	}

	query := `
		UPDATE users SET
		telegram_linked = true, telegram_user_id = $1, telegram_chat_id = $2, telegram_username = $3,
		telegram_linked_at = now(), updated_at = now()
		WHERE user_id = $4 AND NOT telegram_linked;`

	res, err := tx.ExecContext(ctx, query,
		param.TelegramUserId, param.TelegramChatId, param.TelegramUsername, param.UserId)

	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			if pgErr.Code == CodeUniqueViolation {
				switch pgErr.Constraint {
				case "uq_users_telegram_user_id":
					return fmt.Errorf("%s: %w", op, repo.ErrTelegramUserIdAlreadyExists)
				case "uq_users_telegram_chat_id":
					return fmt.Errorf("%s: %w", op, repo.ErrTelegramChatIdAlreadyExists)
				}
			}
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, r.handleLinkTelegramError(ctx, tx, param.UserId))
	}

	return nil
}

func (r *UserRepository) UnlinkTelegramByIdTx(ctx context.Context, tx *sql.Tx, userId int64) error {
	const op = "repo.postgres.user.UnlinkTelegramByIdTx"

	query := `
		UPDATE users SET
		telegram_linked = false, telegram_user_id = null, telegram_chat_id = null, telegram_username = null,
		telegram_linked_at = null, updated_at = now()
		WHERE user_id = $1 AND telegram_linked;`

	_, err := tx.ExecContext(ctx, query, userId)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) UnlinkTelegramByTelegramIdTx(ctx context.Context, tx *sql.Tx, telegramUserId int64) error {
	const op = "repo.postgres.user.UnlinkTelegramByTelegramIdTx"

	query := `
		UPDATE users SET
		telegram_linked = false, telegram_user_id = null, telegram_chat_id = null, telegram_username = null,
		telegram_linked_at = null, updated_at = now()
		WHERE telegram_user_id = $1 AND telegram_linked;`

	_, err := tx.ExecContext(ctx, query, telegramUserId)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) LockUserForOpsTx(ctx context.Context, tx *sql.Tx, userId int64) error {
	const op = "repo.postgres.user.LockUserForOpsTx"

	query := `SELECT user_id FROM users WHERE user_id = $1 FOR UPDATE;`

	var id int64
	if err := tx.QueryRowContext(ctx, query, userId).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, repo.ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *UserRepository) create(ctx context.Context, q Querier, param *repo.CreateUserParam) (int64, error) {
	if param == nil {
		return 0, errors.New("param is nil")
	}

	var userId int64
	err := q.QueryRowContext(ctx,
		`INSERT INTO users (referrer_id, email, passhash) VALUES ($1, $2, $3) RETURNING user_id`,
		param.ReferrerId, param.Email, param.PasswordHash).Scan(&userId)

	if err == nil {
		return userId, nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		if pgErr.Code == CodeForeignKeyViolation {
			if pgErr.Constraint == "fk_users_referrer" {
				return 0, repo.ErrReferrerNotFound
			}
		}
		if pgErr.Code == CodeUniqueViolation {
			if pgErr.Constraint == "uq_users_email" {
				return 0, repo.ErrEmailExists
			}
		}

	}

	return 0, err
}

func (r *UserRepository) getById(ctx context.Context, q Querier, query string, userId int64) (*entity.User, error) {
	var user entity.User
	err := q.QueryRowContext(ctx, query, userId).Scan(
		&user.UserId, &user.ReferrerId, &user.Email, &user.Passhash,
		&user.TelegramLinked, &user.TelegramUserId, &user.TelegramChatId, &user.TelegramUsername, &user.TelegramLinkedAt,
		&user.TotpSecret, &user.TotpEnabled, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) update(ctx context.Context, q Querier, user *entity.User) error {
	query := `
		UPDATE users SET
		email = $1, is_admin = $2,
		updated_at = now()
		WHERE user_id = $3`

	res, err := q.ExecContext(ctx, query,
		user.Email, user.IsAdmin,
		user.UserId)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrUserNotFound
	}

	return nil
}

func (r *UserRepository) updatePassword(ctx context.Context, q Querier, userId int64, passwordHash []byte) error {
	res, err := q.ExecContext(ctx,
		`UPDATE users SET passhash = $1, updated_at = now() WHERE user_id = $2`,
		passwordHash, userId)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repo.ErrUserNotFound
	}

	return nil
}

func (r *UserRepository) getPasswordHash(ctx context.Context, q Querier, userId int64) ([]byte, error) {
	var passwordHash []byte
	err := q.QueryRowContext(ctx,
		`SELECT passhash FROM users WHERE user_id = $1`,
		userId).Scan(&passwordHash)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repo.ErrUserNotFound
		}
		return nil, err
	}

	return passwordHash, nil
}

func (r *UserRepository) handleEnableTotpError(ctx context.Context, q Querier, userId int64) error {
	query := `SELECT totp_enabled FROM users WHERE user_id = $1`

	var enabled bool
	err := q.QueryRowContext(ctx, query, userId).Scan(&enabled)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrUserNotFound
		}
		return err
	}

	if enabled {
		return repo.ErrTotpAlreadyEnabled
	}

	return errors.New("unexpected enable totp error")
}

func (r *UserRepository) handleDisableTotpError(ctx context.Context, q Querier, userId int64) error {
	query := `SELECT totp_enabled FROM users WHERE user_id = $1`

	var enabled bool
	err := q.QueryRowContext(ctx, query, userId).Scan(&enabled)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrUserNotFound
		}
		return err
	}

	if !enabled {
		return repo.ErrTotpNotEnabled
	}

	return errors.New("unexpected enable totp error")
}

func (r *UserRepository) handleLinkTelegramError(ctx context.Context, q Querier, userId int64) error {
	query := `SELECT telegram_linked FROM users WHERE user_id = $1`

	var linked bool
	err := q.QueryRowContext(ctx, query, userId).Scan(&linked)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return repo.ErrUserNotFound
		}
		return err
	}

	if linked {
		return repo.ErrTelegramAlreadyLinked
	}

	return errors.New("unexpected link telegram error")
}
