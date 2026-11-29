package verification_code

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
)

type Purpose string

const (
	PurposeEmailVerification Purpose = "email_verification"
	PurposePasswordReset     Purpose = "password_reset"
)

type VerificationCode struct {
	ID        uuid.UUID  `json:"id"`
	CodeHash  string     `json:"code_hash"`
	Purpose   Purpose    `json:"purpose"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	UserID    uuid.UUID  `json:"user_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (vc *VerificationCode) IsUsed() bool {
	return vc.UsedAt != nil
}

func (vc *VerificationCode) IsExpired() bool {
	return time.Now().UTC().After(vc.ExpiresAt)
}

// Verify checks whether code matches the stored HMAC hash using constant-time comparison.
func (vc *VerificationCode) Verify(secret []byte, code string) bool {
	expectedHash := hashCode(secret, vc.UserID, vc.Purpose, code)
	return subtle.ConstantTimeCompare([]byte(expectedHash), []byte(vc.CodeHash)) == 1
}

func generateCode() (string, error) {
	num, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", num), nil
}

func hashCode(secret []byte, userID uuid.UUID, purpose Purpose, code string) string {
	mac := hmac.New(sha256.New, secret)
	source := fmt.Sprintf("%s:%s:%s", userID.String(), purpose, code)
	mac.Write([]byte(source))
	return hex.EncodeToString(mac.Sum(nil))
}

func NewVerificationCode(secret []byte, userID uuid.UUID, purpose Purpose, expiresIn time.Duration) (*VerificationCode, string, error) {
	code, err := generateCode()
	if err != nil {
		return nil, "", err
	}

	id, err := uuid.NewV7()

	if err != nil {
		return nil, "", err
	}

	codeHash := hashCode(secret, userID, purpose, code)
	now := time.Now().UTC()
	expiresAt := now.Add(expiresIn)

	return &VerificationCode{
		ID:        id,
		CodeHash:  codeHash,
		Purpose:   purpose,
		ExpiresAt: expiresAt,
		UsedAt:    nil,
		UserID:    userID,
		CreatedAt: now,
		UpdatedAt: now,
	}, code, nil
}
