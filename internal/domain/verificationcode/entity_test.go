package verificationcode

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewVerificationCode_AndVerify(t *testing.T) {
	secret := []byte("test-hmac-secret-key")
	userID := uuid.New()

	vc, plainCode, err := NewVerificationCode(secret, userID, PurposeEmailVerification, 15*time.Minute)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vc.ID == uuid.Nil || vc.ID.Version() != 7 {
		t.Fatalf("expected UUIDv7 ID, got %v", vc.ID)
	}
	if len(plainCode) != 6 {
		t.Fatalf("expected 6-digit code, got %q", plainCode)
	}
	for _, r := range plainCode {
		if r < '0' || r > '9' {
			t.Fatalf("expected numeric code, got %q", plainCode)
		}
	}
	if len(vc.CodeHash) != 64 || vc.CodeHash == plainCode {
		t.Fatalf("expected 64-char hex HMAC hash, got %q", vc.CodeHash)
	}
	if vc.UserID != userID || vc.Purpose != PurposeEmailVerification {
		t.Fatalf("unexpected fields: user=%v purpose=%q", vc.UserID, vc.Purpose)
	}
	if vc.UsedAt != nil || vc.IsUsed() {
		t.Fatal("expected new code not to be used")
	}
	if !vc.ExpiresAt.Equal(vc.CreatedAt.Add(15 * time.Minute)) {
		t.Fatalf("expected ExpiresAt=%v, got %v", vc.CreatedAt.Add(15*time.Minute), vc.ExpiresAt)
	}
	if vc.IsExpired() {
		t.Fatal("expected new code with +15m TTL not to be expired")
	}

	if !vc.Verify(secret, plainCode) {
		t.Fatal("expected Verify to succeed with matching secret and code")
	}
	if vc.Verify(secret, "000000") && plainCode != "000000" {
		t.Fatal("expected Verify to fail with wrong code")
	}
	if vc.Verify(secret, "") {
		t.Fatal("expected Verify to fail with empty code")
	}
	if vc.Verify([]byte("wrong-secret"), plainCode) {
		t.Fatal("expected Verify to fail with wrong secret")
	}

	alteredUser := *vc
	alteredUser.UserID = uuid.New()
	if alteredUser.Verify(secret, plainCode) {
		t.Fatal("expected Verify to fail when UserID differs")
	}

	alteredPurpose := *vc
	alteredPurpose.Purpose = PurposePasswordReset
	if alteredPurpose.Verify(secret, plainCode) {
		t.Fatal("expected Verify to fail when Purpose differs")
	}

	tamperedHash := *vc
	tamperedHash.CodeHash = vc.CodeHash[:32]
	if tamperedHash.Verify(secret, plainCode) {
		t.Fatal("expected Verify to fail with truncated hash")
	}
}

func TestVerificationCode_IsUsedAndIsExpired(t *testing.T) {
	now := time.Now().UTC()
	vc := &VerificationCode{
		ExpiresAt: now.Add(-time.Second),
	}
	if !vc.IsExpired() {
		t.Fatal("expected expired code when ExpiresAt is in the past")
	}
	if vc.IsUsed() {
		t.Fatal("expected IsUsed=false when UsedAt is nil")
	}
	vc.UsedAt = &now
	if !vc.IsUsed() {
		t.Fatal("expected IsUsed=true when UsedAt is set")
	}
}

func TestNewOpaqueVerificationCode(t *testing.T) {
	userID := uuid.New()
	hash := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	vc, err := NewOpaqueVerificationCode(userID, PurposePasswordResetToken, hash, 15*time.Minute)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vc.ID == uuid.Nil || vc.ID.Version() != 7 {
		t.Fatalf("expected UUIDv7 ID, got %v", vc.ID)
	}
	if vc.UserID != userID || vc.Purpose != PurposePasswordResetToken || vc.CodeHash != hash {
		t.Fatalf("unexpected opaque code fields: %+v", vc)
	}
	if vc.IsUsed() || vc.IsExpired() {
		t.Fatalf("expected active unused opaque code: %+v", vc)
	}
}
