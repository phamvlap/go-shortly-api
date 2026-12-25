package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

func TestResetPasswordUseCase_Execute(t *testing.T) {
	t.Run("updates password, consumes reset token, and revokes all refresh tokens", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		resetRecord, _ := verificationcode.NewOpaqueVerificationCode(u.ID, verificationcode.PurposePasswordResetToken, "hash", 15*time.Minute)

		tx := &fakeTxManager{}
		userRepo := &fakeUserRepo{user: u}
		vcRepo := &fakeVerificationCodeRepo{byHash: resetRecord}
		rtRepo := &fakeRefreshTokenRepo{}

		uc := NewResetPasswordUseCase(tx, userRepo, vcRepo, rtRepo, &fakePasswordHasher{}, &fakeOpaqueTokenGenerator{})
		err := uc.Execute(context.Background(), ResetPasswordInput{
			ResetToken:  "valid-reset-token",
			NewPassword: "NewStrongPassword123!",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if tx.committed != 1 || !vcRepo.markAsUsedCalled {
			t.Fatal("expected committed transaction and reset token marked used")
		}
		if userRepo.updatedPasswordHash != "hashed:NewStrongPassword123!" {
			t.Fatalf("unexpected updated password hash: %q", userRepo.updatedPasswordHash)
		}
		if !rtRepo.revokedAllCalled || rtRepo.revokedAllUserID != u.ID {
			t.Fatalf("expected all refresh tokens revoked for %s", u.ID)
		}
	})

	t.Run("returns ErrResetTokenExpiredOrUsed for expired reset token", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		expired, _ := verificationcode.NewOpaqueVerificationCode(u.ID, verificationcode.PurposePasswordResetToken, "hash", -time.Minute)

		uc := NewResetPasswordUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{byHash: expired}, &fakeRefreshTokenRepo{}, &fakePasswordHasher{}, &fakeOpaqueTokenGenerator{})
		err := uc.Execute(context.Background(), ResetPasswordInput{
			ResetToken:  "expired-token",
			NewPassword: "NewStrongPassword123!",
		})
		if !errors.Is(err, verificationcode.ErrResetTokenExpiredOrUsed) {
			t.Fatalf("expected ErrResetTokenExpiredOrUsed, got %v", err)
		}
	})

	t.Run("returns ErrInvalidResetToken for unknown token or suspended user", func(t *testing.T) {
		ucUnknown := NewResetPasswordUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakeRefreshTokenRepo{}, &fakePasswordHasher{}, &fakeOpaqueTokenGenerator{})
		if err := ucUnknown.Execute(context.Background(), ResetPasswordInput{ResetToken: "unknown", NewPassword: "NewStrongPassword123!"}); !errors.Is(err, verificationcode.ErrInvalidResetToken) {
			t.Fatalf("expected ErrInvalidResetToken for unknown token, got %v", err)
		}

		suspended := mustNewVerifiedUser("sus@example.com")
		suspended.Status = user.StatusSuspended
		resetRecord, _ := verificationcode.NewOpaqueVerificationCode(suspended.ID, verificationcode.PurposePasswordResetToken, "hash", 15*time.Minute)
		ucSuspended := NewResetPasswordUseCase(&fakeTxManager{}, &fakeUserRepo{user: suspended}, &fakeVerificationCodeRepo{byHash: resetRecord}, &fakeRefreshTokenRepo{}, &fakePasswordHasher{}, &fakeOpaqueTokenGenerator{})
		if err := ucSuspended.Execute(context.Background(), ResetPasswordInput{ResetToken: "tok", NewPassword: "NewStrongPassword123!"}); !errors.Is(err, verificationcode.ErrInvalidResetToken) {
			t.Fatalf("expected ErrInvalidResetToken for suspended user, got %v", err)
		}
	})

	t.Run("rejects password exceeding 72 bytes", func(t *testing.T) {
		uc := NewResetPasswordUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakeRefreshTokenRepo{}, &fakePasswordHasher{}, &fakeOpaqueTokenGenerator{})
		err := uc.Execute(context.Background(), ResetPasswordInput{
			ResetToken:  "tok",
			NewPassword: strings.Repeat("é", 40), // 40 runes, 80 UTF-8 bytes
		})
		if err == nil {
			t.Fatal("expected validation error for >72-byte password")
		}
	})
}
