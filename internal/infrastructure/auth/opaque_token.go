package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const (
	OpaqueTokenLength = 32
)

func HashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func GenerateOpaqueToken() (raw string, hash []byte, err error) {
	b := make([]byte, OpaqueTokenLength)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.URLEncoding.EncodeToString(b)
	return raw, HashToken(raw), nil
}
