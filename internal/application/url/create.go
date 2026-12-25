package url

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/pkg/random"
)

const maxRetries = 5

type CreateURLInput struct {
	UserID      uuid.UUID   `json:"user_id" validate:"required,uuid"`
	OriginalURL string      `json:"original_url" validate:"required"`
	Title       *string     `json:"title"`
	ExpiresAt   *time.Time  `json:"expires_at"`
	TagIDs      []uuid.UUID `json:"tag_ids"`
}

type CreateURLUseCase struct {
	txManager     ports.TransactionManager
	urlRepository ports.URLRepository
	tagRepository ports.TagRepository
	blockedHosts  map[string]struct{}
}

func NewCreateURLUseCase(
	txManager ports.TransactionManager,
	urlRepository ports.URLRepository,
	tagRepository ports.TagRepository,
	blockedHosts ...string,
) *CreateURLUseCase {
	return &CreateURLUseCase{
		txManager:     txManager,
		urlRepository: urlRepository,
		tagRepository: tagRepository,
		blockedHosts:  buildBlockedHostsSet(blockedHosts),
	}
}

func (uc *CreateURLUseCase) Execute(ctx context.Context, input CreateURLInput) (*url.URL, error) {
	input.OriginalURL = strings.TrimSpace(input.OriginalURL)

	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	if err := ValidateOriginalURL(input.OriginalURL, uc.blockedHosts); err != nil {
		return nil, err
	}

	title, err := NormalizeAndValidateTitle(input.Title)
	if err != nil {
		return nil, err
	}

	var expiresAt *time.Time
	if input.ExpiresAt != nil {
		if err := ValidateExpiresAt(input.ExpiresAt, time.Now().UTC()); err != nil {
			return nil, err
		}
		utc := input.ExpiresAt.UTC()
		expiresAt = &utc
	}

	tagIDs, err := NormalizeAndValidateTagIDs(input.TagIDs)
	if err != nil {
		return nil, err
	}

	for range maxRetries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		shortCode, err := random.GenerateFromCharset(url.ShortCodeAlphabet, url.DefaultShortCodeLength)
		if err != nil {
			return nil, err
		}

		var created *url.URL
		err = uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
			var urlTags []url.URLTag
			if len(tagIDs) > 0 {
				if uc.tagRepository == nil {
					return apperrors.ValidationError(
						"invalid tag IDs",
						url.ErrInvalidTagIDs,
						apperrors.FieldError{
							Field:   "tag_ids",
							Message: "one or more tags were not found",
						},
					)
				}
				foundTags, findErr := uc.tagRepository.FindByIDsAndUser(txCtx, input.UserID, tagIDs)
				if findErr != nil {
					return findErr
				}
				if len(foundTags) != len(tagIDs) {
					return apperrors.ValidationError(
						"invalid tag IDs",
						url.ErrInvalidTagIDs,
						apperrors.FieldError{
							Field:   "tag_ids",
							Message: "one or more tags were not found",
						},
					)
				}
				urlTags = make([]url.URLTag, len(foundTags))
				for i, t := range foundTags {
					urlTags[i] = url.URLTag{
						ID:   t.ID,
						Name: t.Name,
					}
				}
			}

			urlEntity, newErr := url.NewURL(input.UserID, shortCode, input.OriginalURL, title, expiresAt, urlTags)
			if newErr != nil {
				return newErr
			}

			if saveErr := uc.urlRepository.Save(txCtx, urlEntity); saveErr != nil {
				return saveErr
			}

			created = urlEntity
			return nil
		})
		if err == nil {
			return created, nil
		}

		if errors.Is(err, url.ErrShortCodeAlreadyExists) {
			continue
		}

		return nil, err
	}

	return nil, url.ErrExhaustedRetries
}
