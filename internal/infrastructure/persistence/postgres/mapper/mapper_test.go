package mapper

import (
	"bytes"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/refreshtoken"
	"github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

func TestMappers_NilSafety(t *testing.T) {
	if ToUserModel(nil) != nil || ToUserEntity(nil) != nil {
		t.Fatal("expected nil for User mapper")
	}
	if ToURLModel(nil) != nil || ToURLEntity(nil) != nil {
		t.Fatal("expected nil for URL mapper")
	}
	if ToRefreshTokenModel(nil) != nil || ToRefreshTokenEntity(nil) != nil {
		t.Fatal("expected nil for RefreshToken mapper")
	}
	if ToVerificationCodeModel(nil) != nil || ToVerificationCodeEntity(nil) != nil {
		t.Fatal("expected nil for VerificationCode mapper")
	}
	if ToTagModel(nil) != nil || ToTagEntity(nil) != nil {
		t.Fatal("expected nil for Tag mapper")
	}
}

func TestUserMapper_RoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	verifiedAt := now.Add(-time.Hour)
	suspendedAt := now.Add(-time.Minute)
	in := &user.User{
		ID:              uuid.New(),
		Email:           "alice@example.com",
		Username:        "alice123",
		Password:        "hashed",
		IsSuperUser:     true,
		EmailVerifiedAt: &verifiedAt,
		Status:          user.StatusSuspended,
		SuspendedAt:     &suspendedAt,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	out := ToUserEntity(ToUserModel(in))
	if out.ID != in.ID || out.Email != in.Email || out.Username != in.Username || out.Password != in.Password ||
		out.IsSuperUser != in.IsSuperUser || out.Status != in.Status ||
		!out.EmailVerifiedAt.Equal(*in.EmailVerifiedAt) || !out.SuspendedAt.Equal(*in.SuspendedAt) ||
		!out.CreatedAt.Equal(in.CreatedAt) || !out.UpdatedAt.Equal(in.UpdatedAt) {
		t.Fatalf("user round-trip mismatch: got %+v, want %+v", out, in)
	}
}

func TestURLMapper_RoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(24 * time.Hour)
	title := "Launch Page"
	in := &url.URL{
		ID:          uuid.New(),
		UserID:      uuid.New(),
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
		Title:       &title,
		Status:      url.StatusDisabled,
		ExpiresAt:   &exp,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	out := ToURLEntity(ToURLModel(in))
	if out.ID != in.ID || out.UserID != in.UserID || out.ShortCode != in.ShortCode ||
		out.OriginalURL != in.OriginalURL || out.Title == nil || *out.Title != *in.Title ||
		out.Status != in.Status || out.Tags == nil ||
		!out.ExpiresAt.Equal(*in.ExpiresAt) || !out.CreatedAt.Equal(in.CreatedAt) || !out.UpdatedAt.Equal(in.UpdatedAt) {
		t.Fatalf("url round-trip mismatch: got %+v, want %+v", out, in)
	}
}

func TestRefreshTokenMapper_RoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	revokedAt := now.Add(-time.Minute)
	in := &refreshtoken.RefreshToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		FamilyID:  uuid.New(),
		TokenHash: []byte("sha256-bytes"),
		ExpiresAt: now.Add(time.Hour),
		RevokedAt: &revokedAt,
		CreatedAt: now,
		UpdatedAt: now,
	}

	out := ToRefreshTokenEntity(ToRefreshTokenModel(in))
	if out.ID != in.ID || out.UserID != in.UserID || out.FamilyID != in.FamilyID ||
		!bytes.Equal(out.TokenHash, in.TokenHash) || !out.ExpiresAt.Equal(in.ExpiresAt) ||
		!out.RevokedAt.Equal(*in.RevokedAt) || !out.CreatedAt.Equal(in.CreatedAt) || !out.UpdatedAt.Equal(in.UpdatedAt) {
		t.Fatalf("refresh token round-trip mismatch: got %+v, want %+v", out, in)
	}
}

func TestVerificationCodeMapper_RoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	usedAt := now.Add(-time.Minute)
	in := &verificationcode.VerificationCode{
		ID:        uuid.New(),
		CodeHash:  "deadbeef",
		Purpose:   verificationcode.PurposeEmailVerification,
		ExpiresAt: now.Add(15 * time.Minute),
		UsedAt:    &usedAt,
		UserID:    uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
	}

	out := ToVerificationCodeEntity(ToVerificationCodeModel(in))
	if out.ID != in.ID || out.CodeHash != in.CodeHash || out.Purpose != in.Purpose ||
		out.UserID != in.UserID || !out.ExpiresAt.Equal(in.ExpiresAt) ||
		!out.UsedAt.Equal(*in.UsedAt) || !out.CreatedAt.Equal(in.CreatedAt) || !out.UpdatedAt.Equal(in.UpdatedAt) {
		t.Fatalf("verification code round-trip mismatch: got %+v, want %+v", out, in)
	}
}

func TestTagMapper_RoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	in := &tag.Tag{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		Name:      "marketing",
		CreatedAt: now,
		UpdatedAt: now,
	}

	out := ToTagEntity(ToTagModel(in))
	if out.ID != in.ID || out.UserID != in.UserID || out.Name != in.Name ||
		!out.CreatedAt.Equal(in.CreatedAt) || !out.UpdatedAt.Equal(in.UpdatedAt) {
		t.Fatalf("tag round-trip mismatch: got %+v, want %+v", out, in)
	}
}
