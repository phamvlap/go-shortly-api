package url

import (
	"context"
	"errors"
	neturl "net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/pkg/random"
)

const (
	defaultShortCodeLength = 7
	defaultTTL             = 7 * 24 * time.Hour
	maxRetries             = 5
	maxOriginalURLLength   = 2048
)

type CreateURLInput struct {
	UserID      uuid.UUID `json:"user_id" validate:"required,uuid"`
	OriginalURL string    `json:"original_url" validate:"required,max=2048"`
}

type CreateURLUseCase struct {
	urlRepository ports.URLRepository
	blockedHosts  map[string]struct{}
}

func NewCreateURLUseCase(urlRepository ports.URLRepository, blockedHosts ...string) *CreateURLUseCase {
	blocked := make(map[string]struct{}, len(blockedHosts))
	for _, host := range blockedHosts {
		host = strings.ToLower(strings.TrimSpace(host))
		if host != "" {
			blocked[host] = struct{}{}
		}
	}

	return &CreateURLUseCase{
		urlRepository: urlRepository,
		blockedHosts:  blocked,
	}
}

func (uc *CreateURLUseCase) Execute(ctx context.Context, input CreateURLInput) (*url.URL, error) {
	input.OriginalURL = strings.TrimSpace(input.OriginalURL)

	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	if err := uc.validateOriginalURL(input.OriginalURL); err != nil {
		return nil, err
	}

	for range maxRetries {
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

func (uc *CreateURLUseCase) validateOriginalURL(rawURL string) error {
	if len(rawURL) > maxOriginalURLLength {
		return apperrors.ValidationError(
			"invalid original URL",
			url.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "must not exceed 2048 characters",
			},
		)
	}

	parsed, err := neturl.ParseRequestURI(rawURL)
	if err != nil {
		return apperrors.ValidationError(
			"invalid original URL",
			url.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "must be a valid http or https URL",
			},
		)
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return apperrors.ValidationError(
			"invalid original URL",
			url.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "must use http or https scheme",
			},
		)
	}

	hostname := strings.ToLower(parsed.Hostname())
	if hostname == "" {
		return apperrors.ValidationError(
			"invalid original URL",
			url.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "must include a valid host",
			},
		)
	}

	if _, isBlocked := uc.blockedHosts[hostname]; isBlocked {
		return apperrors.ValidationError(
			"invalid original URL",
			url.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "cannot shorten URLs pointing to this service",
			},
		)
	}

	if _, isBlocked := uc.blockedHosts[strings.ToLower(parsed.Host)]; isBlocked {
		return apperrors.ValidationError(
			"invalid original URL",
			url.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "cannot shorten URLs pointing to this service",
			},
		)
	}

	return nil
}
