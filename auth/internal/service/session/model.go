package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/yeagkor/scanner-demo/auth/internal/client"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/auth/pkg/jwt"
)

const (
	SetRevokedInterval = 10 * time.Minute
	DeleteOldInterval  = 10 * time.Minute

	RefreshTokenMaxAge = 14 * 24 * time.Hour
	SessionMaxAge      = 30 * 24 * time.Hour
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByID(ctx context.Context, userId int64) (*entity.User, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, userId int64) (*entity.User, error)
	LockUserForOpsTx(ctx context.Context, tx *sql.Tx, userId int64) error
}

type SessionRepository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateSessionParam) (int64, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, session int64) (*entity.Session, error)
	CountActiveByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64) (int, error)
	GetUserActiveSessions(ctx context.Context, userId int64) ([]ActiveSessionView, error)
	RevokeByIDTx(ctx context.Context, tx *sql.Tx, sessionId int64, reason entity.RevokedReason) error
	RevokeByUserIDTx(ctx context.Context, tx *sql.Tx, userId int64, reason entity.RevokedReason) ([]int64, error)
	RevokeByUserIdWithoutTx(ctx context.Context, tx *sql.Tx, userId, sessionId int64, reason entity.RevokedReason) ([]int64, error)
	RevokeOldestSessionsByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64, limit int, reason entity.RevokedReason) ([]int64, error)
	UpdateTx(ctx context.Context, tx *sql.Tx, session *entity.Session) error
	SetRevoked(ctx context.Context, sessionIds []int64) (int64, error)
	DeleteOldAndRevoked(ctx context.Context, maxAge time.Duration) (int64, error)
}

type TokenRepository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateRefreshTokenParam) (int64, error)
	GetById(ctx context.Context, tokenId int64) (*entity.RefreshToken, error)
	GetByIdTx(ctx context.Context, tx *sql.Tx, tokenId int64) (*entity.RefreshToken, error)
	RevokeByIdTx(ctx context.Context, tx *sql.Tx, tokenId int64, reason entity.RevokedReason) error
	RevokeBySessionIdTx(ctx context.Context, tx *sql.Tx, sessionId int64, reason entity.RevokedReason) error
	RevokeBySessionIdsTx(ctx context.Context, tx *sql.Tx, sessionIds []int64, reason entity.RevokedReason) error
	RevokeByUserIdTx(ctx context.Context, tx *sql.Tx, userId int64, reason entity.RevokedReason) error
	SetRevoked(ctx context.Context) ([]int64, error)
	DeleteOldAndRevoked(ctx context.Context, maxAge time.Duration) (int64, error)
}

type HashWorker interface {
	CompareHashAndPassword(hash []byte, password string) error
}

type TokenWorker interface {
	GenerateAccessToken(user *entity.User, tokenId, sessionId int64) (string, error)
	GenerateRefreshToken(user *entity.User, tokenId int64) (string, error)
	ParseAccessToken(token string) (*jwt.AccessClaims, error)
	ParseRefreshToken(token string) (*jwt.RefreshClaims, error)
}

type UserService interface {
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

type SubscriptionClient interface {
	GetUserActiveSubscriptionInfo(parent context.Context, userId int64) (*client.UserActiveSubscriptionInfo, error)
}

type LoginParam struct {
	ClientIp string
	Browser  string
	Os       string

	Email    string
	Password string
	TotpCode *string
}

type LoginResp struct {
	AccessToken       string
	RefreshToken      string
	RevokedSessionIds []int64
}

type RefreshTokensParam struct {
	ClientIp string
	Browser  string
	Os       string

	RefreshToken string
}

type RefreshTokensResp struct {
	AccessToken    string
	RefreshToken   string
	RevokedTokenId int64
}

type ActiveSessionView struct {
	SessionId int64
	UserId    int64
	CreatedIp string
	LastIp    string
	Browser   string
	Os        string
	CreatedAt time.Time
	UpdatedAt time.Time

	IsCurrent bool
}

func revokedReasonToError(reason entity.RevokedReason) error {
	switch reason {
	case entity.RevokedReasonExpired:
		return service.ErrTokenRevokedExpired
	case entity.RevokedReasonRefreshed:
		return service.ErrTokenRevokedRefreshed
	case entity.RevokedReasonLogout:
		return service.ErrTokenRevokedLogout
	case entity.RevokedReasonPasswordChanged:
		return service.ErrTokenRevokedPasswordChanged
	case entity.RevokedReasonSessionsLimit:
		return service.ErrTokenRevokedSessionsLimit
	case entity.RevokedReasonRevokedByUser:
		return service.ErrTokenRevokedByUser
	case entity.RevokedReasonRevokedByAdmin:
		return service.ErrTokenRevokedByAdmin
	}

	return service.ErrTokenRevoked
}

func toMap(msg json.RawMessage) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(msg, &m); err != nil {
		return nil, err
	}

	return m, nil
}

func checkToken(token *entity.RefreshToken) error {
	if time.Now().UTC().After(token.ExpiresAt) {
		return service.ErrTokenExpired
	}

	if token.RevokedAt != nil {
		if token.RevokedReason != nil {
			return revokedReasonToError(*token.RevokedReason)
		}
		return service.ErrTokenRevoked
	}

	return nil
}
