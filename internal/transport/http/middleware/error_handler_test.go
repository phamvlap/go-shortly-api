package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/auth"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

func TestErrorHandler_AppErrors(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantCode    string
		wantMessage string
		wantDetails int
	}{
		{name: "KindNotFound", err: apperrors.NotFoundError("not_found", "missing", nil), wantStatus: 404, wantCode: "not_found", wantMessage: "missing"},
		{name: "KindValidation with details", err: apperrors.ValidationError("invalid", nil, apperrors.FieldError{Field: "email", Message: "bad"}), wantStatus: 400, wantCode: "validation_failed", wantMessage: "invalid", wantDetails: 1},
		{name: "KindBadRequest", err: apperrors.NewAppError(apperrors.KindBadRequest, "bad_request", "bad input", nil), wantStatus: 400, wantCode: "bad_request", wantMessage: "bad input"},
		{name: "KindUnauthorized", err: apperrors.UnauthorizedError("unauthorized", "denied", nil), wantStatus: 401, wantCode: "unauthorized", wantMessage: "denied"},
		{name: "KindForbidden", err: apperrors.ForbiddenError("forbidden", "blocked", nil), wantStatus: 403, wantCode: "forbidden", wantMessage: "blocked"},
		{name: "KindConflict", err: apperrors.ConflictError("conflict", "duplicate", nil), wantStatus: 409, wantCode: "conflict", wantMessage: "duplicate"},
		{name: "KindInternal masks message", err: apperrors.InternalError("secret db details", errors.New("sql syntax")), wantStatus: 500, wantCode: "internal_server_error", wantMessage: "An unexpected error occurred"},
		{name: "unknown Kind maps to 500", err: &apperrors.AppError{Kind: apperrors.Kind(99), Code: "custom", Message: "weird"}, wantStatus: 500, wantCode: "custom", wantMessage: "weird"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
			app.Get("/err", func(c fiber.Ctx) error { return tc.err })

			resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/err", nil))
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status=%d, want %d", resp.StatusCode, tc.wantStatus)
			}
			var body response.ErrorResponse
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode failed: %v", err)
			}
			if body.Code != tc.wantCode || body.Message != tc.wantMessage {
				t.Fatalf("got (%q, %q), want (%q, %q)", body.Code, body.Message, tc.wantCode, tc.wantMessage)
			}
			if len(body.Details) != tc.wantDetails {
				t.Fatalf("len(Details)=%d, want %d", len(body.Details), tc.wantDetails)
			}
		})
	}
}

func TestErrorHandler_DomainFiberAndGenericErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "user.ErrUserNotFound", err: fmt.Errorf("wrap: %w", user.ErrUserNotFound), wantStatus: 404, wantCode: "not_found"},
		{name: "refresh_token.ErrNotFound", err: refresh_token.ErrNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "verification_code.ErrNotFound", err: verification_code.ErrNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "url.ErrURLNotFound", err: url.ErrURLNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "user.ErrEmailAlreadyExists", err: user.ErrEmailAlreadyExists, wantStatus: 409, wantCode: "already_exists"},
		{name: "user.ErrUsernameAlreadyExists", err: user.ErrUsernameAlreadyExists, wantStatus: 409, wantCode: "already_exists"},
		{name: "url.ErrShortCodeAlreadyExists", err: url.ErrShortCodeAlreadyExists, wantStatus: 409, wantCode: "already_exists"},
		{name: "url.ErrInvalidOriginalURL", err: url.ErrInvalidOriginalURL, wantStatus: 400, wantCode: "invalid_original_url"},
		{name: "user.ErrEmailAlreadyVerified", err: user.ErrEmailAlreadyVerified, wantStatus: 400, wantCode: "email_already_verified"},
		{name: "verification_code.ErrExpiredOrUsed", err: verification_code.ErrExpiredOrUsed, wantStatus: 400, wantCode: "verification_code_expired"},
		{name: "verification_code.ErrInvalidCode", err: verification_code.ErrInvalidCode, wantStatus: 400, wantCode: "invalid_verification_code"},
		{name: "user.ErrEmailNotVerified", err: user.ErrEmailNotVerified, wantStatus: 403, wantCode: "email_not_verified"},
		{name: "user.ErrUserSuspended", err: user.ErrUserSuspended, wantStatus: 403, wantCode: "user_suspended"},
		{name: "auth.ErrInvalidToken", err: auth.ErrInvalidToken, wantStatus: 401, wantCode: "unauthorized"},
		{name: "refresh_token.ErrInvalidToken", err: refresh_token.ErrInvalidToken, wantStatus: 401, wantCode: "unauthorized"},
		{name: "fiber.Error", err: fiber.NewError(fiber.StatusMethodNotAllowed, "method not allowed"), wantStatus: 405, wantCode: "http_error"},
		{name: "unhandled generic error", err: errors.New("raw panic info"), wantStatus: 500, wantCode: "internal_server_error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
			app.Get("/err", func(c fiber.Ctx) error { return tc.err })

			resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/err", nil))
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status=%d, want %d", resp.StatusCode, tc.wantStatus)
			}
			var body response.ErrorResponse
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode failed: %v", err)
			}
			if body.Code != tc.wantCode {
				t.Fatalf("code=%q, want %q", body.Code, tc.wantCode)
			}
		})
	}
}
