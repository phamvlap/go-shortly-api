package auth

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

func TestVerifyResetCodeUseCase_Execute(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("verifies OTP, consumes it, and issues opaque reset token", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		otpEntity, plainCode, err := verificationcode.NewVerificationCode(secret, u.ID, verificationcode.PurposePasswordReset, 10*time.Minute)
		if err != nil {
			t.Fatalf("NewVerificationCode failed: %v", err)
		}

		tx := &fakeTxManager{}
		vcRepo := &fakeVerificationCodeRepo{saved: otpEntity}
		tokenGen := &fakeOpaqueTokenGenerator{raw: "opaque-reset-token", hash: []byte{0xde, 0xad, 0xbe, 0xef}}

		uc := NewVerifyResetCodeUseCase(tx, &fakeUserRepo{user: u}, vcRepo, tokenGen, secret)
		gotToken, gotExp, err := uc.Execute(context.Background(), VerifyResetCodeInput{
			Email: "alice@example.com",
			Token: plainCode,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotToken != "opaque-reset-token" || gotExp.IsZero() {
			t.Fatalf("unexpected result: token=%q exp=%v", gotToken, gotExp)
		}
		if tx.committed != 1 || !vcRepo.markAsUsedCalled || !vcRepo.invalidated {
			t.Fatalf("expected commit, OTP marked used, and prior reset tokens invalidated")
		}
		if vcRepo.saved.Purpose != verificationcode.PurposePasswordResetToken || vcRepo.saved.CodeHash != hex.EncodeToString([]byte{0xde, 0xad, 0xbe, 0xef}) {
			t.Fatalf("unexpected saved reset token record: %+v", vcRepo.saved)
		}
	})

	t.Run("returns ErrInvalidCode for wrong OTP even if code is expired", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		otpEntity, _, _ := verificationcode.NewVerificationCode(secret, u.ID, verificationcode.PurposePasswordReset, -time.Minute)

		uc := NewVerifyResetCodeUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{saved: otpEntity}, &fakeOpaqueTokenGenerator{}, secret)
		_, _, err := uc.Execute(context.Background(), VerifyResetCodeInput{
			Email: "alice@example.com",
			Token: "000000",
		})
		if !errors.Is(err, verificationcode.ErrInvalidCode) {
			t.Fatalf("expected ErrInvalidCode, got %v", err)
		}
	})

	t.Run("returns ErrExpiredOrUsed for matching expired OTP", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		otpEntity, plainCode, _ := verificationcode.NewVerificationCode(secret, u.ID, verificationcode.PurposePasswordReset, -time.Minute)

		uc := NewVerifyResetCodeUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{saved: otpEntity}, &fakeOpaqueTokenGenerator{}, secret)
		_, _, err := uc.Execute(context.Background(), VerifyResetCodeInput{
			Email: "alice@example.com",
			Token: plainCode,
		})
		if !errors.Is(err, verificationcode.ErrExpiredOrUsed) {
			t.Fatalf("expected ErrExpiredOrUsed, got %v", err)
		}
	})
}
