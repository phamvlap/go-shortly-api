package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

func TestRefreshUseCase_Execute(t *testing.T) {
	t.Run("happy path rotates refresh token preserving family and revokes old", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		familyID := uuid.New()
		curToken := &refresh_token.RefreshToken{
			ID:        uuid.New(),
			UserID:    u.ID,
			FamilyID:  familyID,
			ExpiresAt: time.Now().UTC().Add(time.Hour),
		}

		tx := &fakeTxManager{}
		rtRepo := &fakeRefreshTokenRepo{token: curToken}
		uc := NewRefreshUseCase(tx, rtRepo, &fakeUserRepo{user: u}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{raw: "rotated-raw", hash: []byte("rotated-hash")}, 24*time.Hour)

		out, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: "valid-token"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out.AccessToken != "access-token" || out.RefreshToken != "rotated-raw" {
			t.Fatalf("unexpected output: %+v", out)
		}
		if rtRepo.created == nil || rtRepo.created.FamilyID != familyID || rtRepo.created.UserID != u.ID {
			t.Fatalf("expected rotated token in same family %v, got %+v", familyID, rtRepo.created)
		}
		if !rtRepo.revokedCalled || rtRepo.revokedID != curToken.ID {
			t.Fatalf("expected old token %v to be revoked", curToken.ID)
		}
		if tx.committed != 1 || tx.rolledBack != 0 {
			t.Fatalf("expected 1 commit, got committed=%d rolledBack=%d", tx.committed, tx.rolledBack)
		}
	})

	t.Run("empty refresh token returns validation error", func(t *testing.T) {
		uc := NewRefreshUseCase(&fakeTxManager{}, &fakeRefreshTokenRepo{}, &fakeUserRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)
		_, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: ""})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation error, got %v", err)
		}
	})

	t.Run("token not found returns ErrInvalidToken", func(t *testing.T) {
		uc := NewRefreshUseCase(&fakeTxManager{}, &fakeRefreshTokenRepo{}, &fakeUserRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)
		_, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: "unknown"})
		if !errors.Is(err, refresh_token.ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("reused revoked token revokes family, commits tx, and returns ErrInvalidToken", func(t *testing.T) {
		now := time.Now().UTC()
		familyID := uuid.New()
		revokedToken := &refresh_token.RefreshToken{
			ID:        uuid.New(),
			UserID:    uuid.New(),
			FamilyID:  familyID,
			ExpiresAt: now.Add(time.Hour),
			RevokedAt: &now,
		}

		tx := &fakeTxManager{}
		rtRepo := &fakeRefreshTokenRepo{token: revokedToken}
		uc := NewRefreshUseCase(tx, rtRepo, &fakeUserRepo{}, nil, &fakeOpaqueTokenGenerator{}, time.Hour)

		_, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: "reused-token"})
		if !errors.Is(err, refresh_token.ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
		if !rtRepo.revokedFamilyCall || rtRepo.revokedFamilyID != familyID {
			t.Fatalf("expected family %s to be revoked", familyID)
		}
		if tx.committed != 1 {
			t.Fatalf("expected family revocation tx to commit, got committed=%d", tx.committed)
		}
	})

	t.Run("reused token rolls back if RevokeByFamilyID fails", func(t *testing.T) {
		now := time.Now().UTC()
		revokedToken := &refresh_token.RefreshToken{ID: uuid.New(), UserID: uuid.New(), FamilyID: uuid.New(), ExpiresAt: now.Add(time.Hour), RevokedAt: &now}
		dbErr := errors.New("revoke family failed")
		tx := &fakeTxManager{}
		uc := NewRefreshUseCase(tx, &fakeRefreshTokenRepo{token: revokedToken, revokeFamilyErr: dbErr}, &fakeUserRepo{}, nil, &fakeOpaqueTokenGenerator{}, time.Hour)

		_, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: "reused"})
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected %v, got %v", dbErr, err)
		}
		if tx.rolledBack != 1 {
			t.Fatalf("expected rollback, got %d", tx.rolledBack)
		}
	})

	t.Run("expired token returns ErrInvalidToken without revoking family", func(t *testing.T) {
		expired := &refresh_token.RefreshToken{ID: uuid.New(), UserID: uuid.New(), FamilyID: uuid.New(), ExpiresAt: time.Now().UTC().Add(-time.Minute)}
		rtRepo := &fakeRefreshTokenRepo{token: expired}
		uc := NewRefreshUseCase(&fakeTxManager{}, rtRepo, &fakeUserRepo{}, nil, &fakeOpaqueTokenGenerator{}, time.Hour)

		_, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: "expired"})
		if !errors.Is(err, refresh_token.ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
		if rtRepo.revokedFamilyCall {
			t.Fatal("expected expired token not to revoke family")
		}
	})

	t.Run("user status checks (missing, suspended, unverified)", func(t *testing.T) {
		activeTok := &refresh_token.RefreshToken{ID: uuid.New(), UserID: uuid.New(), FamilyID: uuid.New(), ExpiresAt: time.Now().UTC().Add(time.Hour)}

		suspended, _ := user.NewUser("s@example.com", "susp1234", "hash")
		suspended.Suspend(time.Now().UTC())
		unverified, _ := user.NewUser("u@example.com", "unv12345", "hash")

		cases := []struct {
			name    string
			u       *user.User
			wantErr error
		}{
			{name: "missing user", u: nil, wantErr: refresh_token.ErrInvalidToken},
			{name: "suspended user", u: suspended, wantErr: user.ErrUserSuspended},
			{name: "unverified user", u: unverified, wantErr: user.ErrEmailNotVerified},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				uc := NewRefreshUseCase(&fakeTxManager{}, &fakeRefreshTokenRepo{token: activeTok}, &fakeUserRepo{user: tc.u}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)
				_, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: "tok"})
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected %v, got %v", tc.wantErr, err)
				}
			})
		}
	})

	t.Run("propagates downstream errors and rolls back", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		activeTok := &refresh_token.RefreshToken{ID: uuid.New(), UserID: u.ID, FamilyID: uuid.New(), ExpiresAt: time.Now().UTC().Add(time.Hour)}
		sentinel := errors.New("downstream error")

		cases := []struct {
			name   string
			rtRepo *fakeRefreshTokenRepo
			uRepo  *fakeUserRepo
			jwt    *fakeJWTAuth
			opaque *fakeOpaqueTokenGenerator
		}{
			{name: "FindByTokenHashForUpdate", rtRepo: &fakeRefreshTokenRepo{findErr: sentinel}, uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{}},
			{name: "FindByID", rtRepo: &fakeRefreshTokenRepo{token: activeTok}, uRepo: &fakeUserRepo{findByIDErr: sentinel}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{}},
			{name: "JWT Issue", rtRepo: &fakeRefreshTokenRepo{token: activeTok}, uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{err: sentinel}, opaque: &fakeOpaqueTokenGenerator{}},
			{name: "Opaque Generate", rtRepo: &fakeRefreshTokenRepo{token: activeTok}, uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{genErr: sentinel}},
			{name: "RefreshToken Create", rtRepo: &fakeRefreshTokenRepo{token: activeTok, createErr: sentinel}, uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{}},
			{name: "RefreshToken Revoke", rtRepo: &fakeRefreshTokenRepo{token: activeTok, revokeErr: sentinel}, uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				tx := &fakeTxManager{}
				uc := NewRefreshUseCase(tx, tc.rtRepo, tc.uRepo, tc.jwt, tc.opaque, time.Hour)
				if _, err := uc.Execute(context.Background(), RefreshInput{RefreshToken: "tok"}); !errors.Is(err, sentinel) {
					t.Fatalf("expected %v, got %v", sentinel, err)
				}
				if tx.rolledBack != 1 {
					t.Fatalf("expected rollback, got %d", tx.rolledBack)
				}
			})
		}
	})
}
