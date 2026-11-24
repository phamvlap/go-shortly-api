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

func ToGetURLDetailsResponse(url *url.URL, shortURL string) *GetURLDetailsResponse {
	if url == nil {
		return nil
	}

	return &GetURLDetailsResponse{
		ID:          url.ID,
		ShortCode:   url.ShortCode,
		ShortURL:    shortURL,
		OriginalURL: url.OriginalURL,
		Status:      string(url.Status),
		ExpiresAt:   url.ExpiresAt,
	}
}
