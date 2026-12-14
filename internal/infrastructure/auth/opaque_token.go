package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"github.com/phamvlap/shortly-api/internal/application/ports"
)

const (
	OpaqueTokenLength = 32
)

type OpaqueTokenGenerator struct{}

var _ ports.OpaqueTokenGenerator = (*OpaqueTokenGenerator)(nil)

func NewOpaqueTokenGenerator() *OpaqueTokenGenerator {
	return &OpaqueTokenGenerator{}
}

func (g *OpaqueTokenGenerator) Generate() (raw string, hash []byte, err error) {
	b := make([]byte, OpaqueTokenLength)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.URLEncoding.EncodeToString(b)
	return raw, g.Hash(raw), nil
}

func (g *OpaqueTokenGenerator) Hash(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}
