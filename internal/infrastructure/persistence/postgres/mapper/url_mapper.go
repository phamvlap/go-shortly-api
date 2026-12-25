package mapper

import (
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
)

func ToURLModel(entity *url.URL) *model.URLModel {
	if entity == nil {
		return nil
	}

	return &model.URLModel{
		BaseModel: model.BaseModel{
			ID:        entity.ID,
			CreatedAt: entity.CreatedAt,
			UpdatedAt: entity.UpdatedAt,
		},
		UserID:      entity.UserID,
		ShortCode:   entity.ShortCode,
		OriginalURL: entity.OriginalURL,
		Title:       entity.Title,
		Status:      entity.Status,
		ExpiresAt:   entity.ExpiresAt,
	}
}

func ToURLEntity(m *model.URLModel) *url.URL {
	if m == nil {
		return nil
	}

	return &url.URL{
		ID:          m.ID,
		UserID:      m.UserID,
		ShortCode:   m.ShortCode,
		OriginalURL: m.OriginalURL,
		Title:       m.Title,
		Status:      m.Status,
		Tags:        []url.URLTag{},
		ExpiresAt:   m.ExpiresAt,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
