package validate

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
)

type testPayload struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

func TestStruct(t *testing.T) {
	t.Run("valid struct returns nil", func(t *testing.T) {
		err := Struct(testPayload{Email: "alice@example.com", Password: "password123"})
		if err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("validation errors mapped to AppError with FieldErrors", func(t *testing.T) {
		err := Struct(testPayload{Email: "bad", Password: "short"})
		var appErr *apperrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected *apperrors.AppError, got %T", err)
		}
		if appErr.Kind != apperrors.KindValidation || appErr.Code != "validation_failed" {
			t.Fatalf("unexpected AppError: %+v", appErr)
		}
		if len(appErr.Details) != 2 {
			t.Fatalf("expected 2 field errors, got %d: %+v", len(appErr.Details), appErr.Details)
		}
		if appErr.Details[0].Field != "email" || appErr.Details[1].Field != "password" {
			t.Fatalf("unexpected fields: %+v", appErr.Details)
		}
		if appErr.Details[0].Message == "" || appErr.Details[1].Message == "" {
			t.Fatalf("expected non-empty error messages: %+v", appErr.Details)
		}
		var ve validator.ValidationErrors
		if !errors.As(appErr, &ve) {
			t.Fatal("expected original validator.ValidationErrors to be wrapped")
		}
	})

	t.Run("non-struct returns generic validation AppError without details", func(t *testing.T) {
		err := Struct(nil)
		var appErr *apperrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected *apperrors.AppError, got %T", err)
		}
		if appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected KindValidation, got %v", appErr.Kind)
		}
		if len(appErr.Details) != 0 {
			t.Fatalf("expected empty details, got %+v", appErr.Details)
		}
		var ive *validator.InvalidValidationError
		if !errors.As(appErr, &ive) {
			t.Fatalf("expected wrapped InvalidValidationError, got %v", appErr.Unwrap())
		}
	})
}
