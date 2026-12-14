package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/domain/user"
)

func TestNewLoginUseCase(t *testing.T) {
	hashErr := errors.New("hash init failed")
	_, err := NewLoginUseCase(&fakeUserRepo{}, &fakePasswordHasher{hashErr: hashErr}, &fakeRefreshTokenRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)
	if !errors.Is(err, hashErr) {
		t.Fatalf("expected %v, got %v", hashErr, err)
	}
}

func TestLoginUseCase_Execute(t *testing.T) {
	t.Run("happy path normalizes email, issues tokens, persists hashed refresh token", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		userRepo := &fakeUserRepo{user: u}
		hasher := &fakePasswordHasher{}
		rtRepo := &fakeRefreshTokenRepo{}
		jwtAuth := &fakeJWTAuth{}
		opaque := &fakeOpaqueTokenGenerator{raw: "raw-refresh", hash: []byte("hashed-refresh")}

		uc, err := NewLoginUseCase(userRepo, hasher, rtRepo, jwtAuth, opaque, 24*time.Hour)
		if err != nil {
			t.Fatalf("unexpected constructor error: %v", err)
		}

		out, err := uc.Execute(context.Background(), LoginInput{
			Email:    "  ALICE@Example.COM ",
			Password: "password123",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if userRepo.lastEmailQueried != "alice@example.com" {
			t.Fatalf("expected normalized email lookup, got %q", userRepo.lastEmailQueried)
		}
		if out.AccessToken != "access-token" || out.RefreshToken != "raw-refresh" || out.ExpiresIn != 900 {
			t.Fatalf("unexpected LoginOutput: %+v", out)
		}
		if rtRepo.created == nil || rtRepo.created.UserID != u.ID || string(rtRepo.created.TokenHash) != "hashed-refresh" {
			t.Fatalf("unexpected persisted refresh token: %+v", rtRepo.created)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		uc, _ := NewLoginUseCase(&fakeUserRepo{}, &fakePasswordHasher{}, &fakeRefreshTokenRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)
		for _, in := range []LoginInput{
			{Email: "bad", Password: "password123"},
			{Email: "alice@example.com", Password: "short"},
		} {
			_, err := uc.Execute(context.Background(), in)
			appErr, ok := errors.AsType[*apperrors.AppError](err)
			if !ok || appErr.Kind != apperrors.KindValidation {
				t.Fatalf("expected validation AppError for %+v, got %v", in, err)
			}
		}
	})

	t.Run("unknown email still runs dummy hash compare and returns invalid_credentials", func(t *testing.T) {
		hasher := &fakePasswordHasher{}
		uc, _ := NewLoginUseCase(&fakeUserRepo{}, hasher, &fakeRefreshTokenRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)

		_, err := uc.Execute(context.Background(), LoginInput{Email: "missing@example.com", Password: "password123"})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindUnauthorized || appErr.Code != "invalid_credentials" {
			t.Fatalf("expected invalid_credentials unauthorized error, got %v", err)
		}
		if hasher.compareCalled != 1 || hasher.lastCompareHash == "" {
			t.Fatalf("expected dummy hash compare to be executed, got calls=%d hash=%q", hasher.compareCalled, hasher.lastCompareHash)
		}
	})

	t.Run("wrong password returns invalid_credentials", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		hasher := &fakePasswordHasher{compareErr: errors.New("mismatch")}
		uc, _ := NewLoginUseCase(&fakeUserRepo{user: u}, hasher, &fakeRefreshTokenRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)

		_, err := uc.Execute(context.Background(), LoginInput{Email: "alice@example.com", Password: "wrongpassword"})
		appErr, ok := errors.AsType[*apperrors.AppError](err)
		if !ok || appErr.Kind != apperrors.KindUnauthorized || appErr.Code != "invalid_credentials" {
			t.Fatalf("expected invalid_credentials, got %v", err)
		}
	})

	t.Run("suspended user takes precedence over unverified email", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		u.Suspend(time.Now().UTC())
		uc, _ := NewLoginUseCase(&fakeUserRepo{user: u}, &fakePasswordHasher{}, &fakeRefreshTokenRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)

		_, err := uc.Execute(context.Background(), LoginInput{Email: "alice@example.com", Password: "password123"})
		if !errors.Is(err, user.ErrUserSuspended) {
			t.Fatalf("expected ErrUserSuspended, got %v", err)
		}
	})

	t.Run("unverified user returns ErrEmailNotVerified", func(t *testing.T) {
		u, _ := user.NewUser("alice@example.com", "alice123", "hash")
		uc, _ := NewLoginUseCase(&fakeUserRepo{user: u}, &fakePasswordHasher{}, &fakeRefreshTokenRepo{}, &fakeJWTAuth{}, &fakeOpaqueTokenGenerator{}, time.Hour)

		_, err := uc.Execute(context.Background(), LoginInput{Email: "alice@example.com", Password: "password123"})
		if !errors.Is(err, user.ErrEmailNotVerified) {
			t.Fatalf("expected ErrEmailNotVerified, got %v", err)
		}
	})

	t.Run("propagates FindByEmail, JWT Issue, opaque Generate, and repo Create errors", func(t *testing.T) {
		u := mustNewVerifiedUser("alice@example.com")
		sentinel := errors.New("downstream failure")

		cases := []struct {
			name   string
			uRepo  *fakeUserRepo
			jwt    *fakeJWTAuth
			opaque *fakeOpaqueTokenGenerator
			rtRepo *fakeRefreshTokenRepo
		}{
			{name: "FindByEmail error", uRepo: &fakeUserRepo{findByEmailErr: sentinel}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{}, rtRepo: &fakeRefreshTokenRepo{}},
			{name: "JWT Issue error", uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{err: sentinel}, opaque: &fakeOpaqueTokenGenerator{}, rtRepo: &fakeRefreshTokenRepo{}},
			{name: "Opaque Generate error", uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{genErr: sentinel}, rtRepo: &fakeRefreshTokenRepo{}},
			{name: "RefreshToken Create error", uRepo: &fakeUserRepo{user: u}, jwt: &fakeJWTAuth{}, opaque: &fakeOpaqueTokenGenerator{}, rtRepo: &fakeRefreshTokenRepo{createErr: sentinel}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				uc, _ := NewLoginUseCase(tc.uRepo, &fakePasswordHasher{}, tc.rtRepo, tc.jwt, tc.opaque, time.Hour)
				_, err := uc.Execute(context.Background(), LoginInput{Email: "alice@example.com", Password: "password123"})
				if !errors.Is(err, sentinel) {
					t.Fatalf("expected %v, got %v", sentinel, err)
				}
			})
		}
	})
}
