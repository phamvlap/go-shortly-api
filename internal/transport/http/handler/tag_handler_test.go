package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	apptag "github.com/phamvlap/shortly-api/internal/application/tag"
	domaintag "github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type stubTagRepo struct {
	getOrCreateFn func(ctx context.Context, userID uuid.UUID, name string) (*domaintag.Tag, bool, error)
	listByUserFn  func(ctx context.Context, userID uuid.UUID, filter ports.ListTagsFilter) ([]*domaintag.Tag, int64, error)
	findByIDsFn   func(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error)
}

func (s *stubTagRepo) GetOrCreate(ctx context.Context, userID uuid.UUID, name string) (*domaintag.Tag, bool, error) {
	if s.getOrCreateFn != nil {
		return s.getOrCreateFn(ctx, userID, name)
	}
	return nil, false, nil
}

func (s *stubTagRepo) ListByUser(ctx context.Context, userID uuid.UUID, filter ports.ListTagsFilter) ([]*domaintag.Tag, int64, error) {
	if s.listByUserFn != nil {
		return s.listByUserFn(ctx, userID, filter)
	}
	return nil, 0, nil
}

func (s *stubTagRepo) FindByIDsAndUser(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error) {
	if s.findByIDsFn != nil {
		return s.findByIDsFn(ctx, userID, ids)
	}
	return nil, nil
}

func newTagTestApp(userID uuid.UUID, h *TagHandler) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middleware.AuthContextKey, ports.Principal{UserID: userID})
		return c.Next()
	})
	app.Post("/api/v1/tags", h.CreateTag)
	app.Get("/api/v1/tags", h.ListTags)
	return app
}

func TestTagHandler_CreateTag(t *testing.T) {
	userID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	t.Run("returns 201 Created when tag is newly created", func(t *testing.T) {
		tagID := uuid.New()
		repo := &stubTagRepo{
			getOrCreateFn: func(_ context.Context, uid uuid.UUID, name string) (*domaintag.Tag, bool, error) {
				return &domaintag.Tag{
					ID:        tagID,
					UserID:    uid,
					Name:      name,
					CreatedAt: now,
					UpdatedAt: now,
				}, true, nil
			},
		}
		h := NewTagHandler(apptag.NewGetOrCreateTagUseCase(repo), apptag.NewListTagsUseCase(repo))
		app := newTagTestApp(userID, h)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/tags", strings.NewReader(`{"name":"marketing"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		var body response.TagResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.ID != tagID || body.Name != "marketing" {
			t.Fatalf("unexpected body: %+v", body)
		}
	})

	t.Run("returns 200 OK when tag already exists", func(t *testing.T) {
		tagID := uuid.New()
		repo := &stubTagRepo{
			getOrCreateFn: func(_ context.Context, uid uuid.UUID, _ string) (*domaintag.Tag, bool, error) {
				return &domaintag.Tag{
					ID:        tagID,
					UserID:    uid,
					Name:      "Marketing",
					CreatedAt: now,
					UpdatedAt: now,
				}, false, nil
			},
		}
		h := NewTagHandler(apptag.NewGetOrCreateTagUseCase(repo), apptag.NewListTagsUseCase(repo))
		app := newTagTestApp(userID, h)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/tags", strings.NewReader(`{"name":"marketing"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var body response.TagResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.ID != tagID || body.Name != "Marketing" {
			t.Fatalf("unexpected body: %+v", body)
		}
	})

	t.Run("returns 400 Bad Request for empty tag name", func(t *testing.T) {
		repo := &stubTagRepo{}
		h := NewTagHandler(apptag.NewGetOrCreateTagUseCase(repo), apptag.NewListTagsUseCase(repo))
		app := newTagTestApp(userID, h)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/tags", strings.NewReader(`{"name":"   "}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})
}

func TestTagHandler_ListTags(t *testing.T) {
	userID := uuid.New()

	t.Run("returns paginated tags and preserves has_urls filter in pagination links", func(t *testing.T) {
		var capturedFilter ports.ListTagsFilter
		tagID := uuid.New()
		now := time.Now().UTC().Truncate(time.Second)
		repo := &stubTagRepo{
			listByUserFn: func(_ context.Context, uid uuid.UUID, filter ports.ListTagsFilter) ([]*domaintag.Tag, int64, error) {
				capturedFilter = filter
				return []*domaintag.Tag{
					{ID: tagID, UserID: uid, Name: "marketing", CreatedAt: now, UpdatedAt: now},
				}, 3, nil
			},
		}
		h := NewTagHandler(apptag.NewGetOrCreateTagUseCase(repo), apptag.NewListTagsUseCase(repo))
		app := newTagTestApp(userID, h)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/tags?page=2&page_size=1&has_urls=true", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		if !capturedFilter.HasURLsOnly || capturedFilter.Offset != 1 || capturedFilter.Limit != 1 {
			t.Fatalf("unexpected filter: %+v", capturedFilter)
		}

		var body response.PaginatedListTagResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if len(body.Items) != 1 || body.Items[0].ID != tagID || body.Items[0].Name != "marketing" {
			t.Fatalf("unexpected items: %+v", body.Items)
		}
		if body.Meta.Page != 2 || body.Meta.PageSize != 1 || body.Meta.TotalItems != 3 || body.Meta.TotalPages != 3 {
			t.Fatalf("unexpected meta: %+v", body.Meta)
		}
		if body.Links.Prev == nil || !strings.Contains(*body.Links.Prev, "has_urls=true") {
			t.Fatalf("expected prev link to preserve has_urls=true, got %v", body.Links.Prev)
		}
		if body.Links.Next == nil || !strings.Contains(*body.Links.Next, "has_urls=true") {
			t.Fatalf("expected next link to preserve has_urls=true, got %v", body.Links.Next)
		}
	})
}
