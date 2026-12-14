package mapper

import (
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
)

func ToVerificationCodeModel(entity *verificationcode.VerificationCode) *model.VerificationCodeModel {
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

func ToVerificationCodeEntity(m *model.VerificationCodeModel) *verificationcode.VerificationCode {
	if m == nil {
		return nil
	}

	return &verificationcode.VerificationCode{
		ID:        m.ID,
		CodeHash:  m.CodeHash,
		Purpose:   m.Purpose,
		ExpiresAt: m.ExpiresAt,
		UsedAt:    m.UsedAt,
		UserID:    m.UserID,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
