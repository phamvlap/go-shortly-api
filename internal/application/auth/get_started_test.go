package auth

import (
	"context"
	"errors"
	"testing"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

func TestGetStartedUseCase_Execute(t *testing.T) {
	t.Run("normalizes email and returns existing user", func(t *testing.T) {
		existing, _ := user.NewUser("alice@example.com", "alice123", "hash")
		repo := &fakeUserRepo{user: existing}
		uc := NewGetStartedUseCase(repo)

		out, err := uc.Execute(context.Background(), GetStartedInput{Email: "  ALICE@Example.COM  "})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastEmailQueried != "alice@example.com" {
			t.Fatalf("expected normalized lookup, got %q", repo.lastEmailQueried)
		}
		if out.Email != "alice@example.com" || out.User == nil || out.User.ID != existing.ID {
			t.Fatalf("unexpected output: %+v", out)
		}
	})

	t.Run("returns normalized email with nil user when not found", func(t *testing.T) {
		repo := &fakeUserRepo{}
		uc := NewGetStartedUseCase(repo)

		out, err := uc.Execute(context.Background(), GetStartedInput{Email: "  NEW@Example.COM "})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out.Email != "new@example.com" || out.User != nil {
			t.Fatalf("expected normalized email and nil user, got %+v", out)
		}
	})

	t.Run("rejects invalid email", func(t *testing.T) {
		uc := NewGetStartedUseCase(&fakeUserRepo{})
		_, err := uc.Execute(context.Background(), GetStartedInput{Email: "not-an-email"})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation AppError, got %v", err)
		}
	})

	t.Run("propagates unexpected repository error", func(t *testing.T) {
		dbErr := errors.New("db timeout")
		uc := NewGetStartedUseCase(&fakeUserRepo{findByEmailErr: dbErr})

		_, err := uc.Execute(context.Background(), GetStartedInput{Email: "alice@example.com"})
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
	})
}
