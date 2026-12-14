package response

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type CreateURLResponse struct {
	ID          uuid.UUID  `json:"id"`
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

func ToCreateURLResponse(entity *url.URL, shortURL string) *CreateURLResponse {
	if entity == nil {
		return nil
	}

	return &CreateURLResponse{
		ID:          entity.ID,
		ShortCode:   entity.ShortCode,
		ShortURL:    shortURL,
		OriginalURL: entity.OriginalURL,
		ExpiresAt:   entity.ExpiresAt,
	}
}
