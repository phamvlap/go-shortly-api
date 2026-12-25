package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	appurl "github.com/phamvlap/shortly-api/internal/application/url"
	domaintag "github.com/phamvlap/shortly-api/internal/domain/tag"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type stubURLRepo struct {
	saveFn             func(ctx context.Context, entity *domainurl.URL) error
	listFn             func(ctx context.Context, userID uuid.UUID, filter ports.ListURLsFilter) ([]*domainurl.URL, int64, error)
	getByIDFn          func(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error)
	getByIDForUpdateFn func(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error)
	updateFn           func(ctx context.Context, entity *domainurl.URL, replaceTags bool) error
	deleteFn           func(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (string, error)
	resolveFn          func(ctx context.Context, shortCode string) (*domainurl.URL, error)
}

func (s *stubURLRepo) Save(ctx context.Context, entity *domainurl.URL) error {
	if s.saveFn != nil {
		return s.saveFn(ctx, entity)
	}
	return nil
}
func (s *stubURLRepo) List(ctx context.Context, userID uuid.UUID, filter ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
	if s.listFn != nil {
		return s.listFn(ctx, userID, filter)
	}
	return nil, 0, nil
}
func (s *stubURLRepo) GetByID(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error) {
	if s.getByIDFn != nil {
		return s.getByIDFn(ctx, userID, urlID)
	}
	return nil, domainurl.ErrNotFound
}
func (s *stubURLRepo) GetByIDForUpdate(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error) {
	if s.getByIDForUpdateFn != nil {
		return s.getByIDForUpdateFn(ctx, userID, urlID)
	}
	return nil, domainurl.ErrNotFound
}
func (s *stubURLRepo) Update(ctx context.Context, entity *domainurl.URL, replaceTags bool) error {
	if s.updateFn != nil {
		return s.updateFn(ctx, entity, replaceTags)
	}
	return nil
}
func (s *stubURLRepo) Delete(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (string, error) {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, userID, urlID)
	}
	return "", domainurl.ErrNotFound
}
func (s *stubURLRepo) GetByShortCode(ctx context.Context, shortCode string) (*domainurl.URL, error) {
	if s.resolveFn != nil {
		return s.resolveFn(ctx, shortCode)
	}
	return nil, domainurl.ErrNotFound
}

type noopTxManager struct{}

func (noopTxManager) WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type noopURLCache struct{}

func (noopURLCache) Get(context.Context, string) (*domainurl.URL, ports.CacheResult, error) {
	return nil, ports.CacheMiss, nil
}
func (noopURLCache) Set(context.Context, string, *domainurl.URL, time.Duration) error { return nil }
func (noopURLCache) SetNotFound(context.Context, string, time.Duration) error         { return nil }
func (noopURLCache) Delete(context.Context, string) error                             { return nil }
func (noopURLCache) Close()                                                           {}

type captureClickTracker struct {
	events []ports.RawClick
}

func (c *captureClickTracker) Track(ev ports.RawClick) {
	c.events = append(c.events, ev)
}

