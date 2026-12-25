package tag

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domaintag "github.com/phamvlap/shortly-api/internal/domain/tag"
)

type stubTagRepo struct {
	getOrCreateFn func(ctx context.Context, userID uuid.UUID, name string) (*domaintag.Tag, bool, error)
	listByUserFn  func(ctx context.Context, userID uuid.UUID, filter ports.ListTagsFilter) ([]*domaintag.Tag, int64, error)
	findByIDsFn   func(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error)
}

func (s *stubTagRepo) GetOrCreate(ctx context.Context, userID uuid.UUID, name string) (*domaintag.Tag, bool, error) {
	if s.getOrCreateFn != nil {
		return s.getOrCreateFn(ctx, userID, name)
	}
	return nil, false, nil
}

func (s *stubTagRepo) ListByUser(ctx context.Context, userID uuid.UUID, filter ports.ListTagsFilter) ([]*domaintag.Tag, int64, error) {
	if s.listByUserFn != nil {
		return s.listByUserFn(ctx, userID, filter)
	}
	return nil, 0, nil
}

func (s *stubTagRepo) FindByIDsAndUser(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*domaintag.Tag, error) {
	if s.findByIDsFn != nil {
		return s.findByIDsFn(ctx, userID, ids)
	}
	return nil, nil
}

func TestGetOrCreateTagUseCase_Execute(t *testing.T) {
	userID := uuid.New()

	t.Run("creates trimmed tag when new", func(t *testing.T) {
		var gotName string
		repo := &stubTagRepo{
			getOrCreateFn: func(_ context.Context, uid uuid.UUID, name string) (*domaintag.Tag, bool, error) {
				if uid != userID {
					t.Fatalf("unexpected userID: %s", uid)
				}
				gotName = name
				return &domaintag.Tag{ID: uuid.New(), UserID: uid, Name: name}, true, nil
			},
		}

		uc := NewGetOrCreateTagUseCase(repo)
		entity, created, err := uc.Execute(context.Background(), GetOrCreateTagInput{
			UserID: userID,
			Name:   "  marketing  ",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !created {
			t.Fatal("expected created=true")
		}
		if gotName != "marketing" || entity.Name != "marketing" {
			t.Fatalf("expected trimmed name marketing, got %q", gotName)
		}
	})

	t.Run("returns existing tag without error when already present", func(t *testing.T) {
		existingID := uuid.New()
		repo := &stubTagRepo{
			getOrCreateFn: func(_ context.Context, uid uuid.UUID, _ string) (*domaintag.Tag, bool, error) {
				return &domaintag.Tag{ID: existingID, UserID: uid, Name: "Marketing"}, false, nil
			},
		}

		uc := NewGetOrCreateTagUseCase(repo)
		entity, created, err := uc.Execute(context.Background(), GetOrCreateTagInput{
			UserID: userID,
			Name:   "marketing",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if created {
			t.Fatal("expected created=false")
		}
		if entity.ID != existingID {
			t.Fatalf("expected existing ID %s, got %s", existingID, entity.ID)
		}
	})

	t.Run("rejects empty or whitespace-only name", func(t *testing.T) {
		uc := NewGetOrCreateTagUseCase(&stubTagRepo{})
		_, _, err := uc.Execute(context.Background(), GetOrCreateTagInput{
			UserID: userID,
			Name:   "   ",
		})
		if !errors.Is(err, domaintag.ErrInvalidTagName) {
			t.Fatalf("expected ErrInvalidTagName, got %v", err)
		}
		if appErr, ok := errors.AsType[*apperrors.AppError](err); !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation AppError, got %T %v", err, err)
		}
	})

	t.Run("rejects name exceeding max length", func(t *testing.T) {
		uc := NewGetOrCreateTagUseCase(&stubTagRepo{})
		_, _, err := uc.Execute(context.Background(), GetOrCreateTagInput{
			UserID: userID,
			Name:   strings.Repeat("a", domaintag.MaxNameLength+1),
		})
		if !errors.Is(err, domaintag.ErrInvalidTagName) {
			t.Fatalf("expected ErrInvalidTagName, got %v", err)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		wantErr := errors.New("db down")
		repo := &stubTagRepo{
			getOrCreateFn: func(context.Context, uuid.UUID, string) (*domaintag.Tag, bool, error) {
				return nil, false, wantErr
			},
		}

		uc := NewGetOrCreateTagUseCase(repo)
		_, _, err := uc.Execute(context.Background(), GetOrCreateTagInput{
			UserID: userID,
			Name:   "launch",
		})
		if !errors.Is(err, wantErr) {
			t.Fatalf("expected %v, got %v", wantErr, err)
		}
	})
}
