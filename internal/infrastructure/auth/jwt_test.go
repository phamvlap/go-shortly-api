package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestJWTAuth_Issue(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	secretCopy := append([]byte(nil), secret...)
	jwtAuth := NewJWTAuth(secretCopy, "shortly-api", "shortly-clients", 15*time.Minute)
	// Mutating caller slice must not affect JWTAuth internal secret.
	secretCopy[0] ^= 0xff

	userID := uuid.New()
	before := time.Now().UTC().Truncate(time.Second)

	token, err := jwtAuth.Issue(userID)
	if err != nil {
		t.Fatalf("unexpected error issuing token: %v", err)
	}
	after := time.Now().UTC().Add(time.Second)

	if token.Token == "" {
		t.Fatal("expected non-empty access token")
	}
	if token.ExpiresIn != int64((15 * time.Minute).Seconds()) {
		t.Fatalf("expected ExpiresIn=%d, got %d", int64((15 * time.Minute).Seconds()), token.ExpiresIn)
	}
	if token.ExpiresAt-token.IssuedAt != token.ExpiresIn {
		t.Fatalf("expected ExpiresAt-IssuedAt=%d, got %d", token.ExpiresIn, token.ExpiresAt-token.IssuedAt)
	}
	if token.IssuedAt < before.Unix() || token.IssuedAt > after.Unix() {
		t.Fatalf("IssuedAt %d outside [%d, %d]", token.IssuedAt, before.Unix(), after.Unix())
	}

	var claims Claims
	parsed, err := jwt.ParseWithClaims(token.Token, &claims, func(*jwt.Token) (any, error) {
		return secret, nil
	})
	if err != nil {
		t.Fatalf("failed to parse token: %v", err)
	}
	if parsed.Method != jwt.SigningMethodHS256 {
		t.Fatalf("expected HS256 signing method, got %v", parsed.Method)
	}
	if claims.Subject != userID.String() {
		t.Fatalf("expected sub %q, got %q", userID.String(), claims.Subject)
	}
	if claims.Issuer != "shortly-api" {
		t.Fatalf("expected iss %q, got %q", "shortly-api", claims.Issuer)
	}
	if len(claims.Audience) != 1 || claims.Audience[0] != "shortly-clients" {
		t.Fatalf("expected aud [shortly-clients], got %v", claims.Audience)
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil || claims.NotBefore == nil {
		t.Fatalf("expected exp, iat, nbf claims to be set, got %+v", claims)
	}
}

func TestJWTAuth_Verify(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	jwtAuth := NewJWTAuth(secret, "shortly-api", "shortly-clients", 15*time.Minute)
	userID := uuid.New()

	validTok, err := jwtAuth.Issue(userID)
	if err != nil {
		t.Fatalf("failed to issue valid token: %v", err)
	}

	t.Run("valid token returns principal", func(t *testing.T) {
		principal, err := jwtAuth.Verify(validTok.Token)
		if err != nil {
			t.Fatalf("unexpected verify error: %v", err)
		}
		if principal == nil || principal.UserID != userID {
			t.Fatalf("expected userID %v, got %+v", userID, principal)
		}
	})

	signCustom := func(t *testing.T, method jwt.SigningMethod, key any, claims Claims) string {
		t.Helper()
		tok, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatalf("failed to sign custom token: %v", err)
		}
		return tok
	}

	now := time.Now().UTC()
	baseClaims := func() Claims {
		return Claims{
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   userID.String(),
				Issuer:    "shortly-api",
				Audience:  []string{"shortly-clients"},
				ExpiresAt: jwt.NewNumericDate(now.Add(10 * time.Minute)),
				IssuedAt:  jwt.NewNumericDate(now),
				NotBefore: jwt.NewNumericDate(now),
			},
		}
	}

	invalidCases := []struct {
		name  string
		token string
	}{
		{
			name:  "malformed token",
			token: "not-a-jwt",
		},
		{
			name:  "wrong secret",
			token: signCustom(t, jwt.SigningMethodHS256, []byte("wrong-secret-0123456789abcdef0123"), baseClaims()),
		},
		{
			name: "expired token",
			token: func() string {
				c := baseClaims()
				c.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))
				return signCustom(t, jwt.SigningMethodHS256, secret, c)
			}(),
		},
		{
			name: "wrong issuer",
			token: func() string {
				c := baseClaims()
				c.Issuer = "other-issuer"
				return signCustom(t, jwt.SigningMethodHS256, secret, c)
			}(),
		},
		{
			name: "wrong audience",
			token: func() string {
				c := baseClaims()
				c.Audience = []string{"other-audience"}
				return signCustom(t, jwt.SigningMethodHS256, secret, c)
			}(),
		},
		{
			name: "missing expiration",
			token: func() string {
				c := baseClaims()
				c.ExpiresAt = nil
				return signCustom(t, jwt.SigningMethodHS256, secret, c)
			}(),
		},
		{
			name:  "non-HS256 algorithm HS384",
			token: signCustom(t, jwt.SigningMethodHS384, secret, baseClaims()),
		},
		{
			name: "non-UUID subject",
			token: func() string {
				c := baseClaims()
				c.Subject = "not-a-uuid"
				return signCustom(t, jwt.SigningMethodHS256, secret, c)
			}(),
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			principal, err := jwtAuth.Verify(tc.token)
			if err == nil {
				t.Fatalf("expected error for %s, got principal %+v", tc.name, principal)
			}
		})
	}
}
