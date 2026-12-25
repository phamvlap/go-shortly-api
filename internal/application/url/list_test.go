package url

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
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
			var gotFilter ports.ListURLsFilter
			repo := &stubURLRepository{
				listFn: func(_ context.Context, gotUserID uuid.UUID, filter ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
					if gotUserID != userID {
						t.Fatalf("expected userID %s, got %s", userID, gotUserID)
					}
					gotFilter = filter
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
			if gotFilter.Offset != tc.wantOffset || gotFilter.Limit != tc.wantLimit {
				t.Fatalf("got (offset=%d, limit=%d), want (offset=%d, limit=%d)", gotFilter.Offset, gotFilter.Limit, tc.wantOffset, tc.wantLimit)
			}
			if gotFilter.Sort != SortCreatedAtDesc {
				t.Fatalf("expected default sort %q, got %q", SortCreatedAtDesc, gotFilter.Sort)
			}
		})
	}
}

func TestListURLsUseCase_Execute_FiltersAndValidation(t *testing.T) {
	userID := uuid.New()

	t.Run("forwards trimmed query, domain status, has_expiration, expiration_status, tag_id, and sort", func(t *testing.T) {
		tagID := uuid.New()
		hasExp := true
		var gotFilter ports.ListURLsFilter
		repo := &stubURLRepository{
			listFn: func(_ context.Context, _ uuid.UUID, filter ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
				gotFilter = filter
				return []*domainurl.URL{}, 0, nil
			},
		}

		_, _, err := NewListURLsUseCase(repo).Execute(context.Background(), ListURLsInput{
			UserID:           userID,
			Query:            "  launch  ",
			Status:           "  DISABLED ",
			HasExpiration:    &hasExp,
			ExpirationStatus: "  ACTIVE ",
			TagID:            &tagID,
			Sort:             " UPDATED_AT:DESC ",
			Page:             1,
			PageSize:         10,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotFilter.Query != "launch" || gotFilter.Status == nil || *gotFilter.Status != domainurl.StatusDisabled ||
			gotFilter.HasExpiration == nil || !*gotFilter.HasExpiration ||
			gotFilter.ExpirationStatus != ExpirationStatusActive ||
			gotFilter.TagID == nil || *gotFilter.TagID != tagID || gotFilter.Sort != SortUpdatedAtDesc {
			t.Fatalf("unexpected filter: %+v", gotFilter)
		}
	})

	t.Run("rejects invalid status filter (including expired)", func(t *testing.T) {
		for _, bad := range []string{"archived", "expired"} {
			_, _, err := NewListURLsUseCase(&stubURLRepository{}).Execute(context.Background(), ListURLsInput{
				UserID: userID,
				Status: bad,
			})
			if !errors.Is(err, domainurl.ErrInvalidStatus) {
				t.Fatalf("status=%q: expected ErrInvalidStatus, got %v", bad, err)
			}
		}
	})

	t.Run("rejects invalid expiration_status filter", func(t *testing.T) {
		_, _, err := NewListURLsUseCase(&stubURLRepository{}).Execute(context.Background(), ListURLsInput{
			UserID:           userID,
			ExpirationStatus: "soon",
		})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation AppError, got %v", err)
		}
		if len(appErr.Details) == 0 || appErr.Details[0].Field != "expiration_status" {
			t.Fatalf("expected field error on expiration_status, got %+v", appErr.Details)
		}
	})

	t.Run("rejects invalid sort parameter", func(t *testing.T) {
		_, _, err := NewListURLsUseCase(&stubURLRepository{}).Execute(context.Background(), ListURLsInput{
			UserID: userID,
			Sort:   "clicks:desc",
		})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation AppError, got %v", err)
		}
		if len(appErr.Details) == 0 || appErr.Details[0].Field != "sort" {
			t.Fatalf("expected field error on sort, got %+v", appErr.Details)
		}
	})
}

func TestListURLsUseCase_Execute_ResultsAndError(t *testing.T) {
	userID := uuid.New()

	t.Run("returns items and total from repository", func(t *testing.T) {
		expected := []*domainurl.URL{
			{ID: uuid.New(), UserID: userID, ShortCode: "aaa1111", OriginalURL: "https://a.example.com"},
		}
		repo := &stubURLRepository{
			listFn: func(context.Context, uuid.UUID, ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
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
			listFn: func(context.Context, uuid.UUID, ports.ListURLsFilter) ([]*domainurl.URL, int64, error) {
				return nil, 0, dbErr
			},
		}
		items, total, err := NewListURLsUseCase(repo).Execute(context.Background(), ListURLsInput{UserID: userID, Page: 1, PageSize: 10})
		if !errors.Is(err, dbErr) || items != nil || total != 0 {
			t.Fatalf("expected (nil, 0, %v), got (%v, %d, %v)", dbErr, items, total, err)
		}
	})
}
