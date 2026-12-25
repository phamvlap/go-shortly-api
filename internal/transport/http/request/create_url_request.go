package request

import "time"

type CreateURLRequest struct {
	OriginalURL string     `json:"original_url" binding:"required"`
	Title       *string    `json:"title" extensions:"x-nullable"`
	ExpiresAt   *time.Time `json:"expires_at" extensions:"x-nullable" format:"date-time"`
	TagIDs      []string   `json:"tag_ids"`
}
