package analytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domainanalytics "github.com/phamvlap/shortly-api/internal/domain/analytics"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

type stubURLRepo struct {
	getByIDFn func(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error)
}

func (s *stubURLRepo) Save(context.Context, *domainurl.URL) error { return nil }
func (s *stubURLRepo) List(context.Context, uuid.UUID, ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
	return nil, 0, nil
}
func (s *stubURLRepo) GetByID(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*domainurl.URL, error) {
	if s.getByIDFn != nil {
		return s.getByIDFn(ctx, userID, urlID)
	}
	return nil, domainurl.ErrNotFound
}
func (s *stubURLRepo) GetByIDForUpdate(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
	return nil, domainurl.ErrNotFound
}
func (s *stubURLRepo) Update(context.Context, *domainurl.URL, bool) error { return nil }
func (s *stubURLRepo) Delete(context.Context, uuid.UUID, uuid.UUID) (string, error) {
	return "", domainurl.ErrNotFound
}
func (s *stubURLRepo) GetByShortCode(context.Context, string) (*domainurl.URL, error) {
	return nil, domainurl.ErrNotFound
}

type stubClickRepo struct {
	called        bool
	lastURLID     uuid.UUID
	getOverviewFn func(ctx context.Context, urlID uuid.UUID) (*domainanalytics.Overview, error)
}

func (s *stubClickRepo) RecordBatch(context.Context, []domainanalytics.ClickEvent) error { return nil }
func (s *stubClickRepo) EnsurePartitions(context.Context, time.Time, int) error          { return nil }
func (s *stubClickRepo) GetOverview(ctx context.Context, urlID uuid.UUID) (*domainanalytics.Overview, error) {
	s.called = true
	s.lastURLID = urlID
	if s.getOverviewFn != nil {
		return s.getOverviewFn(ctx, urlID)
	}
	return domainanalytics.NewOverview(urlID, 0, nil, nil), nil
}

func TestGetOverviewUseCase_Execute(t *testing.T) {
	userID := uuid.New()
	urlID := uuid.New()
	firstAt := time.Date(2026, 12, 1, 10, 15, 30, 0, time.UTC)
	lastAt := time.Date(2026, 12, 17, 14, 0, 0, 0, time.UTC)

	t.Run("returns overview for owned URL with clicks", func(t *testing.T) {
		urlRepo := &stubURLRepo{
			getByIDFn: func(_ context.Context, uID, id uuid.UUID) (*domainurl.URL, error) {
				if uID != userID || id != urlID {
					t.Fatalf("unexpected GetByID args: (%s, %s)", uID, id)
				}
				return &domainurl.URL{ID: urlID, UserID: userID}, nil
			},
		}
		clickRepo := &stubClickRepo{
			getOverviewFn: func(_ context.Context, id uuid.UUID) (*domainanalytics.Overview, error) {
				return domainanalytics.NewOverview(id, 42, &firstAt, &lastAt), nil
			},
		}

		uc := NewGetOverviewUseCase(urlRepo, clickRepo)
		got, err := uc.Execute(context.Background(), GetOverviewInput{UserID: userID, URLID: urlID})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !clickRepo.called || clickRepo.lastURLID != urlID {
			t.Fatalf("expected clickRepo.GetOverview(%s) to be called", urlID)
		}
		if got.URLID != urlID || got.TotalClicks != 42 {
			t.Fatalf("unexpected overview: %+v", got)
		}
		if got.FirstClickEventOccurredAt == nil || !got.FirstClickEventOccurredAt.Equal(firstAt) {
			t.Fatalf("unexpected first click timestamp: %v", got.FirstClickEventOccurredAt)
		}
		if got.LastClickEventOccurredAt == nil || !got.LastClickEventOccurredAt.Equal(lastAt) {
			t.Fatalf("unexpected last click timestamp: %v", got.LastClickEventOccurredAt)
		}
	})

	t.Run("returns zero overview with nil timestamps for owned URL without clicks", func(t *testing.T) {
		urlRepo := &stubURLRepo{
			getByIDFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return &domainurl.URL{ID: urlID, UserID: userID}, nil
			},
		}
		clickRepo := &stubClickRepo{}

		uc := NewGetOverviewUseCase(urlRepo, clickRepo)
		got, err := uc.Execute(context.Background(), GetOverviewInput{UserID: userID, URLID: urlID})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.TotalClicks != 0 || got.FirstClickEventOccurredAt != nil || got.LastClickEventOccurredAt != nil {
			t.Fatalf("expected zero overview, got %+v", got)
		}
	})

	t.Run("returns ErrNotFound and skips analytics query when URL is missing or not owned", func(t *testing.T) {
		urlRepo := &stubURLRepo{
			getByIDFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return nil, domainurl.ErrNotFound
			},
		}
		clickRepo := &stubClickRepo{}

		uc := NewGetOverviewUseCase(urlRepo, clickRepo)
		got, err := uc.Execute(context.Background(), GetOverviewInput{UserID: userID, URLID: urlID})
		if !errors.Is(err, domainurl.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
		if got != nil {
			t.Fatalf("expected nil overview on error, got %+v", got)
		}
		if clickRepo.called {
			t.Fatalf("expected clickRepo.GetOverview not to be called when ownership check fails")
		}
	})

	t.Run("propagates click repository error", func(t *testing.T) {
		dbErr := errors.New("db timeout")
		urlRepo := &stubURLRepo{
			getByIDFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
				return &domainurl.URL{ID: urlID, UserID: userID}, nil
			},
		}
		clickRepo := &stubClickRepo{
			getOverviewFn: func(context.Context, uuid.UUID) (*domainanalytics.Overview, error) {
				return nil, dbErr
			},
		}

		uc := NewGetOverviewUseCase(urlRepo, clickRepo)
		_, err := uc.Execute(context.Background(), GetOverviewInput{UserID: userID, URLID: urlID})
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
	})
}
