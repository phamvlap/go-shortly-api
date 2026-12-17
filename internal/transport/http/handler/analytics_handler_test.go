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
	appanalytics "github.com/phamvlap/shortly-api/internal/application/analytics"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domainanalytics "github.com/phamvlap/shortly-api/internal/domain/analytics"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type stubClickRepo struct {
	getOverviewFn func(ctx context.Context, urlID uuid.UUID) (*domainanalytics.Overview, error)
}

func (s *stubClickRepo) RecordBatch(context.Context, []domainanalytics.ClickEvent) error { return nil }
func (s *stubClickRepo) EnsurePartitions(context.Context, time.Time, int) error          { return nil }
func (s *stubClickRepo) GetOverview(ctx context.Context, urlID uuid.UUID) (*domainanalytics.Overview, error) {
	if s.getOverviewFn != nil {
		return s.getOverviewFn(ctx, urlID)
	}
	return domainanalytics.NewOverview(urlID, 0, nil, nil), nil
}

func TestAnalyticsHandler_GetURLOverview(t *testing.T) {
	userID := uuid.New()
	urlID := uuid.New()
	firstAt := time.Date(2026, 12, 1, 10, 15, 30, 0, time.UTC)
	lastAt := time.Date(2026, 12, 17, 14, 0, 0, 0, time.UTC)

	newTestApp := func(urlRepo ports.URLRepository, clickRepo ports.ClickRepository) *fiber.App {
		uc := appanalytics.NewGetOverviewUseCase(urlRepo, clickRepo)
		h := NewAnalyticsHandler(uc)

		withPrincipal := func(next fiber.Handler) fiber.Handler {
			return func(c fiber.Ctx) error {
				if c.Get("X-No-Auth") == "" {
					c.Locals(middleware.AuthContextKey, ports.Principal{UserID: userID})
				}
				return next(c)
			}
		}

		app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		app.Get("/api/v1/urls/:id/analytics/overview", withPrincipal(h.GetURLOverview))
		return app
	}

	t.Run("returns 200 OK with overview metrics", func(t *testing.T) {
		urlRepo := &stubURLRepo{
			getByIDFn: func(_ context.Context, uID, id uuid.UUID) (*domainurl.URL, error) {
				if uID == userID && id == urlID {
					return &domainurl.URL{ID: urlID, UserID: userID}, nil
				}
				return nil, domainurl.ErrURLNotFound
			},
		}
		clickRepo := &stubClickRepo{
			getOverviewFn: func(_ context.Context, id uuid.UUID) (*domainanalytics.Overview, error) {
				return domainanalytics.NewOverview(id, 42, &firstAt, &lastAt), nil
			},
		}

		app := newTestApp(urlRepo, clickRepo)
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/urls/"+urlID.String()+"/analytics/overview", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}

		var body response.GetURLAnalyticsOverviewResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.URLID != urlID || body.TotalClicks != 42 {
			t.Fatalf("unexpected body: %+v", body)
		}
		if body.FirstClickEventOccurredAt == nil || !body.FirstClickEventOccurredAt.Equal(firstAt) {
			t.Fatalf("unexpected first_click_event_occurred_at: %v", body.FirstClickEventOccurredAt)
		}
		if body.LastClickEventOccurredAt == nil || !body.LastClickEventOccurredAt.Equal(lastAt) {
			t.Fatalf("unexpected last_click_event_occurred_at: %v", body.LastClickEventOccurredAt)
		}
	})

	t.Run("returns 200 OK with zero clicks and explicit null timestamps", func(t *testing.T) {
		urlRepo := &stubURLRepo{
			getByIDFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return &domainurl.URL{ID: urlID, UserID: userID}, nil
			},
		}
		clickRepo := &stubClickRepo{}

		app := newTestApp(urlRepo, clickRepo)
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/urls/"+urlID.String()+"/analytics/overview", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}

		var raw map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if raw["url_id"] != urlID.String() {
			t.Fatalf("expected url_id %s, got %v", urlID, raw["url_id"])
		}
		if raw["total_clicks"] != float64(0) {
			t.Fatalf("expected total_clicks 0, got %v", raw["total_clicks"])
		}
		if val, exists := raw["first_click_event_occurred_at"]; !exists || val != nil {
			t.Fatalf("expected explicit null first_click_event_occurred_at, got exists=%v val=%v", exists, val)
		}
		if val, exists := raw["last_click_event_occurred_at"]; !exists || val != nil {
			t.Fatalf("expected explicit null last_click_event_occurred_at, got exists=%v val=%v", exists, val)
		}
	})

	t.Run("returns 400 on invalid URL ID", func(t *testing.T) {
		app := newTestApp(&stubURLRepo{}, &stubClickRepo{})
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/urls/not-a-uuid/analytics/overview", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 401 when auth principal is missing", func(t *testing.T) {
		app := newTestApp(&stubURLRepo{}, &stubClickRepo{})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/urls/"+urlID.String()+"/analytics/overview", nil)
		req.Header.Set("X-No-Auth", "1")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 404 when URL is not found or not owned", func(t *testing.T) {
		app := newTestApp(&stubURLRepo{}, &stubClickRepo{})
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/urls/"+urlID.String()+"/analytics/overview", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", resp.StatusCode)
		}
	})

	t.Run("returns 500 on unexpected repository error", func(t *testing.T) {
		urlRepo := &stubURLRepo{
			getByIDFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return &domainurl.URL{ID: urlID, UserID: userID}, nil
			},
		}
		clickRepo := &stubClickRepo{
			getOverviewFn: func(context.Context, uuid.UUID) (*domainanalytics.Overview, error) {
				return nil, errors.New("connection reset")
			},
		}

		app := newTestApp(urlRepo, clickRepo)
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/urls/"+urlID.String()+"/analytics/overview", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", resp.StatusCode)
		}
	})
}
