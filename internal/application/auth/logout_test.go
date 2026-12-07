package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
)

func TestLogoutUseCase_Execute(t *testing.T) {
	t.Run("empty or whitespace token is a no-op", func(t *testing.T) {
		tx := &fakeTxManager{}
		opaque := &fakeOpaqueTokenGenerator{}
		uc := NewLogoutUseCase(tx, &fakeRefreshTokenRepo{}, opaque)

		for _, tok := range []string{"", "   \t\n"} {
			if err := uc.Execute(context.Background(), LogoutInput{RefreshToken: tok}); err != nil {
				t.Fatalf("expected nil for %q, got %v", tok, err)
			}
		}
		if opaque.hashCalled != 0 || tx.committed != 0 || tx.rolledBack != 0 {
			t.Fatal("expected no hash or transaction for empty token")
		}
	})

	t.Run("happy path trims token, hashes, and revokes family", func(t *testing.T) {
		familyID := uuid.New()
		tok := &refresh_token.RefreshToken{ID: uuid.New(), UserID: uuid.New(), FamilyID: familyID, ExpiresAt: time.Now().UTC().Add(time.Hour)}
		tx := &fakeTxManager{}
		rtRepo := &fakeRefreshTokenRepo{token: tok}
		opaque := &fakeOpaqueTokenGenerator{}

		uc := NewLogoutUseCase(tx, rtRepo, opaque)
		if err := uc.Execute(context.Background(), LogoutInput{RefreshToken: "  my-token  "}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if opaque.lastHashed != "my-token" {
			t.Fatalf("expected trimmed token to be hashed, got %q", opaque.lastHashed)
		}
		if !rtRepo.revokedFamilyCall || rtRepo.revokedFamilyID != familyID {
			t.Fatalf("expected family %v to be revoked", familyID)
		}
		if tx.committed != 1 {
			t.Fatalf("expected 1 commit, got %d", tx.committed)
		}
	})

	t.Run("token not found is idempotent and returns nil", func(t *testing.T) {
		tx := &fakeTxManager{}
		rtRepo := &fakeRefreshTokenRepo{}
		uc := NewLogoutUseCase(tx, rtRepo, &fakeOpaqueTokenGenerator{})

		if err := uc.Execute(context.Background(), LogoutInput{RefreshToken: "unknown"}); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
		if rtRepo.revokedFamilyCall {
			t.Fatal("expected RevokeByFamilyID not to be called")
		}
	})

	t.Run("propagates repository errors and rolls back", func(t *testing.T) {
		dbErr := errors.New("db failure")
		tx := &fakeTxManager{}
		uc := NewLogoutUseCase(tx, &fakeRefreshTokenRepo{findErr: dbErr}, &fakeOpaqueTokenGenerator{})
		if err := uc.Execute(context.Background(), LogoutInput{RefreshToken: "tok"}); !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
		if tx.rolledBack != 1 {
			t.Fatalf("expected rollback, got %d", tx.rolledBack)
		}

		tok := &refresh_token.RefreshToken{ID: uuid.New(), FamilyID: uuid.New()}
		tx = &fakeTxManager{}
		uc = NewLogoutUseCase(tx, &fakeRefreshTokenRepo{token: tok, revokeFamilyErr: dbErr}, &fakeOpaqueTokenGenerator{})
		if err := uc.Execute(context.Background(), LogoutInput{RefreshToken: "tok"}); !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
		if tx.rolledBack != 1 {
			t.Fatalf("expected rollback, got %d", tx.rolledBack)
		}
	})
}
