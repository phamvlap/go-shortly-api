package response

import (
	"time"

	"github.com/google/uuid"
	domaintag "github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type TagResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PaginatedListTagResponse struct {
	Items []*TagResponse             `json:"items"`
	Meta  pagination.PageNumberMeta  `json:"meta"`
	Links pagination.PageNumberLinks `json:"links"`
}

func ToTagResponse(entity *domaintag.Tag) *TagResponse {
	if entity == nil {
		return nil
	}

	return &TagResponse{
		ID:        entity.ID,
		Name:      entity.Name,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}
