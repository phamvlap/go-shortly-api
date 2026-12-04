package random

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	charset       = "abcdefghijklmnopqrstuvwxyz0123456789"
	base62Charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

func GenerateRandomString(prefix string, length int) (string, error) {
	bytes := make([]byte, length)
	charsetLength := big.NewInt(int64(len(charset)))

	for i := range length {
		idx, err := rand.Int(rand.Reader, charsetLength)

		if err != nil {
			return "", fmt.Errorf("failed to generate random index: %w", err)
		}

		bytes[i] = charset[idx.Int64()]
	}

	return prefix + string(bytes), nil
}

func GenerateRandomBase62String(length int) (string, error) {
	bytes := make([]byte, length)
	charsetLength := big.NewInt(int64(len(base62Charset)))

	for i := range length {
		idx, err := rand.Int(rand.Reader, charsetLength)

		if err != nil {
			return "", fmt.Errorf("failed to generate random index: %w", err)
		}

		bytes[i] = base62Charset[idx.Int64()]
	}

	return string(bytes), nil
}
