package request

import "time"

type UpdateURLRequest struct {
	OriginalURL Optional[string]    `json:"original_url" swaggertype:"string"`
	Title       Optional[string]    `json:"title" swaggertype:"string" extensions:"x-nullable"`
	Status      Optional[string]    `json:"status" swaggertype:"string"`
	ExpiresAt   Optional[time.Time] `json:"expires_at" swaggertype:"string" format:"date-time" extensions:"x-nullable"`
	TagIDs      Optional[[]string]  `json:"tag_ids" swaggertype:"array,string"`
}
