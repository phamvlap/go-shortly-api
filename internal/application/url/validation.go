package url

import (
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

const (
	maxOriginalURLLength  = 2048
	minExpirationLeadTime = time.Minute
)

func buildBlockedHostsSet(blockedHosts []string) map[string]struct{} {
	blocked := make(map[string]struct{}, len(blockedHosts))
	for _, host := range blockedHosts {
		host = strings.ToLower(strings.TrimSpace(host))
		if host != "" {
			blocked[host] = struct{}{}
		}
	}
	return blocked
}

func ValidateOriginalURL(rawURL string, blockedHosts map[string]struct{}) error {
	if len(rawURL) > maxOriginalURLLength {
		return apperrors.ValidationError(
			"invalid original URL",
			domainurl.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: fmt.Sprintf("must not exceed %d characters", maxOriginalURLLength),
			},
		)
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return apperrors.ValidationError(
			"invalid original URL",
			domainurl.ErrInvalidOriginalURL,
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
			domainurl.ErrInvalidOriginalURL,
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
			domainurl.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "must include a valid host",
			},
		)
	}

	if _, isBlocked := blockedHosts[hostname]; isBlocked {
		return apperrors.ValidationError(
			"invalid original URL",
			domainurl.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "cannot shorten URLs pointing to this service",
			},
		)
	}

	if _, isBlocked := blockedHosts[strings.ToLower(parsed.Host)]; isBlocked {
		return apperrors.ValidationError(
			"invalid original URL",
			domainurl.ErrInvalidOriginalURL,
			apperrors.FieldError{
				Field:   "original_url",
				Message: "cannot shorten URLs pointing to this service",
			},
		)
	}

	return nil
}

func NormalizeAndValidateTitle(title *string) (*string, error) {
	if title == nil {
		return nil, nil
	}

	trimmed := strings.TrimSpace(*title)
	if trimmed == "" {
		return nil, nil
	}

	if utf8.RuneCountInString(trimmed) > domainurl.MaxTitleLength {
		return nil, apperrors.ValidationError(
			"invalid URL title",
			domainurl.ErrInvalidTitle,
			apperrors.FieldError{
				Field:   "title",
				Message: fmt.Sprintf("must not exceed %d characters", domainurl.MaxTitleLength),
			},
		)
	}

	return &trimmed, nil
}

func ValidateExpiresAt(expiresAt *time.Time, now time.Time) error {
	if expiresAt == nil {
		return nil
	}

	if !expiresAt.UTC().After(now.UTC().Add(minExpirationLeadTime)) {
		return apperrors.ValidationError(
			"invalid expiration timestamp",
			domainurl.ErrInvalidExpiresAt,
			apperrors.FieldError{
				Field:   "expires_at",
				Message: "must be at least 1 minute in the future",
			},
		)
	}

	return nil
}

func NormalizeAndValidateTagIDs(tagIDs []uuid.UUID) ([]uuid.UUID, error) {
	if len(tagIDs) == 0 {
		return nil, nil
	}

	seen := make(map[uuid.UUID]struct{}, len(tagIDs))
	unique := make([]uuid.UUID, 0, len(tagIDs))

	for _, id := range tagIDs {
		if id == uuid.Nil {
			return nil, apperrors.ValidationError(
				"invalid tag IDs",
				domainurl.ErrInvalidTagIDs,
				apperrors.FieldError{
					Field:   "tag_ids",
					Message: "must not contain nil UUIDs",
				},
			)
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}

	if len(unique) > domainurl.MaxTagsPerURL {
		return nil, apperrors.ValidationError(
			"invalid tag IDs",
			domainurl.ErrInvalidTagIDs,
			apperrors.FieldError{
				Field:   "tag_ids",
				Message: fmt.Sprintf("must not exceed %d tags", domainurl.MaxTagsPerURL),
			},
		)
	}

	return unique, nil
}