func TestURLHandler_ResolveURL(t *testing.T) {
	t.Run("redirects with 302 Found, no-store header, and forwards request metadata", func(t *testing.T) {
		repo := &stubURLRepo{
			resolveFn: func(_ context.Context, shortCode string) (*domainurl.URL, error) {
				return &domainurl.URL{
					ID:          uuid.New(),
					ShortCode:   shortCode,
					OriginalURL: "https://example.com/target",
					Status:      domainurl.StatusActive,
				}, nil
			},
		}
		tracker := &captureClickTracker{}
		h := NewURLHandler("  https://short.ly/// ", nil, nil, nil, nil, nil, appurl.NewResolveURLUseCase(repo, noopURLCache{}, tracker))
		app := fiber.New()
		app.Get("/:code", h.ResolveURL)

		req := httptest.NewRequest(http.MethodGet, "/abc1234", nil)
		req.Header.Set("User-Agent", "ShortlyTest/1.0")
		req.Header.Set("Referer", "https://ref.example.com")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusFound {
			t.Fatalf("expected status %d, got %d", http.StatusFound, resp.StatusCode)
		}
		if got := resp.Header.Get("Location"); got != "https://example.com/target" {
			t.Fatalf("expected Location https://example.com/target, got %q", got)
		}
		if got := resp.Header.Get("Cache-Control"); got != "no-store" {
			t.Fatalf("expected Cache-Control no-store, got %q", got)
		}
		if len(tracker.events) != 1 || tracker.events[0].UserAgent != "ShortlyTest/1.0" || tracker.events[0].Referer != "https://ref.example.com" {
			t.Fatalf("expected forwarded headers in click event, got %+v", tracker.events)
		}
	})

	t.Run("skips click tracking on HEAD and prefetch requests while still redirecting", func(t *testing.T) {
		repo := &stubURLRepo{
			resolveFn: func(_ context.Context, shortCode string) (*domainurl.URL, error) {
				return &domainurl.URL{
					ID:          uuid.New(),
					ShortCode:   shortCode,
					OriginalURL: "https://example.com/target",
					Status:      domainurl.StatusActive,
				}, nil
			},
		}
		tracker := &captureClickTracker{}
		h := NewURLHandler("https://short.ly", nil, nil, nil, nil, nil, appurl.NewResolveURLUseCase(repo, noopURLCache{}, tracker))
		app := fiber.New()
		app.Get("/:code", h.ResolveURL)

		cases := []struct {
			name   string
			method string
			header string
			val    string
		}{
			{name: "HEAD request", method: http.MethodHead},
			{name: "Purpose prefetch", method: http.MethodGet, header: "Purpose", val: "prefetch"},
			{name: "Sec-Purpose prefetch", method: http.MethodGet, header: "Sec-Purpose", val: "prefetch;prerender"},
		}

		for _, tc := range cases {
			req := httptest.NewRequest(tc.method, "/abc1234", nil)
			if tc.header != "" {
				req.Header.Set(tc.header, tc.val)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("%s: app.Test failed: %v", tc.name, err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusFound {
				t.Fatalf("%s: expected 302, got %d", tc.name, resp.StatusCode)
			}
		}

		if len(tracker.events) != 0 {
			t.Fatalf("expected 0 click events for HEAD/prefetch requests, got %d", len(tracker.events))
		}
	})

	t.Run("returns 404 plain text when URL is not found", func(t *testing.T) {
		repo := &stubURLRepo{resolveFn: func(context.Context, string) (*domainurl.URL, error) { return nil, domainurl.ErrNotFound }}
		h := NewURLHandler("https://short.ly", nil, nil, nil, nil, nil, appurl.NewResolveURLUseCase(repo, noopURLCache{}, nil))
		app := fiber.New()
		app.Get("/:code", h.ResolveURL)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/missing", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusNotFound || string(body) != "URL not found or has expired" {
			t.Fatalf("got (%d, %q), want (404, URL not found or has expired)", resp.StatusCode, string(body))
		}
	})

	t.Run("returns 500 plain text on unexpected error", func(t *testing.T) {
		repo := &stubURLRepo{resolveFn: func(context.Context, string) (*domainurl.URL, error) { return nil, errors.New("db refused") }}
		h := NewURLHandler("https://short.ly", nil, nil, nil, nil, nil, appurl.NewResolveURLUseCase(repo, noopURLCache{}, nil))
		app := fiber.New()
		app.Get("/:code", h.ResolveURL)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/boom123", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusInternalServerError || string(body) != "Internal server error" {
			t.Fatalf("got (%d, %q), want (500, Internal server error)", resp.StatusCode, string(body))
		}
	})
}

