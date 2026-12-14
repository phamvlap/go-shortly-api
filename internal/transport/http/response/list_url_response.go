package response

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type ListURLResponse struct {
	ID          uuid.UUID  `json:"id"`
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	Status      string     `json:"status"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

type PaginatedListURLResponse struct {
	Items []*ListURLResponse         `json:"items"`
	Meta  pagination.PageNumberMeta  `json:"meta"`
	Links pagination.PageNumberLinks `json:"links"`
}

func ToListURLResponse(entity *url.URL, shortURL string) *ListURLResponse {
	if entity == nil {
		return nil
	}

	return &ListURLResponse{
		ID:          entity.ID,
		ShortCode:   entity.ShortCode,
		ShortURL:    shortURL,
		OriginalURL: entity.OriginalURL,
		Status:      string(entity.Status),
		ExpiresAt:   entity.ExpiresAt,
	}
}
