package url

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

type DeleteURLInput struct {
	UserID uuid.UUID
	UrlID  uuid.UUID
}

type DeleteURLUseCase struct {
	urlRepository ports.URLRepository
}

func NewDeleteURLUseCase(urlRepository ports.URLRepository) *DeleteURLUseCase {
	return &DeleteURLUseCase{
		urlRepository: urlRepository,
	}
}

func (uc *DeleteURLUseCase) Execute(ctx context.Context, input DeleteURLInput) error {
	return uc.urlRepository.Delete(ctx, input.UserID, input.UrlID)
}
