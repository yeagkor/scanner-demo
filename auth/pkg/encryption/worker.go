package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

type Worker struct {
	keyGetter KeyGetter
	keyName   string
}

func NewWorker(keyGetter KeyGetter, keyName string) *Worker {
	return &Worker{
		keyGetter: keyGetter,
		keyName:   keyName,
	}
}

func (w *Worker) Encrypt(plaintext string) ([]byte, error) {
	const op = "ecryption.Encrypt"

	key, err := w.keyGetter.Get(w.keyName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	keyBytes, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)

	return ciphertext, nil
}

func (w *Worker) Decrypt(ciphertext []byte) ([]byte, error) {
	const op = "ecryption.Decrypt"

	key, err := w.keyGetter.Get(w.keyName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	keyBytes, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("%s: unexpected ciphertext len", op)
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return plaintext, nil
}
