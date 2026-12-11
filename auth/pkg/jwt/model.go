package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token expired")
)

type KeyGetter interface {
	Get(envName string) (string, error)
}

type Config struct {
	AccessKeyName   string
	RefreshKeyName  string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type AccessClaims struct {
	TokenId   int64  `json:"token_id"`
	SessionId int64  `json:"session_id"`
	UserId    int64  `json:"user_id"`
	Email     string `json:"email"`
	IsAdmin   bool   `json:"is_admin"`
	jwt.StandardClaims
}

type RefreshClaims struct {
	TokenId int64 `json:"token_id"`
	UserId  int64 `json:"user_id"`
	jwt.StandardClaims
}
