package response

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type GetURLDetailsResponse struct {
	ID          uuid.UUID  `json:"id"`
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	Status      string     `json:"status"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

func ToGetURLDetailsResponse(entity *url.URL, shortURL string) *GetURLDetailsResponse {
	if entity == nil {
		return nil
	}

	return &GetURLDetailsResponse{
		ID:          entity.ID,
		ShortCode:   entity.ShortCode,
		ShortURL:    shortURL,
		OriginalURL: entity.OriginalURL,
		Status:      string(entity.Status),
		ExpiresAt:   entity.ExpiresAt,
	}
}
