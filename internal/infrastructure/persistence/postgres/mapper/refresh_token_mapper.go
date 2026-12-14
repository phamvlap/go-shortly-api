package mapper

import (
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
)

func ToRefreshTokenModel(entity *refresh_token.RefreshToken) *model.RefreshTokenModel {
	if entity == nil {
		return nil
	}

	return &model.RefreshTokenModel{
		BaseModel: model.BaseModel{
			ID:        entity.ID,
			CreatedAt: entity.CreatedAt,
			UpdatedAt: entity.UpdatedAt,
		},
		UserID:    entity.UserID,
		FamilyID:  entity.FamilyID,
		TokenHash: entity.TokenHash,
		ExpiresAt: entity.ExpiresAt,
		RevokedAt: entity.RevokedAt,
	}
}

func ToRefreshTokenEntity(m *model.RefreshTokenModel) *refresh_token.RefreshToken {
	if m == nil {
		return nil
	}

	return &refresh_token.RefreshToken{
		ID:        m.ID,
		UserID:    m.UserID,
		FamilyID:  m.FamilyID,
		TokenHash: m.TokenHash,
		ExpiresAt: m.ExpiresAt,
		RevokedAt: m.RevokedAt,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
