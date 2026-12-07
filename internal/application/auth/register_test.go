package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

func TestRegisterUseCase_Execute(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("happy path normalizes email, commits user and code, and enqueues email", func(t *testing.T) {
		tx := &fakeTxManager{}
		userRepo := &fakeUserRepo{}
		codeRepo := &fakeVerificationCodeRepo{}
		hasher := &fakePasswordHasher{}
		producer := &fakeTaskProducer{}

		uc := NewRegisterUseCase(tx, userRepo, codeRepo, hasher, producer, secret)
		created, err := uc.Execute(context.Background(), RegisterInput{
			Email:    "  ALICE@Example.COM ",
			Password: "strongpassword123",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if created == nil || created.Email != "alice@example.com" || created.Password != "hashed:strongpassword123" {
			t.Fatalf("unexpected created user: %+v", created)
		}
		if tx.committed != 1 || tx.rolledBack != 0 {
			t.Fatalf("expected 1 commit / 0 rollbacks, got %d/%d", tx.committed, tx.rolledBack)
		}
		if len(producer.enqueued) != 1 || producer.enqueued[0].Email != "alice@example.com" {
			t.Fatalf("expected 1 enqueued email for alice@example.com, got %+v", producer.enqueued)
		}
		if codeRepo.saved == nil || !codeRepo.saved.Verify(secret, producer.enqueued[0].Token) {
			t.Fatal("expected enqueued verification token to match persisted HMAC hash")
		}
	})

	t.Run("rejects invalid email or short password", func(t *testing.T) {
		uc := NewRegisterUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, &fakeTaskProducer{}, secret)
		for _, in := range []RegisterInput{
			{Email: "bad", Password: "strongpassword123"},
			{Email: "alice@example.com", Password: "short"},
		} {
			_, err := uc.Execute(context.Background(), in)
			appErr, ok := errors.AsType[*apperrors.AppError](err)
			if !ok || appErr.Kind != apperrors.KindValidation {
				t.Fatalf("expected validation AppError for %+v, got %v", in, err)
			}
		}
	})

	t.Run("multi-byte password exceeding 72 bytes returns field validation error", func(t *testing.T) {
		uc := NewRegisterUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, &fakeTaskProducer{}, secret)

		// 20 4-byte runes = 80 bytes (> 72 bytes) while rune count is 20 (<= 72 runes).
		pw := strings.Repeat("🔒", 20)
		_, err := uc.Execute(context.Background(), RegisterInput{
			Email:    "user@example.com",
			Password: pw,
		})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation AppError, got %v", err)
		}
		if len(appErr.Details) != 1 || appErr.Details[0].Field != "password" {
			t.Fatalf("expected FieldError on password, got %+v", appErr.Details)
		}
	})

	t.Run("returns ErrEmailAlreadyExists on pre-check", func(t *testing.T) {
		tx := &fakeTxManager{}
		uc := NewRegisterUseCase(tx, &fakeUserRepo{existsByEmail: true}, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, &fakeTaskProducer{}, secret)

		_, err := uc.Execute(context.Background(), RegisterInput{Email: "alice@example.com", Password: "strongpassword123"})
		if !errors.Is(err, user.ErrEmailAlreadyExists) {
			t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
		}
		if tx.committed != 0 || tx.rolledBack != 0 {
			t.Fatal("expected no transaction when email already exists")
		}
	})

	t.Run("propagates ExistsByEmail and Hash errors", func(t *testing.T) {
		dbErr := errors.New("db down")
		uc := NewRegisterUseCase(&fakeTxManager{}, &fakeUserRepo{existsErr: dbErr}, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, &fakeTaskProducer{}, secret)
		if _, err := uc.Execute(context.Background(), RegisterInput{Email: "alice@example.com", Password: "strongpassword123"}); !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}

		hashErr := errors.New("bcrypt failure")
		uc = NewRegisterUseCase(&fakeTxManager{}, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakePasswordHasher{hashErr: hashErr}, &fakeTaskProducer{}, secret)
		if _, err := uc.Execute(context.Background(), RegisterInput{Email: "alice@example.com", Password: "strongpassword123"}); !errors.Is(err, hashErr) {
			t.Fatalf("expected %v, got %v", hashErr, err)
		}
	})

	t.Run("returns ErrEmailAlreadyExists immediately on Create race without retry", func(t *testing.T) {
		tx := &fakeTxManager{}
		userRepo := &fakeUserRepo{createErr: user.ErrEmailAlreadyExists}
		uc := NewRegisterUseCase(tx, userRepo, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, &fakeTaskProducer{}, secret)

		_, err := uc.Execute(context.Background(), RegisterInput{Email: "alice@example.com", Password: "strongpassword123"})
		if !errors.Is(err, user.ErrEmailAlreadyExists) {
			t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
		}
		if userRepo.createCalls != 1 || tx.rolledBack != 1 {
			t.Fatalf("expected 1 attempt / 1 rollback, got calls=%d rollbacks=%d", userRepo.createCalls, tx.rolledBack)
		}
	})

	t.Run("retries on username collision and succeeds", func(t *testing.T) {
		tx := &fakeTxManager{}
		attempts := 0
		userRepo := &fakeUserRepo{
			createFn: func(_ context.Context, entity *user.User) error {
				attempts++
				if attempts < 3 {
					return user.ErrUsernameAlreadyExists
				}
				return nil
			},
		}
		uc := NewRegisterUseCase(tx, userRepo, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, &fakeTaskProducer{}, secret)

		created, err := uc.Execute(context.Background(), RegisterInput{Email: "alice@example.com", Password: "strongpassword123"})
		if err != nil || created == nil {
			t.Fatalf("expected success after retries, got user=%+v err=%v", created, err)
		}
		if attempts != 3 || tx.rolledBack != 2 || tx.committed != 1 {
			t.Fatalf("expected 3 attempts (2 rollbacks, 1 commit), got %d (%d/%d)", attempts, tx.rolledBack, tx.committed)
		}
	})

	t.Run("returns ErrExhaustedRetries after max username collisions", func(t *testing.T) {
		tx := &fakeTxManager{}
		userRepo := &fakeUserRepo{createErr: user.ErrUsernameAlreadyExists}
		producer := &fakeTaskProducer{}
		uc := NewRegisterUseCase(tx, userRepo, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, producer, secret)

		_, err := uc.Execute(context.Background(), RegisterInput{Email: "alice@example.com", Password: "strongpassword123"})
		if !errors.Is(err, user.ErrExhaustedRetries) {
			t.Fatalf("expected ErrExhaustedRetries, got %v", err)
		}
		if userRepo.createCalls != maxUsernameGenerationRetries || tx.rolledBack != maxUsernameGenerationRetries {
			t.Fatalf("expected %d attempts/rollbacks, got %d/%d", maxUsernameGenerationRetries, userRepo.createCalls, tx.rolledBack)
		}
		if len(producer.enqueued) != 0 {
			t.Fatal("expected no email enqueued on failure")
		}
	})

	t.Run("rolls back and returns unexpected error from code Save", func(t *testing.T) {
		tx := &fakeTxManager{}
		saveErr := errors.New("insert failed")
		producer := &fakeTaskProducer{}
		uc := NewRegisterUseCase(tx, &fakeUserRepo{}, &fakeVerificationCodeRepo{saveErr: saveErr}, &fakePasswordHasher{}, producer, secret)

		_, err := uc.Execute(context.Background(), RegisterInput{Email: "alice@example.com", Password: "strongpassword123"})
		if !errors.Is(err, saveErr) {
			t.Fatalf("expected %v, got %v", saveErr, err)
		}
		if tx.rolledBack != 1 || len(producer.enqueued) != 0 {
			t.Fatalf("expected rollback and no enqueue, got rolledBack=%d enqueued=%d", tx.rolledBack, len(producer.enqueued))
		}
	})

	t.Run("enqueue failure after commit still returns created user", func(t *testing.T) {
		tx := &fakeTxManager{}
		uc := NewRegisterUseCase(tx, &fakeUserRepo{}, &fakeVerificationCodeRepo{}, &fakePasswordHasher{}, &fakeTaskProducer{err: errors.New("redis down")}, secret)

		created, err := uc.Execute(context.Background(), RegisterInput{
			Email:    "user@example.com",
			Password: "strongpassword123",
		})
		if err != nil {
			t.Fatalf("expected registration to succeed despite enqueue error, got: %v", err)
		}
		if created == nil || created.Email != "user@example.com" {
			t.Fatalf("expected created user, got %+v", created)
		}
		if tx.committed != 1 {
			t.Fatalf("expected 1 committed transaction, got %d", tx.committed)
		}
	})
}
