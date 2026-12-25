package url

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	domaintag "github.com/phamvlap/shortly-api/internal/domain/tag"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

func TestUpdateURLUseCase_Execute(t *testing.T) {
	userID := uuid.New()
	urlID := uuid.New()
	oldTitle := "Old Title"
	oldExp := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	oldTagID := uuid.New()

	baseEntity := func() *domainurl.URL {
		titleCopy := oldTitle
		expCopy := oldExp
		return &domainurl.URL{
			ID:          urlID,
			UserID:      userID,
			ShortCode:   "abc1234",
			OriginalURL: "https://example.com/old",
			Title:       &titleCopy,
			Status:      domainurl.StatusActive,
			Tags:        []domainurl.URLTag{{ID: oldTagID, Name: "old"}},
			ExpiresAt:   &expCopy,
		}
	}

	t.Run("updates all provided fields, replaces tags, and invalidates cache after commit", func(t *testing.T) {
		newURL := "https://example.com/new"
		newTitle := "  New Title  "
		newStatus := domainurl.StatusDisabled
		newExp := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Second)
		newTagID := uuid.New()

		var replacedTags bool
		urlRepo := &stubURLRepository{
			getByIDForUpdateFn: func(_ context.Context, uid, id uuid.UUID) (*domainurl.URL, error) {
				if uid != userID || id != urlID {
					return nil, domainurl.ErrNotFound
				}
				return baseEntity(), nil
			},
			updateFn: func(_ context.Context, entity *domainurl.URL, replaceTags bool) error {
				replacedTags = replaceTags
				return nil
			},
		}
		tagRepo := &stubTagRepository{
			findByIDsFn: func(_ context.Context, uid uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error) {
				return []*domaintag.Tag{{ID: newTagID, UserID: uid, Name: "marketing"}}, nil
			},
		}
		cache := &stubURLCache{}

		uc := NewUpdateURLUseCase(&stubTxManager{}, urlRepo, tagRepo, cache, "short.ly")
		got, err := uc.Execute(context.Background(), UpdateURLInput{
			UserID:       userID,
			URLID:        urlID,
			OriginalURL:  &newURL,
			TitleSet:     true,
			Title:        &newTitle,
			Status:       &newStatus,
			ExpiresAtSet: true,
			ExpiresAt:    &newExp,
			TagIDsSet:    true,
			TagIDs:       []uuid.UUID{newTagID},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !replacedTags {
			t.Fatal("expected replaceTags=true")
		}
		if got.OriginalURL != newURL || got.Title == nil || *got.Title != "New Title" ||
			got.Status != domainurl.StatusDisabled || got.ExpiresAt == nil || !got.ExpiresAt.Equal(newExp) ||
			len(got.Tags) != 1 || got.Tags[0].ID != newTagID {
			t.Fatalf("unexpected updated entity: %+v", got)
		}
		if len(cache.deletedCodes) != 1 || cache.deletedCodes[0] != "abc1234" {
			t.Fatalf("expected cache eviction for abc1234, got %v", cache.deletedCodes)
		}
	})

	t.Run("partial update clears title, expires_at, and tags without touching original_url or status", func(t *testing.T) {
		var replacedTags bool
		urlRepo := &stubURLRepository{
			getByIDForUpdateFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return baseEntity(), nil
			},
			updateFn: func(_ context.Context, _ *domainurl.URL, replaceTags bool) error {
				replacedTags = replaceTags
				return nil
			},
		}
		cache := &stubURLCache{}

		uc := NewUpdateURLUseCase(&stubTxManager{}, urlRepo, &stubTagRepository{}, cache)
		got, err := uc.Execute(context.Background(), UpdateURLInput{
			UserID:       userID,
			URLID:        urlID,
			TitleSet:     true,
			Title:        nil,
			ExpiresAtSet: true,
			ExpiresAt:    nil,
			TagIDsSet:    true,
			TagIDs:       []uuid.UUID{},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !replacedTags {
			t.Fatal("expected replaceTags=true")
		}
		if got.OriginalURL != "https://example.com/old" || got.Status != domainurl.StatusActive {
			t.Fatalf("expected unchanged original_url and status, got %+v", got)
		}
		if got.Title != nil || got.ExpiresAt != nil || len(got.Tags) != 0 {
			t.Fatalf("expected cleared title, expires_at, and tags, got %+v", got)
		}
		if len(cache.deletedCodes) != 1 || cache.deletedCodes[0] != "abc1234" {
			t.Fatalf("expected cache eviction, got %v", cache.deletedCodes)
		}
	})

	t.Run("does not replace tags when TagIDsSet is false", func(t *testing.T) {
		var replacedTags bool
		urlRepo := &stubURLRepository{
			getByIDForUpdateFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return baseEntity(), nil
			},
			updateFn: func(_ context.Context, _ *domainurl.URL, replaceTags bool) error {
				replacedTags = replaceTags
				return nil
			},
		}
		newStatus := domainurl.StatusDisabled
		uc := NewUpdateURLUseCase(&stubTxManager{}, urlRepo, &stubTagRepository{}, &stubURLCache{})
		got, err := uc.Execute(context.Background(), UpdateURLInput{
			UserID: userID,
			URLID:  urlID,
			Status: &newStatus,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if replacedTags {
			t.Fatal("expected replaceTags=false when TagIDsSet is false")
		}
		if len(got.Tags) != 1 || got.Tags[0].ID != oldTagID {
			t.Fatalf("expected existing tags preserved, got %+v", got.Tags)
		}
	})

	t.Run("returns ErrNotFound without touching cache when URL is missing or not owned", func(t *testing.T) {
		urlRepo := &stubURLRepository{
			getByIDForUpdateFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return nil, domainurl.ErrNotFound
			},
		}
		cache := &stubURLCache{}
		uc := NewUpdateURLUseCase(&stubTxManager{}, urlRepo, &stubTagRepository{}, cache)

		_, err := uc.Execute(context.Background(), UpdateURLInput{
			UserID: userID,
			URLID:  urlID,
		})
		if !errors.Is(err, domainurl.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
		if len(cache.deletedCodes) != 0 {
			t.Fatalf("expected no cache eviction on error, got %v", cache.deletedCodes)
		}
	})

	t.Run("rejects invalid status, self-referencing URL, past expires_at, and non-owned tag_ids", func(t *testing.T) {
		urlRepo := &stubURLRepository{
			getByIDForUpdateFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return baseEntity(), nil
			},
		}
		cache := &stubURLCache{}
		uc := NewUpdateURLUseCase(&stubTxManager{}, urlRepo, &stubTagRepository{}, cache, "short.ly")

		badStatus := domainurl.Status("expired")
		if _, err := uc.Execute(context.Background(), UpdateURLInput{UserID: userID, URLID: urlID, Status: &badStatus}); !errors.Is(err, domainurl.ErrInvalidStatus) {
			t.Fatalf("expected ErrInvalidStatus, got %v", err)
		}

		selfURL := "https://short.ly/abc"
		if _, err := uc.Execute(context.Background(), UpdateURLInput{UserID: userID, URLID: urlID, OriginalURL: &selfURL}); !errors.Is(err, domainurl.ErrInvalidOriginalURL) {
			t.Fatalf("expected ErrInvalidOriginalURL, got %v", err)
		}

		past := time.Now().UTC().Add(-time.Minute)
		if _, err := uc.Execute(context.Background(), UpdateURLInput{UserID: userID, URLID: urlID, ExpiresAtSet: true, ExpiresAt: &past}); !errors.Is(err, domainurl.ErrInvalidExpiresAt) {
			t.Fatalf("expected ErrInvalidExpiresAt, got %v", err)
		}

		if _, err := uc.Execute(context.Background(), UpdateURLInput{UserID: userID, URLID: urlID, TagIDsSet: true, TagIDs: []uuid.UUID{uuid.New()}}); !errors.Is(err, domainurl.ErrInvalidTagIDs) {
			t.Fatalf("expected ErrInvalidTagIDs, got %v", err)
		}

		if len(cache.deletedCodes) != 0 {
			t.Fatalf("expected no cache eviction on validation failures, got %v", cache.deletedCodes)
		}
	})

	t.Run("succeeds even if cache invalidation fails", func(t *testing.T) {
		urlRepo := &stubURLRepository{
			getByIDForUpdateFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return baseEntity(), nil
			},
		}
		cache := &stubURLCache{deleteErr: errors.New("redis down")}
		uc := NewUpdateURLUseCase(&stubTxManager{}, urlRepo, &stubTagRepository{}, cache)

		if _, err := uc.Execute(context.Background(), UpdateURLInput{UserID: userID, URLID: urlID}); err != nil {
			t.Fatalf("expected nil error when cache delete fails, got %v", err)
		}
		if len(cache.deletedCodes) != 1 {
			t.Fatalf("expected cache eviction attempt, got %v", cache.deletedCodes)
		}
	})
}
