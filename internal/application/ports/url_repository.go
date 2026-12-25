package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type ListURLsFilter struct {
	Query            string
	Status           *url.Status
	HasExpiration    *bool
	ExpirationStatus string
	TagID            *uuid.UUID
	Sort             string
	Offset           int
	Limit            int
}

type URLRepository interface {
	Save(ctx context.Context, entity *url.URL) error
	List(ctx context.Context, userID uuid.UUID, filter ListURLsFilter) ([]*url.URL, int64, error)
	GetByID(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*url.URL, error)
	GetByIDForUpdate(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*url.URL, error)
	Update(ctx context.Context, entity *url.URL, replaceTags bool) error
	Delete(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (string, error)
	GetByShortCode(ctx context.Context, shortCode string) (*url.URL, error)
}
