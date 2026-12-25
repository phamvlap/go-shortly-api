package mapper

import (
	"github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
)

func ToTagModel(entity *tag.Tag) *model.TagModel {
	if entity == nil {
		return nil
	}

	return &model.TagModel{
		BaseModel: model.BaseModel{
			ID:        entity.ID,
			CreatedAt: entity.CreatedAt,
			UpdatedAt: entity.UpdatedAt,
		},
		UserID: entity.UserID,
		Name:   entity.Name,
	}
}

func ToTagEntity(m *model.TagModel) *tag.Tag {
	if m == nil {
		return nil
	}

	return &tag.Tag{
		ID:        m.ID,
		UserID:    m.UserID,
		Name:      m.Name,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
