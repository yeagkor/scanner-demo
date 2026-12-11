package hash

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type BcryptHashWorker struct {
	hashCost int
}

func NewBcryptHashWorker(hashCost int) *BcryptHashWorker {
	return &BcryptHashWorker{
		hashCost,
	}
}

func (w *BcryptHashWorker) MakeHash(password string) ([]byte, error) {
	const op = "hash.bcrypt.MakeHash"

	passHash, err := bcrypt.GenerateFromPassword([]byte(password), w.hashCost)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return passHash, nil

}

func (w *BcryptHashWorker) CompareHashAndPassword(hash []byte, password string) error {
	const op = "hash.bcrypt.CompareHashAndPassword"

	err := bcrypt.CompareHashAndPassword(hash, []byte(password))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
