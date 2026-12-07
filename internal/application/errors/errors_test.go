package apperrors

import (
	"errors"
	"testing"
)

func TestAppError_ErrorAndUnwrap(t *testing.T) {
	underlying := errors.New("boom")

	t.Run("message takes precedence over underlying error", func(t *testing.T) {
		e := &AppError{Message: "friendly message", Err: underlying}
		if e.Error() != "friendly message" {
			t.Fatalf("got %q, want friendly message", e.Error())
		}
		if !errors.Is(e, underlying) {
			t.Fatal("expected errors.Is to match underlying error")
		}
	})

	t.Run("falls back to underlying error when message empty", func(t *testing.T) {
		e := &AppError{Err: underlying}
		if e.Error() != "boom" {
			t.Fatalf("got %q, want boom", e.Error())
		}
	})

	t.Run("falls back to unknown error when both empty", func(t *testing.T) {
		e := &AppError{}
		if e.Error() != "unknown error" {
			t.Fatalf("got %q, want unknown error", e.Error())
		}
		if e.Unwrap() != nil {
			t.Fatalf("expected nil Unwrap, got %v", e.Unwrap())
		}
	})
}

func TestAppError_Constructors(t *testing.T) {
	cause := errors.New("root cause")
	d1 := FieldError{Field: "email", Message: "invalid"}
	d2 := FieldError{Field: "password", Message: "too short"}

	tests := []struct {
		name        string
		err         *AppError
		wantKind    Kind
		wantCode    string
		wantMessage string
		wantDetails int
	}{
		{name: "NewAppError", err: NewAppError(KindBadRequest, "bad_req", "bad", cause, d1), wantKind: KindBadRequest, wantCode: "bad_req", wantMessage: "bad", wantDetails: 1},
		{name: "NotFoundError", err: NotFoundError("not_found", "missing", cause), wantKind: KindNotFound, wantCode: "not_found", wantMessage: "missing"},
		{name: "UnauthorizedError", err: UnauthorizedError("unauth", "denied", cause), wantKind: KindUnauthorized, wantCode: "unauth", wantMessage: "denied"},
		{name: "ForbiddenError", err: ForbiddenError("forbid", "blocked", cause), wantKind: KindForbidden, wantCode: "forbid", wantMessage: "blocked"},
		{name: "ValidationError", err: ValidationError("invalid", cause, d1, d2), wantKind: KindValidation, wantCode: "validation_failed", wantMessage: "invalid", wantDetails: 2},
		{name: "ConflictError", err: ConflictError("conflict", "dup", cause), wantKind: KindConflict, wantCode: "conflict", wantMessage: "dup"},
		{name: "InternalError", err: InternalError("internal", cause), wantKind: KindInternal, wantCode: "internal_error", wantMessage: "internal"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Kind != tc.wantKind {
				t.Fatalf("Kind=%v, want %v", tc.err.Kind, tc.wantKind)
			}
			if tc.err.Code != tc.wantCode {
				t.Fatalf("Code=%q, want %q", tc.err.Code, tc.wantCode)
			}
			if tc.err.Message != tc.wantMessage {
				t.Fatalf("Message=%q, want %q", tc.err.Message, tc.wantMessage)
			}
			if !errors.Is(tc.err, cause) {
				t.Fatal("expected cause to be wrapped")
			}
			if len(tc.err.Details) != tc.wantDetails {
				t.Fatalf("len(Details)=%d, want %d", len(tc.err.Details), tc.wantDetails)
			}
		})
	}
}
