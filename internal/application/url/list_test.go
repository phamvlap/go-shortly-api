package url

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

func TestListURLsUseCase_Execute_SanitizesPagination(t *testing.T) {
	userID := uuid.New()

	cases := []struct {
		name       string
		page       int
		pageSize   int
		wantOffset int
		wantLimit  int
	}{
		{
			name:       "negative page and zero page size default safely",
			page:       -3,
			pageSize:   0,
			wantOffset: 0,
			wantLimit:  pagination.DefaultPageSize,
		},
		{
			name:       "excessive page size is clamped to max",
			page:       2,
			pageSize:   500,
			wantOffset: pagination.MaxPageSize,
			wantLimit:  pagination.MaxPageSize,
		},
		{
			name:       "valid page and page size compute offset",
			page:       3,
			pageSize:   20,
			wantOffset: 40,
			wantLimit:  20,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotOffset, gotLimit int
			repo := &stubURLRepository{
				listFn: func(_ context.Context, gotUserID uuid.UUID, offset int, limit int) ([]*domainurl.URL, int64, error) {
					if gotUserID != userID {
						t.Fatalf("expected userID %s, got %s", userID, gotUserID)
					}
					gotOffset = offset
					gotLimit = limit
					return []*domainurl.URL{}, 0, nil
				},
			}

			uc := NewListURLsUseCase(repo)
			_, _, err := uc.Execute(context.Background(), ListURLsInput{
				UserID:   userID,
				Page:     tc.page,
				PageSize: tc.pageSize,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotOffset != tc.wantOffset || gotLimit != tc.wantLimit {
				t.Fatalf("got (offset=%d, limit=%d), want (offset=%d, limit=%d)", gotOffset, gotLimit, tc.wantOffset, tc.wantLimit)
			}
		})
	}
}

func TestListURLsUseCase_Execute_ResultsAndError(t *testing.T) {
	userID := uuid.New()

	t.Run("returns items and total from repository", func(t *testing.T) {
		expected := []*domainurl.URL{
			{ID: uuid.New(), UserID: userID, ShortCode: "aaa1111", OriginalURL: "https://a.example.com"},
		}
		repo := &stubURLRepository{
			listFn: func(context.Context, uuid.UUID, int, int) ([]*domainurl.URL, int64, error) {
				return expected, 42, nil
			},
		}
		items, total, err := NewListURLsUseCase(repo).Execute(context.Background(), ListURLsInput{UserID: userID, Page: 1, PageSize: 10})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(items) != 1 || items[0].ShortCode != "aaa1111" || total != 42 {
			t.Fatalf("unexpected result: items=%+v total=%d", items, total)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		dbErr := errors.New("db query failed")
		repo := &stubURLRepository{
			listFn: func(context.Context, uuid.UUID, int, int) ([]*domainurl.URL, int64, error) {
				return nil, 0, dbErr
			},
		}
		items, total, err := NewListURLsUseCase(repo).Execute(context.Background(), ListURLsInput{UserID: userID, Page: 1, PageSize: 10})
		if !errors.Is(err, dbErr) || items != nil || total != 0 {
			t.Fatalf("expected (nil, 0, %v), got (%v, %d, %v)", dbErr, items, total, err)
		}
	})
}
