package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

func TestHealthHandler(t *testing.T) {
	t.Run("Health and Live return 200", func(t *testing.T) {
		h := NewHealthHandler(func(context.Context) error { return nil }, func(context.Context) error { return nil })
		app := fiber.New()
		app.Get("/health", h.Health)
		app.Get("/health/live", h.Live)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var hBody response.HealthResponse
		if err := json.NewDecoder(resp.Body).Decode(&hBody); err != nil || hBody.Status != "healthy" {
			t.Fatalf("unexpected health response: %+v (err=%v)", hBody, err)
		}

		respLive, err := app.Test(httptest.NewRequest(http.MethodGet, "/health/live", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer respLive.Body.Close()
		var lBody response.LiveResponse
		if err := json.NewDecoder(respLive.Body).Decode(&lBody); err != nil || lBody.Status != "alive" || lBody.Timestamp.IsZero() {
			t.Fatalf("unexpected live response: %+v (err=%v)", lBody, err)
		}
	})

	t.Run("Ready reflects dependency status", func(t *testing.T) {
		tests := []struct {
			name       string
			pgErr      error
			redisErr   error
			wantStatus int
			wantState  string
			wantPG     string
			wantRedis  string
		}{
			{name: "all up", wantStatus: 200, wantState: "ready", wantPG: "up", wantRedis: "up"},
			{name: "postgres down", pgErr: errors.New("pg timeout"), wantStatus: 503, wantState: "not ready", wantPG: "down", wantRedis: "up"},
			{name: "redis down", redisErr: errors.New("redis down"), wantStatus: 503, wantState: "not ready", wantPG: "up", wantRedis: "down"},
			{name: "both down", pgErr: errors.New("pg"), redisErr: errors.New("redis"), wantStatus: 503, wantState: "not ready", wantPG: "down", wantRedis: "down"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				var hasDeadline bool
				h := NewHealthHandler(
					func(ctx context.Context) error {
						_, hasDeadline = ctx.Deadline()
						return tc.pgErr
					},
					func(context.Context) error { return tc.redisErr },
				)
				app := fiber.New()
				app.Get("/health/ready", h.Ready)

				resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/health/ready", nil))
				if err != nil {
					t.Fatalf("app.Test failed: %v", err)
				}
				defer resp.Body.Close()

				if resp.StatusCode != tc.wantStatus {
					t.Fatalf("status=%d, want %d", resp.StatusCode, tc.wantStatus)
				}
				if !hasDeadline {
					t.Fatal("expected timeout deadline on health check context")
				}
				var body response.ReadyResponse
				if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
					t.Fatalf("decode failed: %v", err)
				}
				if body.Status != tc.wantState || len(body.Dependencies) != 2 {
					t.Fatalf("unexpected ready body: %+v", body)
				}
				if body.Dependencies[0].Status != tc.wantPG || body.Dependencies[1].Status != tc.wantRedis {
					t.Fatalf("unexpected dep statuses: %+v", body.Dependencies)
				}
			})
		}
	})
}
