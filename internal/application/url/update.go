package url

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type UpdateURLInput struct {
	UserID       uuid.UUID   `json:"user_id" validate:"required,uuid"`
	URLID        uuid.UUID   `json:"url_id" validate:"required,uuid"`
	OriginalURL  *string     `json:"original_url"`
	TitleSet     bool        `json:"-"`
	Title        *string     `json:"title"`
	Status       *url.Status `json:"status"`
	ExpiresAtSet bool        `json:"-"`
	ExpiresAt    *time.Time  `json:"expires_at"`
	TagIDsSet    bool        `json:"-"`
	TagIDs       []uuid.UUID `json:"tag_ids"`
}

type UpdateURLUseCase struct {
	txManager     ports.TransactionManager
	urlRepository ports.URLRepository
	tagRepository ports.TagRepository
	urlCache      ports.URLCache
	blockedHosts  map[string]struct{}
}

func NewUpdateURLUseCase(
	txManager ports.TransactionManager,
	urlRepository ports.URLRepository,
	tagRepository ports.TagRepository,
	urlCache ports.URLCache,
	blockedHosts ...string,
) *UpdateURLUseCase {
	return &UpdateURLUseCase{
		txManager:     txManager,
		urlRepository: urlRepository,
		tagRepository: tagRepository,
		urlCache:      urlCache,
		blockedHosts:  buildBlockedHostsSet(blockedHosts),
	}
}

func (uc *UpdateURLUseCase) Execute(ctx context.Context, input UpdateURLInput) (*url.URL, error) {
	if err := validate.Struct(input); err != nil {
		return nil, err
	}

	var originalURL *string
	if input.OriginalURL != nil {
		trimmed := strings.TrimSpace(*input.OriginalURL)
		if err := ValidateOriginalURL(trimmed, uc.blockedHosts); err != nil {
			return nil, err
		}
		originalURL = &trimmed
	}

	var title *string
	if input.TitleSet {
		normalizedTitle, err := NormalizeAndValidateTitle(input.Title)
		if err != nil {
			return nil, err
		}
		title = normalizedTitle
	}

	var status *url.Status
	if input.Status != nil {
		normalized := url.Status(strings.ToLower(strings.TrimSpace(string(*input.Status))))
		if normalized != url.StatusActive && normalized != url.StatusDisabled {
			return nil, apperrors.ValidationError(
				"invalid URL status",
				url.ErrInvalidStatus,
				apperrors.FieldError{
					Field:   "status",
					Message: "must be active or disabled",
				},
			)
		}
		status = &normalized
	}

	var expiresAt *time.Time
	if input.ExpiresAtSet && input.ExpiresAt != nil {
		if err := ValidateExpiresAt(input.ExpiresAt, time.Now().UTC()); err != nil {
			return nil, err
		}
		utc := input.ExpiresAt.UTC()
		expiresAt = &utc
	}

	var tagIDs []uuid.UUID
	if input.TagIDsSet {
		normalizedIDs, err := NormalizeAndValidateTagIDs(input.TagIDs)
		if err != nil {
			return nil, err
		}
		tagIDs = normalizedIDs
	}

	var updated *url.URL
	err := uc.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		entity, err := uc.urlRepository.GetByIDForUpdate(txCtx, input.UserID, input.URLID)
		if err != nil {
			return err
		}

		if originalURL != nil {
			entity.OriginalURL = *originalURL
		}
		if input.TitleSet {
			entity.Title = title
		}
		if status != nil {
			entity.Status = *status
		}
		if input.ExpiresAtSet {
			entity.ExpiresAt = expiresAt
		}
		if input.TagIDsSet {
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
				urlTags := make([]url.URLTag, len(foundTags))
				for i, t := range foundTags {
					urlTags[i] = url.URLTag{
						ID:   t.ID,
						Name: t.Name,
					}
				}
				entity.Tags = urlTags
			} else {
				entity.Tags = []url.URLTag{}
			}
		}

		entity.UpdatedAt = time.Now().UTC()

		if err := uc.urlRepository.Update(txCtx, entity, input.TagIDsSet); err != nil {
			return err
		}

		updated = entity
		return nil
	})
	if err != nil {
		return nil, err
	}

	if cacheErr := uc.urlCache.Delete(ctx, updated.ShortCode); cacheErr != nil {
		slog.WarnContext(
			ctx,
			"failed to invalidate URL cache after update",
			"url_id", input.URLID,
			"short_code", updated.ShortCode,
			"error", cacheErr,
		)
	}

	return updated, nil
}
