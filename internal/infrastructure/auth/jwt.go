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
	accessTokenTTL int64
}

func NewJWTAuth(secretKey []byte, issuer, audience string, accessTokenTTL int64) *JWTAuth {
	return &JWTAuth{
		secretKey:      bytes.Clone(secretKey),
		issuer:         issuer,
		audience:       audience,
		accessTokenTTL: accessTokenTTL,
	}
}

func (j *JWTAuth) Issue(userID uuid.UUID) (*ports.AccessToken, error) {
	now := time.Now().UTC()
	exp := now.Add(time.Duration(j.accessTokenTTL))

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
		AccessToken: signedToken,
		ExpiresIn:   j.accessTokenTTL,
		IssuedAt:    now.Unix(),
		ExpiredAt:   exp.Unix(),
	}, nil
}

func (j *JWTAuth) Verify(token string) (*ports.Principal, error) {
	var c Claims

	_, err := jwt.ParseWithClaims(
		token,
		&c,
		func(token *jwt.Token) (interface{}, error) {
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

	userId, err := uuid.Parse(c.Subject)
	if err != nil {
		return nil, err
	}

	return &ports.Principal{UserID: userId}, nil
}
