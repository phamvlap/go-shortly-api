package url

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

type stubURLRepository struct {
	saveFn             func(ctx context.Context, entity *domainurl.URL) error
	listFn             func(ctx context.Context, userID uuid.UUID, filter ports.ListURLsFilter) ([]*domainurl.URL, int64, error)
	getByIDFn          func(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error)
	getByIDForUpdateFn func(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error)
	updateFn           func(ctx context.Context, entity *domainurl.URL, replaceTags bool) error
	deleteFn           func(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (string, error)
	resolveFn          func(ctx context.Context, shortCode string) (*domainurl.URL, error)
}

func (s *stubURLRepository) Save(ctx context.Context, entity *domainurl.URL) error {
	if s.saveFn != nil {
		return s.saveFn(ctx, entity)
	}
	return nil
}
func (s *stubURLRepository) List(ctx context.Context, userID uuid.UUID, filter ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
	if s.listFn != nil {
		return s.listFn(ctx, userID, filter)
	}
	return nil, 0, nil
}
func (s *stubURLRepository) GetByID(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error) {
	if s.getByIDFn != nil {
		return s.getByIDFn(ctx, userID, urlID)
	}
	return nil, nil
}
func (s *stubURLRepository) GetByIDForUpdate(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error) {
	if s.getByIDForUpdateFn != nil {
		return s.getByIDForUpdateFn(ctx, userID, urlID)
	}
	return nil, nil
}
func (s *stubURLRepository) Update(ctx context.Context, entity *domainurl.URL, replaceTags bool) error {
	if s.updateFn != nil {
		return s.updateFn(ctx, entity, replaceTags)
	}
	return nil
}
func (s *stubURLRepository) Delete(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (string, error) {
	return s.deleteFn(ctx, userID, urlID)
}
func (s *stubURLRepository) GetByShortCode(ctx context.Context, shortCode string) (*domainurl.URL, error) {
	if s.resolveFn != nil {
		return s.resolveFn(ctx, shortCode)
	}
	return nil, nil
}

type stubURLCache struct {
	deletedCodes []string
	deleteErr    error
}

func (s *stubURLCache) Get(context.Context, string) (*domainurl.URL, ports.CacheResult, error) {
	return nil, ports.CacheMiss, nil
}
func (s *stubURLCache) Set(context.Context, string, *domainurl.URL, time.Duration) error { return nil }
func (s *stubURLCache) SetNotFound(context.Context, string, time.Duration) error         { return nil }
func (s *stubURLCache) Delete(_ context.Context, shortCode string) error {
	s.deletedCodes = append(s.deletedCodes, shortCode)
	return s.deleteErr
}
func (s *stubURLCache) Close() {}

func TestDeleteURLUseCase_Execute(t *testing.T) {
	userID := uuid.New()
	urlID := uuid.New()

	t.Run("deletes from repository and invalidates cache", func(t *testing.T) {
		repo := &stubURLRepository{
			deleteFn: func(_ context.Context, gotUserID, gotURLID uuid.UUID) (string, error) {
				if gotUserID != userID || gotURLID != urlID {
					t.Fatalf("unexpected ids: got (%s, %s), want (%s, %s)", gotUserID, gotURLID, userID, urlID)
				}
				return "abc1234", nil
			},
		}
		cache := &stubURLCache{}
		uc := NewDeleteURLUseCase(repo, cache)

		if err := uc.Execute(context.Background(), DeleteURLInput{UserID: userID, URLID: urlID}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(cache.deletedCodes) != 1 || cache.deletedCodes[0] != "abc1234" {
			t.Fatalf("expected cache invalidation for abc1234, got %v", cache.deletedCodes)
		}
	})

	t.Run("returns repository error without touching cache", func(t *testing.T) {
		repo := &stubURLRepository{
			deleteFn: func(context.Context, uuid.UUID, uuid.UUID) (string, error) {
				return "", domainurl.ErrNotFound
			},
		}
		cache := &stubURLCache{}
		uc := NewDeleteURLUseCase(repo, cache)

		err := uc.Execute(context.Background(), DeleteURLInput{UserID: userID, URLID: urlID})
		if !errors.Is(err, domainurl.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}

		if len(cache.deletedCodes) != 0 {
			t.Fatalf("expected no cache invalidation on repo error, got %v", cache.deletedCodes)
		}
	})

	t.Run("succeeds even if cache invalidation fails", func(t *testing.T) {
		repo := &stubURLRepository{
			deleteFn: func(context.Context, uuid.UUID, uuid.UUID) (string, error) {
				return "abc1234", nil
			},
		}
		cache := &stubURLCache{deleteErr: errors.New("redis unavailable")}
		uc := NewDeleteURLUseCase(repo, cache)

		if err := uc.Execute(context.Background(), DeleteURLInput{UserID: userID, URLID: urlID}); err != nil {
			t.Fatalf("expected nil error when cache delete fails, got %v", err)
		}

		if len(cache.deletedCodes) != 1 || cache.deletedCodes[0] != "abc1234" {
			t.Fatalf("expected cache invalidation attempt for abc1234, got %v", cache.deletedCodes)
		}
	})

	t.Run("succeeds with nil cache or empty shortCode", func(t *testing.T) {
		repo := &stubURLRepository{
			deleteFn: func(context.Context, uuid.UUID, uuid.UUID) (string, error) {
				return "abc1234", nil
			},
		}
		if err := NewDeleteURLUseCase(repo, nil).Execute(context.Background(), DeleteURLInput{UserID: userID, URLID: urlID}); err != nil {
			t.Fatalf("expected nil error with nil cache, got %v", err)
		}

		emptyRepo := &stubURLRepository{
			deleteFn: func(context.Context, uuid.UUID, uuid.UUID) (string, error) {
				return "", nil
			},
		}
		cache := &stubURLCache{}
		if err := NewDeleteURLUseCase(emptyRepo, cache).Execute(context.Background(), DeleteURLInput{UserID: userID, URLID: urlID}); err != nil {
			t.Fatalf("expected nil error with empty shortCode, got %v", err)
		}
		if len(cache.deletedCodes) != 0 {
			t.Fatalf("expected cache Delete not to be called for empty shortCode, got %v", cache.deletedCodes)
		}
	})
}
