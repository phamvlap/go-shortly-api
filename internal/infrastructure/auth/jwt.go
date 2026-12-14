package auth

import (
	"bytes"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

type JWTAuth struct {
	secretKey      []byte
	issuer         string
	audience       string
	accessTokenTTL time.Duration
}

var _ ports.JWTAuth = (*JWTAuth)(nil)

func NewJWTAuth(secretKey []byte, issuer, audience string, accessTokenTTL time.Duration) *JWTAuth {
	return &JWTAuth{
		secretKey:      bytes.Clone(secretKey),
		issuer:         issuer,
		audience:       audience,
		accessTokenTTL: accessTokenTTL,
	}
}

func (j *JWTAuth) Issue(userID uuid.UUID) (*ports.AccessToken, error) {
	now := time.Now().UTC()
	exp := now.Add(j.accessTokenTTL)

	c := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    j.issuer,
			Audience:  []string{j.audience},
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	signedToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(j.secretKey)
	if err != nil {
		return nil, err
	}

	return &ports.AccessToken{
		Token:     signedToken,
		ExpiresIn: int64(j.accessTokenTTL.Seconds()),
		IssuedAt:  now.Unix(),
		ExpiresAt: exp.Unix(),
	}, nil
}

func (j *JWTAuth) Verify(token string) (*ports.Principal, error) {
	var c Claims

	_, err := jwt.ParseWithClaims(
		token,
		&c,
		func(token *jwt.Token) (any, error) {
			return j.secretKey, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(j.issuer),
		jwt.WithAudience(j.audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(c.Subject)
	if err != nil {
		return nil, err
	}

	return &ports.Principal{UserID: userID}, nil
}
