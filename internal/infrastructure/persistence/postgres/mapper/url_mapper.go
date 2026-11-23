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
		Status:      entity.Status,
		ExpiresAt:   entity.ExpiresAt,
	}
}

func ToURLEntity(model *model.URLModel) *url.URL {
	if model == nil {
		return nil
	}

	return &url.URL{
		ID:          model.ID,
		UserID:      model.UserID,
		ShortCode:   model.ShortCode,
		OriginalURL: model.OriginalURL,
		Status:      model.Status,
		ExpiresAt:   model.ExpiresAt,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}
