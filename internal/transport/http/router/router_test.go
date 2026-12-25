package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/config"
	"github.com/phamvlap/shortly-api/internal/transport/http/handler"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
)

func validDeps() Dependencies {
	return Dependencies{
		AppConfig:        config.AppConfig{BaseURL: "https://short.ly"},
		SwaggerConfig:    config.SwaggerConfig{Enabled: false},
		HealthHandler:    handler.NewHealthHandler(func(context.Context) error { return nil }, func(context.Context) error { return nil }),
		AuthHandler:      handler.NewAuthHandler(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil),
		ProfileHandler:   handler.NewProfileHandler(nil),
		URLHandler:       handler.NewURLHandler("https://short.ly", nil, nil, nil, nil, nil, nil),
		TagHandler:       handler.NewTagHandler(nil, nil),
		AnalyticsHandler: handler.NewAnalyticsHandler(nil),
		AuthMiddleware:   middleware.NewAuthMiddleware(nil, nil),
	}
}

func TestRegister_PanicsOnMissingDependency(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Dependencies)
	}{
		{name: "nil HealthHandler", mutate: func(d *Dependencies) { d.HealthHandler = nil }},
		{name: "nil AuthHandler", mutate: func(d *Dependencies) { d.AuthHandler = nil }},
		{name: "nil ProfileHandler", mutate: func(d *Dependencies) { d.ProfileHandler = nil }},
		{name: "nil URLHandler", mutate: func(d *Dependencies) { d.URLHandler = nil }},
		{name: "nil TagHandler", mutate: func(d *Dependencies) { d.TagHandler = nil }},
		{name: "nil AnalyticsHandler", mutate: func(d *Dependencies) { d.AnalyticsHandler = nil }},
		{name: "nil AuthMiddleware", mutate: func(d *Dependencies) { d.AuthMiddleware = nil }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
			}()
			deps := validDeps()
			tc.mutate(&deps)
			Register(fiber.New(), deps)
		})
	}
}

func TestRegister_RoutePrecedenceAndAuthProtection(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Register(app, validDeps())

	t.Run("/health matches HealthHandler before catch-all /:code", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 from /health, got %d", resp.StatusCode)
		}
	})

	t.Run("protected routes require Authorization header", func(t *testing.T) {
		protectedRoutes := []struct {
			method string
			path   string
		}{
			{http.MethodGet, "/api/v1/users/me"},
			{http.MethodPost, "/api/v1/urls"},
			{http.MethodGet, "/api/v1/urls"},
			{http.MethodGet, "/api/v1/urls/123"},
			{http.MethodPatch, "/api/v1/urls/123"},
			{http.MethodDelete, "/api/v1/urls/123"},
			{http.MethodPost, "/api/v1/tags"},
			{http.MethodGet, "/api/v1/tags"},
			{http.MethodGet, "/api/v1/urls/123/analytics/overview"},
		}

		for _, rt := range protectedRoutes {
			resp, err := app.Test(httptest.NewRequest(rt.method, rt.path, nil))
			if err != nil {
				t.Fatalf("%s %s failed: %v", rt.method, rt.path, err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("%s %s: expected 401 without token, got %d", rt.method, rt.path, resp.StatusCode)
			}
		}
	})
}
