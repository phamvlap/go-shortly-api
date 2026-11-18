package ports

import "github.com/google/uuid"

type AccessToken struct {
	AccessToken string
	ExpiresIn   int64
	IssuedAt    int64
	ExpiredAt   int64
}

type Principal struct {
	UserID uuid.UUID
}

type JWTAuth interface {
	Issue(userID uuid.UUID) (*AccessToken, error)
	Verify(token string) (*Principal, error)
}
