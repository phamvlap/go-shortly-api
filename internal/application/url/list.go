package url

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type ListURLsInput struct {
	UserID   uuid.UUID
	Page     int
	PageSize int
}

type ListURLsUseCase struct {
	urlRepository ports.URLRepository
}

func NewListURLsUseCase(urlRepository ports.URLRepository) *ListURLsUseCase {
	return &ListURLsUseCase{
		urlRepository: urlRepository,
	}
}

func (uc *ListURLsUseCase) Execute(ctx context.Context, input ListURLsInput) ([]*url.URL, int64, error) {
	params := pagination.PageNumberParams{
		Page:     input.Page,
		PageSize: input.PageSize,
	}
	params.Sanitize()

	urls, total, err := uc.urlRepository.List(ctx, input.UserID, params.Offset(), params.Limit())
	if err != nil {
		return nil, 0, err
	}

	return urls, total, nil
}
