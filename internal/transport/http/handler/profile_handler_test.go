package handler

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
	"github.com/phamvlap/shortly-api/internal/application/profile"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type stubProfileUserRepo struct {
	user *user.User
	err  error
}

func (r *stubProfileUserRepo) Create(context.Context, *user.User) error            { return nil }
func (r *stubProfileUserRepo) ExistsByEmail(context.Context, string) (bool, error) { return false, nil }
func (r *stubProfileUserRepo) FindByEmail(context.Context, string) (*user.User, error) {
	return nil, nil
}
func (r *stubProfileUserRepo) FindByEmailForUpdate(context.Context, string) (*user.User, error) {
	return nil, nil
}
func (r *stubProfileUserRepo) MarkEmailAsVerified(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (r *stubProfileUserRepo) UpdatePasswordHash(context.Context, uuid.UUID, string) error {
	return nil
}
func (r *stubProfileUserRepo) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.user == nil {
		return nil, user.ErrNotFound
	}
	return r.user, nil
}

func TestProfileHandler_GetProfile(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	u, _ := user.NewUser("alice@example.com", "alice123", "hash")
	u.EmailVerifiedAt = &now

	t.Run("200 OK returns full profile response", func(t *testing.T) {
		h := NewProfileHandler(profile.NewGetProfileUseCase(&stubProfileUserRepo{user: u}))
		app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		app.Get("/me", func(c fiber.Ctx) error {
			c.Locals(middleware.AuthContextKey, ports.Principal{UserID: u.ID})
			return h.GetProfile(c)
		})

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/me", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var body response.GetProfileResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.ID != u.ID || body.Email != "alice@example.com" || body.Username != "alice123" || !body.EmailVerified || body.Status != "active" {
			t.Fatalf("unexpected profile response: %+v", body)
		}
	})

	t.Run("401 when principal missing", func(t *testing.T) {
		h := NewProfileHandler(profile.NewGetProfileUseCase(&stubProfileUserRepo{}))
		app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		app.Get("/me", h.GetProfile)

		resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/me", nil))
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("401 when user not found and 500 on unexpected error", func(t *testing.T) {
		app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		hNotFound := NewProfileHandler(profile.NewGetProfileUseCase(&stubProfileUserRepo{}))
		hErr := NewProfileHandler(profile.NewGetProfileUseCase(&stubProfileUserRepo{err: errors.New("db down")}))

		app.Get("/not-found", func(c fiber.Ctx) error {
			c.Locals(middleware.AuthContextKey, ports.Principal{UserID: uuid.New()})
			return hNotFound.GetProfile(c)
		})
		app.Get("/err", func(c fiber.Ctx) error {
			c.Locals(middleware.AuthContextKey, ports.Principal{UserID: uuid.New()})
			return hErr.GetProfile(c)
		})

		resp1, _ := app.Test(httptest.NewRequest(http.MethodGet, "/not-found", nil))
		resp1.Body.Close()
		if resp1.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 (mapped auth.ErrInvalidToken), got %d", resp1.StatusCode)
		}

		resp2, _ := app.Test(httptest.NewRequest(http.MethodGet, "/err", nil))
		resp2.Body.Close()
		if resp2.StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", resp2.StatusCode)
		}
	})
}
