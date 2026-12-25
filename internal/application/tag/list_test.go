package tag

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domaintag "github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

func TestListTagsUseCase_Execute(t *testing.T) {
	userID := uuid.New()

	t.Run("sanitizes pagination and forwards has_urls filter", func(t *testing.T) {
		var capturedFilter ports.ListTagsFilter
		wantTags := []*domaintag.Tag{
			{ID: uuid.New(), UserID: userID, Name: "marketing"},
		}

		repo := &stubTagRepo{
			listByUserFn: func(_ context.Context, uid uuid.UUID, filter ports.ListTagsFilter) ([]*domaintag.Tag, int64, error) {
				if uid != userID {
					t.Fatalf("unexpected userID: %s", uid)
				}
				capturedFilter = filter
				return wantTags, 1, nil
			},
		}

		uc := NewListTagsUseCase(repo)
		got, total, err := uc.Execute(context.Background(), ListTagsInput{
			UserID:      userID,
			HasURLsOnly: true,
			Page:        0,
			PageSize:    500,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 1 || len(got) != 1 || got[0].Name != "marketing" {
			t.Fatalf("unexpected result: got=%+v total=%d", got, total)
		}
		if !capturedFilter.HasURLsOnly || capturedFilter.Offset != 0 || capturedFilter.Limit != pagination.MaxPageSize {
			t.Fatalf("unexpected filter: %+v", capturedFilter)
		}
	})

	t.Run("computes offset for page 2", func(t *testing.T) {
		var capturedFilter ports.ListTagsFilter
		repo := &stubTagRepo{
			listByUserFn: func(_ context.Context, _ uuid.UUID, filter ports.ListTagsFilter) ([]*domaintag.Tag, int64, error) {
				capturedFilter = filter
				return []*domaintag.Tag{}, 0, nil
			},
		}

		uc := NewListTagsUseCase(repo)
		_, _, err := uc.Execute(context.Background(), ListTagsInput{
			UserID:      userID,
			HasURLsOnly: false,
			Page:        2,
			PageSize:    15,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if capturedFilter.HasURLsOnly || capturedFilter.Offset != 15 || capturedFilter.Limit != 15 {
			t.Fatalf("unexpected filter: %+v", capturedFilter)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		wantErr := errors.New("query failed")
		repo := &stubTagRepo{
			listByUserFn: func(context.Context, uuid.UUID, ports.ListTagsFilter) ([]*domaintag.Tag, int64, error) {
				return nil, 0, wantErr
			},
		}

		uc := NewListTagsUseCase(repo)
		_, _, err := uc.Execute(context.Background(), ListTagsInput{UserID: userID})
		if !errors.Is(err, wantErr) {
			t.Fatalf("expected %v, got %v", wantErr, err)
		}
	})
}
