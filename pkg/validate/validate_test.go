package validate

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
)

type sampleStruct struct {
	Email   string `json:"email_address,omitempty" validate:"required,email"`
	Ignored string `json:"-" validate:"required"`
	NoTag   string `validate:"required"`
}

func TestStruct(t *testing.T) {
	t.Run("valid struct returns nil", func(t *testing.T) {
		s := sampleStruct{
			Email:   "alice@example.com",
			Ignored: "ok",
			NoTag:   "ok",
		}
		if err := Struct(s); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("uses JSON tag name and falls back for dash or missing tag", func(t *testing.T) {
		err := Struct(sampleStruct{Email: "bad-email"})
		if err == nil {
			t.Fatal("expected validation error")
		}
		var ve validator.ValidationErrors
		if !errors.As(err, &ve) {
			t.Fatalf("expected validator.ValidationErrors, got %T", err)
		}
		if len(ve) != 3 {
			t.Fatalf("expected 3 field errors, got %d: %v", len(ve), ve)
		}

		fields := map[string]bool{}
		for _, fe := range ve {
			fields[fe.Field()] = true
		}
		for _, want := range []string{"email_address", "Ignored", "NoTag"} {
			if !fields[want] {
				t.Fatalf("expected field %q in errors, got %v", want, fields)
			}
		}
	})

	t.Run("nil input returns InvalidValidationError", func(t *testing.T) {
		err := Struct(nil)
		var ive *validator.InvalidValidationError
		if !errors.As(err, &ive) {
			t.Fatalf("expected *validator.InvalidValidationError, got %T (%v)", err, err)
		}
	})
}
