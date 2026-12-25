package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

func TestForgotPasswordUseCase_Execute(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("creates reset code and enqueues email for active verified user", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		tx := &fakeTxManager{}
		userRepo := &fakeUserRepo{user: u}
		vcRepo := &fakeVerificationCodeRepo{}
		producer := &fakeTaskProducer{}

		uc := NewForgotPasswordUseCase(tx, userRepo, vcRepo, producer, secret)
		if err := uc.Execute(context.Background(), ForgotPasswordInput{Email: "  ALICE@example.com  "}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if tx.committed != 1 || !vcRepo.invalidated || vcRepo.saved == nil {
			t.Fatalf("expected commit + invalidate + saved code")
		}
		if vcRepo.saved.Purpose != verificationcode.PurposePasswordReset {
			t.Fatalf("expected PurposePasswordReset, got %q", vcRepo.saved.Purpose)
		}
		if len(producer.enqueuedPasswordReset) != 1 || producer.enqueuedPasswordReset[0].Email != "alice@example.com" {
			t.Fatalf("expected 1 enqueued password reset email, got %+v", producer.enqueuedPasswordReset)
		}
		if !vcRepo.saved.Verify(secret, producer.enqueuedPasswordReset[0].Token) {
			t.Fatal("enqueued token does not match stored verification code hash")
		}
	})

	t.Run("silently succeeds without enqueuing for unknown, unverified, or suspended user", func(t *testing.T) {
		unverified, _ := user.NewUser("unverified@example.com", "unv12345", "hashed")
		suspended := mustNewVerifiedUser("suspended@example.com")
		suspended.Status = user.StatusSuspended

		for _, u := range []*user.User{nil, unverified, suspended} {
			vcRepo := &fakeVerificationCodeRepo{}
			producer := &fakeTaskProducer{}
			uc := NewForgotPasswordUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, vcRepo, producer, secret)
			if err := uc.Execute(context.Background(), ForgotPasswordInput{Email: "user@example.com"}); err != nil {
				t.Fatalf("expected nil error for anti-enumeration, got %v", err)
			}
			if vcRepo.saved != nil || len(producer.enqueuedPasswordReset) != 0 {
				t.Fatalf("expected no code saved or email enqueued")
			}
		}
	})

	t.Run("rejects invalid email format", func(t *testing.T) {
		uc := NewForgotPasswordUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakeTaskProducer{}, secret)
		if err := uc.Execute(context.Background(), ForgotPasswordInput{Email: "not-an-email"}); err == nil {
			t.Fatal("expected validation error for invalid email")
		}
	})

	t.Run("does not fail when task enqueue returns error", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		producer := &fakeTaskProducer{err: errors.New("redis down")}
		uc := NewForgotPasswordUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{}, producer, secret)
		if err := uc.Execute(context.Background(), ForgotPasswordInput{Email: "alice@example.com"}); err != nil {
			t.Fatalf("expected nil error on enqueue failure, got %v", err)
		}
	})
}
