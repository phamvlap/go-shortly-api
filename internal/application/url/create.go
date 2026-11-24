package url

import (
	"context"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/infrastructure/random"
)

const (
	defaultShortCodeLength = 7
	defaultTTL             = 7 * 24 * time.Hour
	maxRetries             = 5
)

type CreateURLInput struct {
	UserID      uuid.UUID `validate:"required,uuid"`
	OriginalURL string    `validate:"required,url"`
}

type CreateURLUseCase struct {
	urlRepository ports.URLRepository
}

func NewCreateURLUseCase(urlRepository ports.URLRepository) *CreateURLUseCase {
	return &CreateURLUseCase{
		urlRepository: urlRepository,
	}
}

func (uc *CreateURLUseCase) Execute(ctx context.Context, input *CreateURLInput) (*url.URL, error) {
	// Validate the input using the validator package
	validate := validator.New()
	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	for attempt := 0; attempt < maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Generate a random short code
		shortCode, err := random.GenerateRandomBase62String(defaultShortCodeLength)
		if err != nil {
			return nil, err
		}

		// Create a new URL entity
		expiresAt := time.Now().UTC().Add(defaultTTL)
		urlEntity, err := url.NewURL(input.UserID, shortCode, input.OriginalURL, &expiresAt)
		if err != nil {
			return nil, err
		}

		// Save the URL entity to the repository
		err = uc.urlRepository.Save(ctx, urlEntity)
		if err == nil {
			return urlEntity, nil
		}

		if errors.Is(err, url.ErrShortCodeAlreadyExists) {
			// If the short code already exists, retry with a new short code
			continue
		}

		// If the error is not related to short code collision, return the error
		return nil, err
	}

	// If we reach here, it means we exhausted the maximum number of retries
	return nil, url.ErrExhaustedRetries
}
