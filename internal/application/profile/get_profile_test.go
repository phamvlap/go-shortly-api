package profile

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/auth"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type stubUserRepo struct {
	user *user.User
	err  error
}

func (r *stubUserRepo) Create(context.Context, *user.User) error                { return nil }
func (r *stubUserRepo) ExistsByEmail(context.Context, string) (bool, error)     { return false, nil }
func (r *stubUserRepo) FindByEmail(context.Context, string) (*user.User, error) { return nil, nil }
func (r *stubUserRepo) FindByEmailForUpdate(context.Context, string) (*user.User, error) {
	return nil, nil
}
func (r *stubUserRepo) MarkEmailAsVerified(context.Context, uuid.UUID, time.Time) error { return nil }
func (r *stubUserRepo) UpdatePasswordHash(context.Context, uuid.UUID, string) error       { return nil }
func (r *stubUserRepo) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.user == nil {
		return nil, user.ErrNotFound
	}
	return r.user, nil
}

func TestGetProfileUseCase_Execute(t *testing.T) {
	t.Run("returns active user", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		got, err := NewGetProfileUseCase(&stubUserRepo{user: u}).Execute(context.Background(), u.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil || got.ID != u.ID {
			t.Fatalf("expected user %v, got %+v", u.ID, got)
		}
	})

	t.Run("maps ErrNotFound to auth.ErrInvalidToken", func(t *testing.T) {
		_, err := NewGetProfileUseCase(&stubUserRepo{}).Execute(context.Background(), uuid.New())
		if !errors.Is(err, auth.ErrInvalidToken) {
			t.Fatalf("expected auth.ErrInvalidToken, got %v", err)
		}
	})

	t.Run("returns ErrSuspended for suspended user", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		u.Suspend(time.Now().UTC())
		_, err := NewGetProfileUseCase(&stubUserRepo{user: u}).Execute(context.Background(), u.ID)
		if !errors.Is(err, user.ErrSuspended) {
			t.Fatalf("expected ErrSuspended, got %v", err)
		}
	})

	t.Run("propagates unexpected repository error", func(t *testing.T) {
		dbErr := errors.New("db error")
		_, err := NewGetProfileUseCase(&stubUserRepo{err: dbErr}).Execute(context.Background(), uuid.New())
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
	})
}
