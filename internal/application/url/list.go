package url

import (
	"context"
	"strings"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

const (
	ExpirationStatusActive  = "active"
	ExpirationStatusExpired = "expired"

	SortCreatedAtDesc = "created_at:desc"
	SortCreatedAtAsc  = "created_at:asc"
	SortUpdatedAtDesc = "updated_at:desc"
)

type ListURLsInput struct {
	UserID           uuid.UUID
	Query            string
	Status           string
	HasExpiration    *bool
	ExpirationStatus string
	TagID            *uuid.UUID
	Sort             string
	Page             int
	PageSize         int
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
	var status *url.Status
	if rawStatus := strings.ToLower(strings.TrimSpace(input.Status)); rawStatus != "" {
		parsedStatus := url.Status(rawStatus)
		if parsedStatus != url.StatusActive && parsedStatus != url.StatusDisabled {
			return nil, 0, apperrors.ValidationError(
				"invalid status filter",
				url.ErrInvalidStatus,
				apperrors.FieldError{
					Field:   "status",
					Message: "must be active or disabled",
				},
			)
		}
		status = &parsedStatus
	}

	expirationStatus := strings.ToLower(strings.TrimSpace(input.ExpirationStatus))
	if expirationStatus != "" && expirationStatus != ExpirationStatusActive && expirationStatus != ExpirationStatusExpired {
		return nil, 0, apperrors.ValidationError(
			"invalid expiration status filter",
			nil,
			apperrors.FieldError{
				Field:   "expiration_status",
				Message: "must be active or expired",
			},
		)
	}

	sort := strings.ToLower(strings.TrimSpace(input.Sort))
	if sort == "" {
		sort = SortCreatedAtDesc
	} else if sort != SortCreatedAtDesc && sort != SortCreatedAtAsc && sort != SortUpdatedAtDesc {
		return nil, 0, apperrors.ValidationError(
			"invalid sort parameter",
			nil,
			apperrors.FieldError{
				Field:   "sort",
				Message: "must be one of created_at:desc, created_at:asc, or updated_at:desc",
			},
		)
	}

	params := pagination.PageNumberParams{
		Page:     input.Page,
		PageSize: input.PageSize,
	}
	params.Sanitize()

	urls, total, err := uc.urlRepository.List(ctx, input.UserID, ports.ListURLsFilter{
		Query:            strings.TrimSpace(input.Query),
		Status:           status,
		HasExpiration:    input.HasExpiration,
		ExpirationStatus: expirationStatus,
		TagID:            input.TagID,
		Sort:             sort,
		Offset:           params.Offset(),
		Limit:            params.Limit(),
	})
	if err != nil {
		return nil, 0, err
	}

	return urls, total, nil
}
