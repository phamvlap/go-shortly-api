package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

func TestVerifyEmailUseCase_Execute(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("happy path marks code used and user verified", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		vc, plain, _ := verification_code.NewVerificationCode(secret, u.ID, verification_code.PurposeEmailVerification, 15*time.Minute)

		tx := &fakeTxManager{}
		userRepo := &fakeUserRepo{user: u}
		codeRepo := &fakeVerificationCodeRepo{saved: vc}
		uc := NewVerifyEmailUseCase(tx, userRepo, codeRepo, secret)

		err := uc.Execute(context.Background(), VerifyEmailInput{Email: "  ALICE@Example.COM ", Token: plain})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !userRepo.findForUpdateHit || !codeRepo.markAsUsedCalled || !userRepo.markVerifiedHit {
			t.Fatal("expected lock, MarkAsUsed, and MarkEmailAsVerified to be called")
		}
		if tx.committed != 1 || tx.rolledBack != 0 {
			t.Fatalf("expected 1 commit, got committed=%d rolledBack=%d", tx.committed, tx.rolledBack)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		uc := NewVerifyEmailUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, secret)
		for _, in := range []VerifyEmailInput{
			{Email: "bad", Token: "123456"},
			{Email: "alice@example.com", Token: "12345"},
			{Email: "alice@example.com", Token: "abcdef"},
		} {
			err := uc.Execute(context.Background(), in)
			appErr, ok := errors.AsType[*apperrors.AppError](err)
			if !ok || appErr.Kind != apperrors.KindValidation {
				t.Fatalf("expected validation error for %+v, got %v", in, err)
			}
		}
	})

	t.Run("unknown, suspended, or already verified user returns ErrInvalidCode", func(t *testing.T) {
		suspended, _ := user.NewUser("s@example.com", "susp1234", "hash")
		suspended.Suspend(time.Now().UTC())
		verified := mustNewVerifiedUser("v@example.com")

		for _, tc := range []struct {
			name string
			u    *user.User
		}{
			{name: "not found", u: nil},
			{name: "suspended", u: suspended},
			{name: "already verified", u: verified},
		} {
			t.Run(tc.name, func(t *testing.T) {
				codeRepo := &fakeVerificationCodeRepo{}
				userRepo := &fakeUserRepo{user: tc.u}
				uc := NewVerifyEmailUseCase(&fakeTxManager{}, userRepo, codeRepo, secret)

				err := uc.Execute(context.Background(), VerifyEmailInput{Email: "alice@example.com", Token: "123456"})
				if !errors.Is(err, verification_code.ErrInvalidCode) {
					t.Fatalf("expected ErrInvalidCode, got %v", err)
				}
				if !userRepo.findForUpdateHit {
					t.Fatal("expected FindByEmailForUpdate to be called")
				}
				if codeRepo.findLatestCalled {
					t.Fatal("expected code repo not to be queried")
				}
			})
		}
	})

	t.Run("missing code returns ErrInvalidCode", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		uc := NewVerifyEmailUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{}, secret)

		err := uc.Execute(context.Background(), VerifyEmailInput{Email: "alice@example.com", Token: "123456"})
		if !errors.Is(err, verification_code.ErrInvalidCode) {
			t.Fatalf("expected ErrInvalidCode, got %v", err)
		}
	})

	t.Run("wrong token returns ErrInvalidCode even when code is expired", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		vc, plain, _ := verification_code.NewVerificationCode(secret, u.ID, verification_code.PurposeEmailVerification, -time.Minute)
		wrong := "000000"
		if plain == wrong {
			wrong = "111111"
		}

		uc := NewVerifyEmailUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{saved: vc}, secret)
		err := uc.Execute(context.Background(), VerifyEmailInput{Email: "alice@example.com", Token: wrong})
		if !errors.Is(err, verification_code.ErrInvalidCode) {
			t.Fatalf("expected ErrInvalidCode before state check, got %v", err)
		}
	})

	t.Run("valid token on used or expired code returns ErrExpiredOrUsed", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")

		expiredVC, expiredPlain, _ := verification_code.NewVerificationCode(secret, u.ID, verification_code.PurposeEmailVerification, -time.Minute)
		uc := NewVerifyEmailUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{saved: expiredVC}, secret)
		if err := uc.Execute(context.Background(), VerifyEmailInput{Email: "alice@example.com", Token: expiredPlain}); !errors.Is(err, verification_code.ErrExpiredOrUsed) {
			t.Fatalf("expected ErrExpiredOrUsed for expired code, got %v", err)
		}

		usedVC, usedPlain, _ := verification_code.NewVerificationCode(secret, u.ID, verification_code.PurposeEmailVerification, 15*time.Minute)
		now := time.Now().UTC()
		usedVC.UsedAt = &now
		uc = NewVerifyEmailUseCase(&fakeTxManager{}, &fakeUserRepo{user: u}, &fakeVerificationCodeRepo{saved: usedVC}, secret)
		if err := uc.Execute(context.Background(), VerifyEmailInput{Email: "alice@example.com", Token: usedPlain}); !errors.Is(err, verification_code.ErrExpiredOrUsed) {
			t.Fatalf("expected ErrExpiredOrUsed for used code, got %v", err)
		}
	})

	t.Run("MarkEmailAsVerified ErrEmailAlreadyVerified maps to ErrInvalidCode", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		vc, plain, _ := verification_code.NewVerificationCode(secret, u.ID, verification_code.PurposeEmailVerification, 15*time.Minute)
		tx := &fakeTxManager{}
		uc := NewVerifyEmailUseCase(tx, &fakeUserRepo{user: u, markVerifiedErr: user.ErrEmailAlreadyVerified}, &fakeVerificationCodeRepo{saved: vc}, secret)

		err := uc.Execute(context.Background(), VerifyEmailInput{Email: "alice@example.com", Token: plain})
		if !errors.Is(err, verification_code.ErrInvalidCode) {
			t.Fatalf("expected ErrInvalidCode, got %v", err)
		}
		if tx.rolledBack != 1 {
			t.Fatalf("expected rollback, got %d", tx.rolledBack)
		}
	})

	t.Run("propagates unexpected repository errors and rolls back", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		vc, plain, _ := verification_code.NewVerificationCode(secret, u.ID, verification_code.PurposeEmailVerification, 15*time.Minute)
		dbErr := errors.New("db error")

		cases := []struct {
			name  string
			uRepo *fakeUserRepo
			cRepo *fakeVerificationCodeRepo
		}{
			{name: "FindByEmailForUpdate", uRepo: &fakeUserRepo{findByEmailErr: dbErr}, cRepo: &fakeVerificationCodeRepo{}},
			{name: "FindLatestByUserIDForUpdate", uRepo: &fakeUserRepo{user: u}, cRepo: &fakeVerificationCodeRepo{findLatestErr: dbErr}},
			{name: "MarkAsUsed", uRepo: &fakeUserRepo{user: u}, cRepo: &fakeVerificationCodeRepo{saved: vc, markAsUsedErr: dbErr}},
			{name: "MarkEmailAsVerified", uRepo: &fakeUserRepo{user: u, markVerifiedErr: dbErr}, cRepo: &fakeVerificationCodeRepo{saved: vc}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				tx := &fakeTxManager{}
				uc := NewVerifyEmailUseCase(tx, tc.uRepo, tc.cRepo, secret)
				if err := uc.Execute(context.Background(), VerifyEmailInput{Email: "alice@example.com", Token: plain}); !errors.Is(err, dbErr) {
					t.Fatalf("expected %v, got %v", dbErr, err)
				}
				if tx.rolledBack != 1 {
					t.Fatalf("expected rollback, got %d", tx.rolledBack)
				}
			})
		}
	})
}
