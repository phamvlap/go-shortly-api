package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type stubJWTAuth struct {
	principal *ports.Principal
	err       error
}

func (s *stubJWTAuth) Issue(uuid.UUID) (*ports.AccessToken, error) {
	return nil, nil
}
func (s *stubJWTAuth) Verify(string) (*ports.Principal, error) {
	return s.principal, s.err
}

type stubUserRepository struct {
	user *user.User
	err  error
}

func (s *stubUserRepository) Create(context.Context, *user.User) error            { return nil }
func (s *stubUserRepository) ExistsByEmail(context.Context, string) (bool, error) { return false, nil }
func (s *stubUserRepository) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	return s.user, s.err
}
func (s *stubUserRepository) FindByEmail(context.Context, string) (*user.User, error) {
	return nil, user.ErrNotFound
}
func (s *stubUserRepository) FindByEmailForUpdate(context.Context, string) (*user.User, error) {
	return nil, user.ErrNotFound
}
func (s *stubUserRepository) MarkEmailAsVerified(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (s *stubUserRepository) UpdatePasswordHash(context.Context, uuid.UUID, string) error {
	return nil
}

func TestAuthMiddleware_UserStatusEnforcement(t *testing.T) {
	now := time.Now().UTC()
	userID := uuid.New()

	activeVerifiedUser := &user.User{
		ID:              userID,
		Email:           "active@example.com",
		Status:          user.StatusActive,
		EmailVerifiedAt: &now,
	}
	suspendedUser := &user.User{
		ID:              userID,
		Email:           "suspended@example.com",
		Status:          user.StatusSuspended,
		SuspendedAt:     &now,
		EmailVerifiedAt: &now,
	}
	unverifiedUser := &user.User{
		ID:              userID,
		Email:           "unverified@example.com",
		Status:          user.StatusActive,
		EmailVerifiedAt: nil,
	}

	tests := []struct {
		name       string
		repoUser   *user.User
		repoErr    error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "active verified user is allowed",
			repoUser:   activeVerifiedUser,
			wantStatus: http.StatusOK,
		},
		{
			name:       "suspended user is rejected with 403",
			repoUser:   suspendedUser,
			wantStatus: http.StatusForbidden,
			wantCode:   "user_suspended",
		},
		{
			name:       "unverified user is rejected with 403",
			repoUser:   unverifiedUser,
			wantStatus: http.StatusForbidden,
			wantCode:   "email_not_verified",
		},
		{
			name:       "deleted or missing user is rejected with 401",
			repoErr:    user.ErrNotFound,
			wantStatus: http.StatusUnauthorized,
			wantCode:   "unauthorized",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mw := NewAuthMiddleware(
				&stubJWTAuth{principal: &ports.Principal{UserID: userID}},
				&stubUserRepository{user: tc.repoUser, err: tc.repoErr},
			)

			app := fiber.New(fiber.Config{
				ErrorHandler: ErrorHandler,
			})
			app.Get("/protected", mw.Authenticate(), func(c fiber.Ctx) error {
				return c.SendStatus(fiber.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", "Bearer valid-token")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, resp.StatusCode)
			}

			if tc.wantCode != "" {
				var errResp response.ErrorResponse
				if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
					t.Fatalf("failed to decode error response: %v", err)
				}
				if errResp.Code != tc.wantCode {
					t.Fatalf("expected error code %q, got %q", tc.wantCode, errResp.Code)
				}
			}
		})
	}
}

func TestAuthMiddleware_HeadersVerifyAndPrincipalFrom(t *testing.T) {
	now := time.Now().UTC()
	userID := uuid.New()
	activeUser := &user.User{ID: userID, Status: user.StatusActive, EmailVerifiedAt: &now}

	t.Run("rejects missing or malformed Authorization headers", func(t *testing.T) {
		mw := NewAuthMiddleware(&stubJWTAuth{principal: &ports.Principal{UserID: userID}}, &stubUserRepository{user: activeUser})
		app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
		app.Get("/protected", mw.Authenticate(), func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

		for _, header := range []string{"", "NoSpace", "Basic abc123", "Bearer "} {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("header %q: expected 401, got %d", header, resp.StatusCode)
			}
		}
	})

	t.Run("accepts case-insensitive bearer scheme and populates PrincipalFrom", func(t *testing.T) {
		mw := NewAuthMiddleware(&stubJWTAuth{principal: &ports.Principal{UserID: userID}}, &stubUserRepository{user: activeUser})
		app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
		var gotPrincipal ports.Principal
		app.Get("/protected", mw.Authenticate(), func(c fiber.Ctx) error {
			p, err := PrincipalFrom(c)
			if err != nil {
				return err
			}
			gotPrincipal = p
			return c.SendStatus(fiber.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "bearer valid-token")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || gotPrincipal.UserID != userID {
			t.Fatalf("expected 200 with userID %v, got status=%d principal=%+v", userID, resp.StatusCode, gotPrincipal)
		}
	})

	t.Run("returns 401 on jwt Verify error and 500 on unexpected repo error", func(t *testing.T) {
		app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
		mwBadJWT := NewAuthMiddleware(&stubJWTAuth{err: errors.New("expired")}, &stubUserRepository{})
		app.Get("/bad-jwt", mwBadJWT.Authenticate(), func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

		mwDBErr := NewAuthMiddleware(&stubJWTAuth{principal: &ports.Principal{UserID: userID}}, &stubUserRepository{err: errors.New("db down")})
		app.Get("/db-err", mwDBErr.Authenticate(), func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

		req1 := httptest.NewRequest(http.MethodGet, "/bad-jwt", nil)
		req1.Header.Set("Authorization", "Bearer tok")
		resp1, _ := app.Test(req1)
		resp1.Body.Close()
		if resp1.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 on verify error, got %d", resp1.StatusCode)
		}

		req2 := httptest.NewRequest(http.MethodGet, "/db-err", nil)
		req2.Header.Set("Authorization", "Bearer tok")
		resp2, _ := app.Test(req2)
		resp2.Body.Close()
		if resp2.StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500 on repo error, got %d", resp2.StatusCode)
		}
	})

	t.Run("PrincipalFrom returns 401 when missing or wrong type", func(t *testing.T) {
		app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
		app.Get("/missing", func(c fiber.Ctx) error {
			_, err := PrincipalFrom(c)
			return err
		})
		app.Get("/wrong-type", func(c fiber.Ctx) error {
			c.Locals(AuthContextKey, "not-a-principal")
			_, err := PrincipalFrom(c)
			return err
		})

		for _, path := range []string{"/missing", "/wrong-type"} {
			resp, _ := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
			resp.Body.Close()
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("%s: expected 401, got %d", path, resp.StatusCode)
			}
		}
	})
}
