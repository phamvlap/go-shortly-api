package url

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domaintag "github.com/phamvlap/shortly-api/internal/domain/tag"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

type stubTxManager struct {
	calls int
}

func (s *stubTxManager) WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error {
	s.calls++
	return fn(ctx)
}

type stubTagRepository struct {
	findByIDsFn func(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error)
}

func (s *stubTagRepository) GetOrCreate(context.Context, uuid.UUID, string) (*domaintag.Tag, bool, error) {
	return nil, false, nil
}

func (s *stubTagRepository) ListByUser(context.Context, uuid.UUID, ports.ListTagsFilter) ([]*domaintag.Tag, int64, error) {
	return nil, 0, nil
}

func (s *stubTagRepository) FindByIDsAndUser(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error) {
	if s.findByIDsFn != nil {
		return s.findByIDsFn(ctx, userID, ids)
	}
	return nil, nil
}

func TestCreateURLUseCase_Execute_Validation(t *testing.T) {
	validUserID := uuid.New()

	t.Run("accepts valid https URL with nil default expiration, title, and tags", func(t *testing.T) {
		var saved *domainurl.URL
		repo := &stubURLRepository{
			saveFn: func(_ context.Context, entity *domainurl.URL) error {
				saved = entity
				return nil
			},
		}
		tx := &stubTxManager{}
		uc := NewCreateURLUseCase(tx, repo, &stubTagRepository{}, "short.ly")

		got, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "  https://example.com/path?q=1  ",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.OriginalURL != "https://example.com/path?q=1" {
			t.Fatalf("expected trimmed URL, got %q", got.OriginalURL)
		}
		if got.Title != nil {
			t.Fatalf("expected nil Title by default, got %v", got.Title)
		}
		if got.ExpiresAt != nil {
			t.Fatalf("expected nil ExpiresAt by default, got %v", got.ExpiresAt)
		}
		if len(got.Tags) != 0 {
			t.Fatalf("expected empty Tags by default, got %+v", got.Tags)
		}
		if saved == nil || saved.ShortCode == "" || tx.calls != 1 {
			t.Fatalf("expected URL entity to be saved inside transaction")
		}
	})

	t.Run("accepts title, future expires_at, and owned tag_ids", func(t *testing.T) {
		tagID1 := uuid.New()
		tagID2 := uuid.New()
		title := "  2026 Launch  "
		exp := time.Now().UTC().Add(2 * time.Hour).Truncate(time.Second)

		tagRepo := &stubTagRepository{
			findByIDsFn: func(_ context.Context, uid uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error) {
				if uid != validUserID || len(ids) != 2 {
					t.Fatalf("unexpected FindByIDsAndUser args: uid=%s ids=%v", uid, ids)
				}
				return []*domaintag.Tag{
					{ID: tagID1, UserID: uid, Name: "launch"},
					{ID: tagID2, UserID: uid, Name: "product"},
				}, nil
			},
		}

		uc := NewCreateURLUseCase(&stubTxManager{}, &stubURLRepository{}, tagRepo, "short.ly")
		got, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/launch",
			Title:       &title,
			ExpiresAt:   &exp,
			TagIDs:      []uuid.UUID{tagID1, tagID2, tagID1},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Title == nil || *got.Title != "2026 Launch" {
			t.Fatalf("expected trimmed title, got %v", got.Title)
		}
		if got.ExpiresAt == nil || !got.ExpiresAt.Equal(exp) {
			t.Fatalf("expected expires_at %v, got %v", exp, got.ExpiresAt)
		}
		if len(got.Tags) != 2 || got.Tags[0].ID != tagID1 || got.Tags[1].ID != tagID2 {
			t.Fatalf("unexpected tags: %+v", got.Tags)
		}
	})

	t.Run("rejects unknown or non-owned tag_ids", func(t *testing.T) {
		tagID1 := uuid.New()
		tagID2 := uuid.New()
		saveCalled := false
		urlRepo := &stubURLRepository{
			saveFn: func(context.Context, *domainurl.URL) error {
				saveCalled = true
				return nil
			},
		}
		tagRepo := &stubTagRepository{
			findByIDsFn: func(_ context.Context, uid uuid.UUID, _ []uuid.UUID) ([]*domaintag.Tag, error) {
				return []*domaintag.Tag{{ID: tagID1, UserID: uid, Name: "launch"}}, nil
			},
		}

		uc := NewCreateURLUseCase(&stubTxManager{}, urlRepo, tagRepo)
		_, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/launch",
			TagIDs:      []uuid.UUID{tagID1, tagID2},
		})
		if !errors.Is(err, domainurl.ErrInvalidTagIDs) {
			t.Fatalf("expected ErrInvalidTagIDs, got %v", err)
		}
		if saveCalled {
			t.Fatal("expected URL Save not to be called when tag_ids validation fails")
		}
	})

	t.Run("rejects past expires_at", func(t *testing.T) {
		past := time.Now().UTC().Add(-time.Minute)
		uc := NewCreateURLUseCase(&stubTxManager{}, &stubURLRepository{}, &stubTagRepository{})
		_, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/past",
			ExpiresAt:   &past,
		})
		if !errors.Is(err, domainurl.ErrInvalidExpiresAt) {
			t.Fatalf("expected ErrInvalidExpiresAt, got %v", err)
		}
	})

	t.Run("rejects overly long title", func(t *testing.T) {
		longTitle := strings.Repeat("a", domainurl.MaxTitleLength+1)
		uc := NewCreateURLUseCase(&stubTxManager{}, &stubURLRepository{}, &stubTagRepository{})
		_, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/title",
			Title:       &longTitle,
		})
		if !errors.Is(err, domainurl.ErrInvalidTitle) {
			t.Fatalf("expected ErrInvalidTitle, got %v", err)
		}
	})

	t.Run("uses json field name original_url when empty", func(t *testing.T) {
		uc := NewCreateURLUseCase(&stubTxManager{}, &stubURLRepository{}, nil)

		_, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "",
		})
		var appErr *apperrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %v", err)
		}
		if appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected KindValidation, got %v", appErr.Kind)
		}
		if len(appErr.Details) == 0 || appErr.Details[0].Field != "original_url" {
			t.Fatalf("expected field name original_url, got %+v", appErr.Details)
		}
	})

	t.Run("uses json field name user_id when nil", func(t *testing.T) {
		uc := NewCreateURLUseCase(&stubTxManager{}, &stubURLRepository{}, nil)

		_, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      uuid.Nil,
			OriginalURL: "https://example.com",
		})
		var appErr *apperrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %v", err)
		}
		if len(appErr.Details) == 0 || appErr.Details[0].Field != "user_id" {
			t.Fatalf("expected field name user_id, got %+v", appErr.Details)
		}
	})

	invalidCases := []struct {
		name        string
		originalURL string
	}{
		{name: "javascript scheme", originalURL: "javascript:alert(1)"},
		{name: "file scheme", originalURL: "file:///etc/passwd"},
		{name: "ftp scheme", originalURL: "ftp://files.example.com/a.zip"},
		{name: "data scheme", originalURL: "data:text/html,<script>alert(1)</script>"},
		{name: "missing host", originalURL: "https:///just/a/path"},
		{name: "relative path", originalURL: "/relative/path"},
		{name: "exceeds max length", originalURL: "https://example.com/" + strings.Repeat("a", 2048)},
		{name: "self referencing host", originalURL: "https://short.ly/abc1234"},
		{name: "self referencing host uppercase with port", originalURL: "https://SHORT.LY:443/abc1234"},
	}

	for _, tc := range invalidCases {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			saveCalled := false
			repo := &stubURLRepository{
				saveFn: func(context.Context, *domainurl.URL) error {
					saveCalled = true
					return nil
				},
			}
			uc := NewCreateURLUseCase(&stubTxManager{}, repo, nil, "short.ly")

			_, err := uc.Execute(context.Background(), CreateURLInput{
				UserID:      validUserID,
				OriginalURL: tc.originalURL,
			})
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tc.originalURL)
			}
			if saveCalled {
				t.Fatalf("expected repository Save not to be called")
			}

			var appErr *apperrors.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("expected AppError, got %v", err)
			}
			if appErr.Kind != apperrors.KindValidation {
				t.Fatalf("expected KindValidation, got %v", appErr.Kind)
			}
			if len(appErr.Details) == 0 || appErr.Details[0].Field != "original_url" {
				t.Fatalf("expected field error on original_url, got %+v", appErr.Details)
			}
		})
	}
}

