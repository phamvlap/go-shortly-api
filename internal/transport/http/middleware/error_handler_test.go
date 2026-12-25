package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/auth"
	"github.com/phamvlap/shortly-api/internal/domain/refreshtoken"
	"github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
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
		{name: "user.ErrNotFound", err: fmt.Errorf("wrap: %w", user.ErrNotFound), wantStatus: 404, wantCode: "not_found"},
		{name: "refreshtoken.ErrNotFound", err: refreshtoken.ErrNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "verificationcode.ErrNotFound", err: verificationcode.ErrNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "url.ErrNotFound", err: url.ErrNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "tag.ErrNotFound", err: tag.ErrNotFound, wantStatus: 404, wantCode: "not_found"},
		{name: "user.ErrEmailAlreadyExists", err: user.ErrEmailAlreadyExists, wantStatus: 409, wantCode: "already_exists"},
		{name: "user.ErrUsernameAlreadyExists", err: user.ErrUsernameAlreadyExists, wantStatus: 409, wantCode: "already_exists"},
		{name: "url.ErrShortCodeAlreadyExists", err: url.ErrShortCodeAlreadyExists, wantStatus: 409, wantCode: "already_exists"},
		{name: "url.ErrInvalidOriginalURL", err: url.ErrInvalidOriginalURL, wantStatus: 400, wantCode: "invalid_original_url"},
		{name: "url.ErrInvalidTitle", err: url.ErrInvalidTitle, wantStatus: 400, wantCode: "invalid_title"},
		{name: "url.ErrInvalidExpiresAt", err: url.ErrInvalidExpiresAt, wantStatus: 400, wantCode: "invalid_expires_at"},
		{name: "url.ErrInvalidTagIDs", err: url.ErrInvalidTagIDs, wantStatus: 400, wantCode: "invalid_tag_ids"},
		{name: "url.ErrInvalidStatus", err: url.ErrInvalidStatus, wantStatus: 400, wantCode: "invalid_status"},
		{name: "tag.ErrInvalidTagName", err: tag.ErrInvalidTagName, wantStatus: 400, wantCode: "invalid_tag_name"},
		{name: "user.ErrEmailAlreadyVerified", err: user.ErrEmailAlreadyVerified, wantStatus: 400, wantCode: "email_already_verified"},
		{name: "verificationcode.ErrExpiredOrUsed", err: verificationcode.ErrExpiredOrUsed, wantStatus: 400, wantCode: "verification_code_expired"},
		{name: "verificationcode.ErrInvalidCode", err: verificationcode.ErrInvalidCode, wantStatus: 400, wantCode: "invalid_verification_code"},
		{name: "verificationcode.ErrInvalidResetToken", err: verificationcode.ErrInvalidResetToken, wantStatus: 400, wantCode: "invalid_reset_token"},
		{name: "verificationcode.ErrResetTokenExpiredOrUsed", err: verificationcode.ErrResetTokenExpiredOrUsed, wantStatus: 400, wantCode: "reset_token_expired"},
		{name: "user.ErrEmailNotVerified", err: user.ErrEmailNotVerified, wantStatus: 403, wantCode: "email_not_verified"},
		{name: "user.ErrSuspended", err: user.ErrSuspended, wantStatus: 403, wantCode: "user_suspended"},
		{name: "auth.ErrInvalidToken", err: auth.ErrInvalidToken, wantStatus: 401, wantCode: "unauthorized"},
		{name: "refreshtoken.ErrInvalidToken", err: refreshtoken.ErrInvalidToken, wantStatus: 401, wantCode: "unauthorized"},
		{name: "fiber.Error", err: fiber.NewError(fiber.StatusMethodNotAllowed, "method not allowed"), wantStatus: 405, wantCode: "http_error"},
		{name: "json.SyntaxError", err: &json.SyntaxError{Offset: 1}, wantStatus: 400, wantCode: "bad_request"},
		{name: "json.UnmarshalTypeError", err: &json.UnmarshalTypeError{Field: "tag_ids"}, wantStatus: 400, wantCode: "bad_request"},
		{name: "time.ParseError", err: &time.ParseError{Layout: time.RFC3339, Value: "bad-time"}, wantStatus: 400, wantCode: "bad_request"},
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
