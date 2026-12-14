package url

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

func TestGetURLDetailsUseCase_Execute(t *testing.T) {
	userID := uuid.New()
	urlID := uuid.New()

	t.Run("forwards IDs and returns URL entity", func(t *testing.T) {
		expected := &domainurl.URL{ID: urlID, UserID: userID, ShortCode: "abc1234", OriginalURL: "https://example.com"}
		repo := &stubURLRepository{
			getByIDFn: func(_ context.Context, gotUserID, gotURLID uuid.UUID) (*domainurl.URL, error) {
				if gotUserID != userID || gotURLID != urlID {
					t.Fatalf("unexpected IDs: got (%s, %s), want (%s, %s)", gotUserID, gotURLID, userID, urlID)
				}
				return expected, nil
			},
		}

		got, err := NewGetURLDetailsUseCase(repo).Execute(context.Background(), GetURLDetailsInput{UserID: userID, URLID: urlID})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil || got.ID != urlID {
			t.Fatalf("expected %+v, got %+v", expected, got)
		}
	})

	t.Run("propagates ErrURLNotFound and unexpected errors", func(t *testing.T) {
		for _, wantErr := range []error{domainurl.ErrURLNotFound, errors.New("db error")} {
			repo := &stubURLRepository{
				getByIDFn: func(context.Context, uuid.UUID, uuid.UUID) (*domainurl.URL, error) {
					return nil, wantErr
				},
			}
			_, err := NewGetURLDetailsUseCase(repo).Execute(context.Background(), GetURLDetailsInput{UserID: userID, URLID: urlID})
			if !errors.Is(err, wantErr) {
				t.Fatalf("expected %v, got %v", wantErr, err)
			}
		}
	})
}
