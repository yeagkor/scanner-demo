package env

import (
	"fmt"
	"os"
)

type SecretKeyGetter struct {
}

func NewKeyGetter() *SecretKeyGetter {
	return &SecretKeyGetter{}
}

func (g *SecretKeyGetter) Get(envName string) (string, error) {
	const op = "env.SecretKeyGetter.Get"

	secret := os.Getenv(envName)
	if secret == "" {
		return "", fmt.Errorf("%s: secret key is not set in environment variables", op)
	}
	return secret, nil
}
