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

func GenerateFromCharset(charset string, length int) (string, error) {
	if length < 0 {
		return "", fmt.Errorf("invalid length: %d", length)
	}
	if length == 0 {
		return "", nil
	}
	if len(charset) == 0 {
		return "", fmt.Errorf("charset must not be empty")
	}

	bytes := make([]byte, length)
	charsetLength := big.NewInt(int64(len(charset)))

	for i := range length {
		idx, err := rand.Int(rand.Reader, charsetLength)

		if err != nil {
			return "", fmt.Errorf("failed to generate random index: %w", err)
		}

		bytes[i] = charset[idx.Int64()]
	}

	return string(bytes), nil
}

func GenerateRandomString(prefix string, length int) (string, error) {
	suffix, err := GenerateFromCharset(charset, length)
	if err != nil {
		return "", err
	}

	return prefix + suffix, nil
}

func GenerateRandomBase62String(length int) (string, error) {
	return GenerateFromCharset(base62Charset, length)
}
