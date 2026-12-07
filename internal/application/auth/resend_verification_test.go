package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

func TestResendVerificationUseCase_Execute(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("happy path invalidates old codes, saves new code, enqueues email, commits", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		tx := &fakeTxManager{}
		userRepo := &fakeUserRepo{user: u}
		codeRepo := &fakeVerificationCodeRepo{}
		producer := &fakeTaskProducer{}

		uc := NewResendVerificationUseCase(tx, userRepo, codeRepo, producer, secret)
		err := uc.Execute(context.Background(), ResendVerificationInput{Email: "  ALICE@Example.COM "})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !userRepo.findForUpdateHit || !codeRepo.invalidated || codeRepo.saved == nil {
			t.Fatal("expected lock, invalidate, and save")
		}
		if len(producer.enqueued) != 1 || producer.enqueued[0].Email != "alice@example.com" {
			t.Fatalf("expected 1 enqueued email, got %+v", producer.enqueued)
		}
		if !codeRepo.saved.Verify(secret, producer.enqueued[0].Token) {
			t.Fatal("expected enqueued token to verify against saved code")
		}
		if tx.committed != 1 || tx.rolledBack != 0 {
			t.Fatalf("expected 1 commit, got committed=%d rolledBack=%d", tx.committed, tx.rolledBack)
		}
	})

	t.Run("rejects invalid email", func(t *testing.T) {
		uc := NewResendVerificationUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakeTaskProducer{}, secret)
		err := uc.Execute(context.Background(), ResendVerificationInput{Email: "invalid"})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation error, got %v", err)
		}
	})

	t.Run("silently succeeds without sending for unknown, suspended, or already verified user", func(t *testing.T) {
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
				producer := &fakeTaskProducer{}
				uc := NewResendVerificationUseCase(&fakeTxManager{}, &fakeUserRepo{user: tc.u}, codeRepo, producer, secret)

				if err := uc.Execute(context.Background(), ResendVerificationInput{Email: "alice@example.com"}); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if codeRepo.invalidated || codeRepo.saved != nil || len(producer.enqueued) != 0 {
					t.Fatal("expected no invalidation, save, or enqueue")
				}
			})
		}
	})

	t.Run("locks user and rolls back on enqueue or repository errors", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		sentinel := errors.New("failure")

		cases := []struct {
			name     string
			uRepo    *fakeUserRepo
			cRepo    *fakeVerificationCodeRepo
			producer *fakeTaskProducer
		}{
			{name: "FindByEmailForUpdate error", uRepo: &fakeUserRepo{findByEmailErr: sentinel}, cRepo: &fakeVerificationCodeRepo{}, producer: &fakeTaskProducer{}},
			{name: "InvalidatePreviousActiveCodes error", uRepo: &fakeUserRepo{user: u}, cRepo: &fakeVerificationCodeRepo{invalidateErr: sentinel}, producer: &fakeTaskProducer{}},
			{name: "Save error", uRepo: &fakeUserRepo{user: u}, cRepo: &fakeVerificationCodeRepo{saveErr: sentinel}, producer: &fakeTaskProducer{}},
			{name: "Enqueue error", uRepo: &fakeUserRepo{user: u}, cRepo: &fakeVerificationCodeRepo{}, producer: &fakeTaskProducer{err: sentinel}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				tx := &fakeTxManager{}
				uc := NewResendVerificationUseCase(tx, tc.uRepo, tc.cRepo, tc.producer, secret)

				err := uc.Execute(context.Background(), ResendVerificationInput{Email: "alice@example.com"})
				if !errors.Is(err, sentinel) {
					t.Fatalf("expected %v, got %v", sentinel, err)
				}
				if !tc.uRepo.findForUpdateHit {
					t.Fatal("expected FindByEmailForUpdate to be called")
				}
				if tx.rolledBack != 1 || tx.committed != 0 {
					t.Fatalf("expected rollback, got rolledBack=%d committed=%d", tx.rolledBack, tx.committed)
				}
			})
		}
	})
}
