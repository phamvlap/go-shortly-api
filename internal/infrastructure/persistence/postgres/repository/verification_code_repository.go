package repository

import (
	"context"

	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type VerificationCodeRepository struct {
	db *gorm.DB
}

func NewVerificationCodeRepository(db *gorm.DB) *VerificationCodeRepository {
	return &VerificationCodeRepository{db: db}
}

func (r *VerificationCodeRepository) Save(ctx context.Context, entity *verification_code.VerificationCode) error {
	verificationCodeModel := mapper.ToVerificationCodeModel(entity)

	err := gorm.G[model.VerificationCodeModel](r.db).Create(ctx, verificationCodeModel)
	if err != nil {
		return err
	}

	entity.CreatedAt = verificationCodeModel.CreatedAt
	entity.UpdatedAt = verificationCodeModel.UpdatedAt

	return nil
}
