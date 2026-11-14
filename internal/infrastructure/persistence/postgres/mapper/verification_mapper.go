package mapper

import (
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
)

func ToVerificationCodeModel(entity *verification_code.VerificationCode) *model.VerificationCodeModel {
	if entity == nil {
		return nil
	}

	return &model.VerificationCodeModel{
		BaseModel: model.BaseModel{
			ID:        entity.ID,
			CreatedAt: entity.CreatedAt,
			UpdatedAt: entity.UpdatedAt,
		},
		CodeHash:  entity.CodeHash,
		Purpose:   entity.Purpose,
		ExpiresAt: entity.ExpiresAt,
		UsedAt:    entity.UsedAt,
		UserID:    entity.UserID,
	}
}

func ToVerificationCodeEntity(model *model.VerificationCodeModel) *verification_code.VerificationCode {
	if model == nil {
		return nil
	}

	return &verification_code.VerificationCode{
		ID:        model.ID,
		CodeHash:  model.CodeHash,
		Purpose:   model.Purpose,
		ExpiresAt: model.ExpiresAt,
		UsedAt:    model.UsedAt,
		UserID:    model.UserID,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}
}
