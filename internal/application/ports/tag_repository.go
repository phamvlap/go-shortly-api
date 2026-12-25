package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/tag"
)

type ListTagsFilter struct {
	HasURLsOnly bool
	Offset      int
	Limit       int
}

type TagRepository interface {
	GetOrCreate(ctx context.Context, userID uuid.UUID, name string) (entity *tag.Tag, created bool, err error)
	ListByUser(ctx context.Context, userID uuid.UUID, filter ListTagsFilter) ([]*tag.Tag, int64, error)
	FindByIDsAndUser(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*tag.Tag, error)
}
