package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
)

type TokenWorker struct {
	keyGetter KeyGetter
	cfg       Config
}

func NewTokenWorker(keyGetter KeyGetter, cfg Config) *TokenWorker {
	return &TokenWorker{
		keyGetter: keyGetter,
		cfg:       cfg,
	}
}

func (w *TokenWorker) GenerateAccessToken(user *entity.User, tokenId, sessionId int64) (string, error) {
	const op = "jwt.GenerateAccessToken"

	claims := AccessClaims{
		TokenId:   tokenId,
		SessionId: sessionId,
		UserId:    user.UserId,
		Email:     user.Email,
		IsAdmin:   user.IsAdmin,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().UTC().Add(w.cfg.AccessTokenTTL).Unix(),
		},
	}

	token, err := w.generateToken(w.cfg.AccessKeyName, claims)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return token, nil
}

func (w *TokenWorker) GenerateRefreshToken(user *entity.User, tokenId int64) (string, error) {
	const op = "jwt.GenerateRefreshToken"

	claims := RefreshClaims{
		TokenId: tokenId,
		UserId:  user.UserId,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().UTC().Add(w.cfg.RefreshTokenTTL).Unix(),
		},
	}

	token, err := w.generateToken(w.cfg.RefreshKeyName, claims)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return token, nil
}

func (w *TokenWorker) ParseAccessToken(tokenStr string) (*AccessClaims, error) {
	const op = "jwt.ParseAccessToken"

	secretKey, err := w.keyGetter.Get(w.cfg.AccessKeyName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	claims := &AccessClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: unexpected signing method: %v", ErrInvalidToken, token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		err = parseJwtError(err)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("%s: %w", op, ErrInvalidToken)
	}

	return claims, nil
}

func (w *TokenWorker) ParseRefreshToken(tokenStr string) (*RefreshClaims, error) {
	const op = "jwt.ParseRefreshToken"

	secretKey, err := w.keyGetter.Get(w.cfg.RefreshKeyName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	claims := &RefreshClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: unexpected signing method: %v", ErrInvalidToken, token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		err = parseJwtError(err)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("%s: %w", op, ErrInvalidToken)
	}

	return claims, nil
}

func (w *TokenWorker) generateToken(envName string, claims jwt.Claims) (string, error) {
	secretKey, err := w.keyGetter.Get(envName)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func parseJwtError(err error) error {
	var ve *jwt.ValidationError
	if errors.As(err, &ve) {
		if ve.Errors&jwt.ValidationErrorExpired != 0 {
			return ErrTokenExpired
		}
	}
	return ErrInvalidToken
}
