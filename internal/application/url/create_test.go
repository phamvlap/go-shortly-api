package url

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

func TestCreateURLUseCase_Execute_Validation(t *testing.T) {
	validUserID := uuid.New()

	t.Run("accepts valid https URL and trims whitespace", func(t *testing.T) {
		var saved *domainurl.URL
		repo := &stubURLRepository{
			saveFn: func(_ context.Context, entity *domainurl.URL) error {
				saved = entity
				return nil
			},
		}
		uc := NewCreateURLUseCase(repo, "short.ly")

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
		if saved == nil || saved.ShortCode == "" {
			t.Fatalf("expected URL entity to be saved with short code")
		}
	})

	t.Run("uses json field name original_url when empty", func(t *testing.T) {
		uc := NewCreateURLUseCase(&stubURLRepository{})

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
		uc := NewCreateURLUseCase(&stubURLRepository{})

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
			uc := NewCreateURLUseCase(repo, "short.ly")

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
		uc := NewCreateURLUseCase(&stubURLRepository{}, "  LOCALHOST:8080  ", "")
		got, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "http://example.com/a",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got.ShortCode) != domainurl.DefaultShortCodeLength || !domainurl.IsValidShortCode(got.ShortCode) || got.ExpiresAt == nil {
			t.Fatalf("expected valid %d-char code and expiration, got %+v", domainurl.DefaultShortCodeLength, got)
		}

		_, err = uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "http://localhost:8080/abc",
		})
		if err == nil {
			t.Fatal("expected blocked host:port to be rejected")
		}
	})

	t.Run("retries on short code collision and succeeds", func(t *testing.T) {
		attempts := 0
		repo := &stubURLRepository{
			saveFn: func(context.Context, *domainurl.URL) error {
				attempts++
				if attempts < 3 {
					return domainurl.ErrShortCodeAlreadyExists
				}
				return nil
			},
		}
		uc := NewCreateURLUseCase(repo)
		got, err := uc.Execute(context.Background(), CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/retry",
		})
		if err != nil || got == nil {
			t.Fatalf("expected success after retries, got (%+v, %v)", got, err)
		}
		if attempts != 3 {
			t.Fatalf("expected 3 attempts, got %d", attempts)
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
		uc := NewCreateURLUseCase(repo)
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
		uc := NewCreateURLUseCase(repo)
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

		_, err := NewCreateURLUseCase(repo).Execute(ctx, CreateURLInput{
			UserID:      validUserID,
			OriginalURL: "https://example.com/cancel",
		})
		if !errors.Is(err, context.Canceled) || saveCalled {
			t.Fatalf("expected context.Canceled without Save call, got err=%v saveCalled=%v", err, saveCalled)
		}
	})
}