func TestURLHandler_CRUD(t *testing.T) {
	userID := uuid.New()
	urlID := uuid.New()
	tagID := uuid.New()
	title := "Launch Page"
	sample := &domainurl.URL{
		ID:          urlID,
		UserID:      userID,
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
		Title:       &title,
		Status:      domainurl.StatusActive,
		Tags:        []domainurl.URLTag{{ID: tagID, Name: "marketing"}},
	}

	tagRepo := &stubTagRepo{
		findByIDsFn: func(_ context.Context, uid uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error) {
			if uid == userID && len(ids) == 1 && ids[0] == tagID {
				return []*domaintag.Tag{{ID: tagID, UserID: uid, Name: "marketing"}}, nil
			}
			return []*domaintag.Tag{}, nil
		},
	}

	var lastListFilter ports.ListURLsFilter
	repo := &stubURLRepo{
		listFn: func(_ context.Context, _ uuid.UUID, filter ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
			lastListFilter = filter
			return []*domainurl.URL{sample}, 1, nil
		},
		getByIDFn: func(_ context.Context, uID, id uuid.UUID) (*domainurl.URL, error) {
			if uID == userID && id == urlID {
				return sample, nil
			}
			return nil, domainurl.ErrNotFound
		},
		getByIDForUpdateFn: func(_ context.Context, uID, id uuid.UUID) (*domainurl.URL, error) {
			if uID == userID && id == urlID {
				cp := *sample
				return &cp, nil
			}
			return nil, domainurl.ErrNotFound
		},
		deleteFn: func(_ context.Context, uID, id uuid.UUID) (string, error) {
			if uID == userID && id == urlID {
				return sample.ShortCode, nil
			}
			return "", domainurl.ErrNotFound
		},
	}

	h := NewURLHandler(
		"  https://short.ly/// ",
		appurl.NewCreateURLUseCase(noopTxManager{}, repo, tagRepo, "short.ly"),
		appurl.NewListURLsUseCase(repo),
		appurl.NewGetURLDetailsUseCase(repo),
		appurl.NewUpdateURLUseCase(noopTxManager{}, repo, tagRepo, noopURLCache{}, "short.ly"),
		appurl.NewDeleteURLUseCase(repo, noopURLCache{}),
		nil,
	)

	withPrincipal := func(next fiber.Handler) fiber.Handler {
		return func(c fiber.Ctx) error {
			if c.Get("X-No-Auth") == "" {
				c.Locals(middleware.AuthContextKey, ports.Principal{UserID: userID})
			}
			return next(c)
		}
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/urls", withPrincipal(h.CreateURL))
	app.Get("/urls", withPrincipal(h.ListURLs))
	app.Get("/urls/:id", withPrincipal(h.GetURLDetails))
	app.Patch("/urls/:id", withPrincipal(h.UpdateURL))
	app.Delete("/urls/:id", withPrincipal(h.DeleteURL))

	t.Run("CreateURL 201 returns unified URLResponse with title, expires_at and tags, 401 without principal, 400 on invalid URL", func(t *testing.T) {
		futureExp := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
		payload := `{"original_url":"https://example.org/hello","title":"Hello Link","expires_at":"` + futureExp.Format(time.RFC3339) + `","tag_ids":["` + tagID.String() + `"]}`
		req := httptest.NewRequest(http.MethodPost, "/urls", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		var body response.URLResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if !strings.HasPrefix(body.ShortURL, "https://short.ly/") || body.OriginalURL != "https://example.org/hello" ||
			body.Title == nil || *body.Title != "Hello Link" || body.Status != "active" ||
			body.ExpiresAt == nil || !body.ExpiresAt.Equal(futureExp) ||
			len(body.Tags) != 1 || body.Tags[0].ID != tagID || body.Tags[0].Name != "marketing" {
			t.Fatalf("unexpected URLResponse: %+v", body)
		}

		reqUnauth := httptest.NewRequest(http.MethodPost, "/urls", strings.NewReader(`{"original_url":"https://example.org"}`))
		reqUnauth.Header.Set("Content-Type", "application/json")
		reqUnauth.Header.Set("X-No-Auth", "1")
		respUnauth, _ := app.Test(reqUnauth)
		respUnauth.Body.Close()
		if respUnauth.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", respUnauth.StatusCode)
		}

		reqBad := httptest.NewRequest(http.MethodPost, "/urls", strings.NewReader(`{"original_url":"javascript:alert(1)"}`))
		reqBad.Header.Set("Content-Type", "application/json")
		respBad, _ := app.Test(reqBad)
		respBad.Body.Close()
		if respBad.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", respBad.StatusCode)
		}

		reqBadTag := httptest.NewRequest(http.MethodPost, "/urls", strings.NewReader(`{"original_url":"https://example.org","tag_ids":["not-a-uuid"]}`))
		reqBadTag.Header.Set("Content-Type", "application/json")
		respBadTag, err := app.Test(reqBadTag)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer respBadTag.Body.Close()
		if respBadTag.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for non-UUID tag_ids, got %d", respBadTag.StatusCode)
		}
		var errBody response.ErrorResponse
		if err := json.NewDecoder(respBadTag.Body).Decode(&errBody); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if errBody.Code != "validation_failed" || len(errBody.Details) == 0 || errBody.Details[0].Field != "tag_ids" {
			t.Fatalf("expected validation_failed on tag_ids, got %+v", errBody)
		}

		reqBadExp := httptest.NewRequest(http.MethodPost, "/urls", strings.NewReader(`{"original_url":"https://example.org","expires_at":"not-a-date"}`))
		reqBadExp.Header.Set("Content-Type", "application/json")
		respBadExp, _ := app.Test(reqBadExp)
		respBadExp.Body.Close()
		if respBadExp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid expires_at format, got %d", respBadExp.StatusCode)
		}
	})

	t.Run("ListURLs 200 forwards q, status, has_expiration, expiration_status, tag_id, sort and returns 400 on invalid filters", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/urls?page=1&page_size=10&q=launch&status=active&has_expiration=true&expiration_status=expired&tag_id="+tagID.String()+"&sort=created_at:asc", nil))
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		if lastListFilter.Query != "launch" || lastListFilter.Status == nil || *lastListFilter.Status != domainurl.StatusActive ||
			lastListFilter.HasExpiration == nil || !*lastListFilter.HasExpiration ||
			lastListFilter.ExpirationStatus != "expired" ||
			lastListFilter.TagID == nil || *lastListFilter.TagID != tagID || lastListFilter.Sort != "created_at:asc" {
			t.Fatalf("unexpected list filter: %+v", lastListFilter)
		}
		var page pagination.PageNumberResponse[*response.URLResponse]
		if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if len(page.Items) != 1 || page.Items[0].ShortURL != "https://short.ly/abc1234" || page.Items[0].Title == nil || *page.Items[0].Title != title || len(page.Items[0].Tags) != 1 || page.Meta.TotalItems != 1 {
			t.Fatalf("unexpected paginated response: %+v", page)
		}

		for _, badQuery := range []string{
			"/urls?tag_id=not-a-uuid",
			"/urls?status=expired",
			"/urls?expiration_status=invalid",
			"/urls?sort=unknown:asc",
		} {
			r, _ := app.Test(httptest.NewRequest(http.MethodGet, badQuery, nil))
			r.Body.Close()
			if r.StatusCode != http.StatusBadRequest {
				t.Fatalf("%s: expected 400, got %d", badQuery, r.StatusCode)
			}
		}
	})

	t.Run("GetURLDetails 200, 400 invalid UUID, 404 not found", func(t *testing.T) {
		resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/urls/"+urlID.String(), nil))
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var details response.URLResponse
		if err := json.NewDecoder(resp.Body).Decode(&details); err != nil || details.ShortURL != "https://short.ly/abc1234" || details.Title == nil || *details.Title != title || len(details.Tags) != 1 {
			t.Fatalf("unexpected details response: %+v (err=%v)", details, err)
		}

		respBad, _ := app.Test(httptest.NewRequest(http.MethodGet, "/urls/not-a-uuid", nil))
		respBad.Body.Close()
		if respBad.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", respBad.StatusCode)
		}

		respMiss, _ := app.Test(httptest.NewRequest(http.MethodGet, "/urls/"+uuid.NewString(), nil))
		respMiss.Body.Close()
		if respMiss.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", respMiss.StatusCode)
		}
	})

	t.Run("DeleteURL 204, 400 invalid UUID, 404 not found", func(t *testing.T) {
		resp, _ := app.Test(httptest.NewRequest(http.MethodDelete, "/urls/"+urlID.String(), nil))
		resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("expected 204, got %d", resp.StatusCode)
		}

		respBad, _ := app.Test(httptest.NewRequest(http.MethodDelete, "/urls/bad-id", nil))
		respBad.Body.Close()
		if respBad.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", respBad.StatusCode)
		}

		respMiss, _ := app.Test(httptest.NewRequest(http.MethodDelete, "/urls/"+uuid.NewString(), nil))
		respMiss.Body.Close()
		if respMiss.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", respMiss.StatusCode)
		}
	})

	t.Run("UpdateURL 200 partial update and clears nullable fields, 400 on invalid inputs, 404 on missing", func(t *testing.T) {
		patchJSON := func(path, payload string) *http.Response {
			req := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			return resp
		}

		resp := patchJSON("/urls/"+urlID.String(), `{"original_url":"https://example.org/v2","title":null,"status":"disabled","expires_at":null,"tag_ids":[]}`)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var updated response.URLResponse
		if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if updated.OriginalURL != "https://example.org/v2" || updated.Title != nil || updated.Status != "disabled" || updated.ExpiresAt != nil || len(updated.Tags) != 0 {
			t.Fatalf("unexpected updated response: %+v", updated)
		}

		for _, tc := range []struct {
			name    string
			path    string
			payload string
			status  int
		}{
			{name: "invalid URL ID", path: "/urls/bad-id", payload: `{}`, status: http.StatusBadRequest},
			{name: "null original_url", path: "/urls/" + urlID.String(), payload: `{"original_url":null}`, status: http.StatusBadRequest},
			{name: "null status", path: "/urls/" + urlID.String(), payload: `{"status":null}`, status: http.StatusBadRequest},
			{name: "null tag_ids", path: "/urls/" + urlID.String(), payload: `{"tag_ids":null}`, status: http.StatusBadRequest},
			{name: "invalid tag UUID", path: "/urls/" + urlID.String(), payload: `{"tag_ids":["not-a-uuid"]}`, status: http.StatusBadRequest},
			{name: "not found", path: "/urls/" + uuid.NewString(), payload: `{"status":"disabled"}`, status: http.StatusNotFound},
		} {
			r := patchJSON(tc.path, tc.payload)
			r.Body.Close()
			if r.StatusCode != tc.status {
				t.Fatalf("%s: expected %d, got %d", tc.name, tc.status, r.StatusCode)
			}
		}
	})
}
