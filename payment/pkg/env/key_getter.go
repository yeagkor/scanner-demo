package env

import (
	"fmt"
	"os"
)

type KeyGetter struct {
}

func NewKeyGetter() *KeyGetter {
	return &KeyGetter{}
}

func (g *KeyGetter) Get(envName string) (string, error) {
	const op = "env.KeyGetter.Get"

	secret := os.Getenv(envName)
	if secret == "" {
		return "", fmt.Errorf("%s: secret key is not set in environment variables", op)
	}
	return secret, nil
}
