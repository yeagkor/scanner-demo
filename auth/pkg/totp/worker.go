package totp

import (
	"encoding/base32"
	"fmt"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

type Worker struct {
}

func NewWorker() *Worker {
	return &Worker{}
}

func (w *Worker) GenerateSecret(issuer, email string) (string, string, error) {
	const op = "totp.GenerateSecret"

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: email,
		Period:      PeriodSeconds,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", op, err)
	}

	return key.Secret(), key.URL(), nil
}

func (w *Worker) GenerateURLFromSecret(issuer, email string, secret string) (string, error) {
	const op = "totp.GenerateURLFromSecret"

	secretBytes, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return "", err
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: email,
		Secret:      secretBytes,
		Period:      PeriodSeconds,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return key.URL(), nil
}

func (w *Worker) ValidateCode(code, secret string) error {
	const op = "totp.ValidateCode"

	valid, err := totp.ValidateCustom(code, secret, time.Now().UTC(), totp.ValidateOpts{
		Period:    PeriodSeconds,
		Skew:      SkewSeconds,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if !valid {
		return fmt.Errorf("%s: %w", op, ErrInvalidCode)
	}

	return nil
}
