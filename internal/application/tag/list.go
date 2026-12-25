package tag

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type ListTagsInput struct {
	UserID      uuid.UUID
	HasURLsOnly bool
	Page        int
	PageSize    int
}

type ListTagsUseCase struct {
	tagRepository ports.TagRepository
}

func NewListTagsUseCase(tagRepository ports.TagRepository) *ListTagsUseCase {
	return &ListTagsUseCase{
		tagRepository: tagRepository,
	}
}

func (uc *ListTagsUseCase) Execute(ctx context.Context, input ListTagsInput) ([]*tag.Tag, int64, error) {
	params := pagination.PageNumberParams{
		Page:     input.Page,
		PageSize: input.PageSize,
	}
	params.Sanitize()

	tags, total, err := uc.tagRepository.ListByUser(ctx, input.UserID, ports.ListTagsFilter{
		HasURLsOnly: input.HasURLsOnly,
		Offset:      params.Offset(),
		Limit:       params.Limit(),
	})
	if err != nil {
		return nil, 0, err
	}

	return tags, total, nil
}
