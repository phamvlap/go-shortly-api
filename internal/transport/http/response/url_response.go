package response

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type URLTagResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type URLResponse struct {
	ID          uuid.UUID        `json:"id"`
	ShortCode   string           `json:"short_code"`
	ShortURL    string           `json:"short_url"`
	OriginalURL string           `json:"original_url"`
	Title       *string          `json:"title" extensions:"x-nullable"`
	Status      string           `json:"status"`
	Tags        []URLTagResponse `json:"tags"`
	ExpiresAt   *time.Time       `json:"expires_at" extensions:"x-nullable"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type PaginatedURLResponse struct {
	Items []*URLResponse             `json:"items"`
	Meta  pagination.PageNumberMeta  `json:"meta"`
	Links pagination.PageNumberLinks `json:"links"`
}

func ToURLResponse(entity *url.URL, shortURL string) *URLResponse {
	if entity == nil {
		return nil
	}

	tags := make([]URLTagResponse, len(entity.Tags))
	for i, t := range entity.Tags {
		tags[i] = URLTagResponse{
			ID:   t.ID,
			Name: t.Name,
		}
	}

	return &URLResponse{
		ID:          entity.ID,
		ShortCode:   entity.ShortCode,
		ShortURL:    shortURL,
		OriginalURL: entity.OriginalURL,
		Title:       entity.Title,
		Status:      string(entity.Status),
		Tags:        tags,
		ExpiresAt:   entity.ExpiresAt,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}