func TestCreateURLUseCase_Execute_RetriesAndErrors(t *testing.T) {
	validUserID := uuid.New()

	t.Run("accepts http URL and rejects host:port blocked host", func(t *testing.T) {
		uc := NewCreateURLUseCase(&stubTxManager{}, &stubURLRepository{}, nil, "  LOCALHOST:8080  ", "")
		got, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "http://example.com/a",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got.ShortCode) != domainurl.DefaultShortCodeLength || !domainurl.IsValidShortCode(got.ShortCode) || got.ExpiresAt != nil {
			t.Fatalf("expected valid %d-char code and nil expiration, got %+v", domainurl.DefaultShortCodeLength, got)
		}

		_, err = uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "http://localhost:8080/abc",
		})
		if err == nil {
			t.Fatal("expected blocked host:port to be rejected")
		}
	})

	t.Run("retries on short code collision in separate transactions and succeeds", func(t *testing.T) {
		attempts := 0
		tx := &stubTxManager{}
		repo := &stubURLRepository{
			saveFn: func(context.Context, *domainurl.URL) error {
				attempts++
				if attempts < 3 {
					return domainurl.ErrShortCodeAlreadyExists
				}
				return nil
			},
		}
		uc := NewCreateURLUseCase(tx, repo, nil)
		got, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/retry",
		})
		if err != nil || got == nil {
			t.Fatalf("expected success after retries, got (%+v, %v)", got, err)
		}
		if attempts != 3 || tx.calls != 3 {
			t.Fatalf("expected 3 attempts and 3 transactions, got attempts=%d tx=%d", attempts, tx.calls)
		}
	})

	t.Run("returns ErrExhaustedRetries after max collisions", func(t *testing.T) {
		attempts := 0
		repo := &stubURLRepository{
			saveFn: func(context.Context, *domainurl.URL) error {
				attempts++
				return domainurl.ErrShortCodeAlreadyExists
			},
		}
		uc := NewCreateURLUseCase(&stubTxManager{}, repo, nil)
		_, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/collide",
		})
		if !errors.Is(err, domainurl.ErrExhaustedRetries) {
			t.Fatalf("expected ErrExhaustedRetries, got %v", err)
		}
		if attempts != maxRetries {
			t.Fatalf("expected %d attempts, got %d", maxRetries, attempts)
		}
	})

	t.Run("propagates non-collision Save error without retry", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		attempts := 0
		repo := &stubURLRepository{
			saveFn: func(context.Context, *domainurl.URL) error {
				attempts++
				return dbErr
			},
		}
		uc := NewCreateURLUseCase(&stubTxManager{}, repo, nil)
		_, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/err",
		})
		if !errors.Is(err, dbErr) || attempts != 1 {
			t.Fatalf("expected immediate %v on 1 attempt, got err=%v attempts=%d", dbErr, err, attempts)
		}
	})

	t.Run("returns context error when context is already cancelled", func(t *testing.T) {
		saveCalled := false
		repo := &stubURLRepository{
			saveFn: func(context.Context, *domainurl.URL) error {
				saveCalled = true
				return nil
			},
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := NewCreateURLUseCase(&stubTxManager{}, repo, nil).Execute(ctx, CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/cancel",
		})
		if !errors.Is(err, context.Canceled) || saveCalled {
			t.Fatalf("expected context.Canceled without Save call, got err=%v saveCalled=%v", err, saveCalled)
		}
	})
}
