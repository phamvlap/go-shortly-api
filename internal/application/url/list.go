package url

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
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
	offset := (input.Page - 1) * input.PageSize
	limit := input.PageSize

	urls, total, err := uc.urlRepository.List(ctx, input.UserID, offset, limit)
	if err != nil {
		return nil, 0, err
	}

	return urls, total, nil
}
