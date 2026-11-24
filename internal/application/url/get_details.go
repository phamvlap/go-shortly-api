package url

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type GetURLDetailsInput struct {
	UserID uuid.UUID
	UrlID  uuid.UUID
}

type GetURLDetailsUseCase struct {
	urlRepository ports.URLRepository
}

func NewGetURLDetailsUseCase(urlRepository ports.URLRepository) *GetURLDetailsUseCase {
	return &GetURLDetailsUseCase{
		urlRepository: urlRepository,
	}
}

func (uc *GetURLDetailsUseCase) Execute(ctx context.Context, input GetURLDetailsInput) (*url.URL, error) {
	urlEntity, err := uc.urlRepository.GetByID(ctx, input.UserID, input.UrlID)
	if err != nil {
		return nil, err
	}

	return urlEntity, nil
}
