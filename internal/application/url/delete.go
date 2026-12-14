package url

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

type DeleteURLInput struct {
	UserID uuid.UUID
	URLID  uuid.UUID
}

type DeleteURLUseCase struct {
	urlRepository ports.URLRepository
	urlCache      ports.URLCache
}

func NewDeleteURLUseCase(urlRepository ports.URLRepository, urlCache ports.URLCache) *DeleteURLUseCase {
	return &DeleteURLUseCase{
		urlRepository: urlRepository,
		urlCache:      urlCache,
	}
}

func (uc *DeleteURLUseCase) Execute(ctx context.Context, input DeleteURLInput) error {
	shortCode, err := uc.urlRepository.Delete(ctx, input.UserID, input.URLID)
	if err != nil {
		return err
	}

	if uc.urlCache != nil && shortCode != "" {
		if cacheErr := uc.urlCache.Delete(ctx, shortCode); cacheErr != nil {
			slog.WarnContext(
				ctx,
				"failed to invalidate URL cache after deletion",
				"url_id", input.URLID,
				"short_code", shortCode,
				"error", cacheErr,
			)
		}
	}

	return nil
}
