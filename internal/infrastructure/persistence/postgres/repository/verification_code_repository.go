package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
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

	err := gorm.G[model.VerificationCodeModel](dbFromContext(ctx, r.db)).Create(ctx, verificationCodeModel)
	if err != nil {
		return err
	}

	entity.CreatedAt = verificationCodeModel.CreatedAt
	entity.UpdatedAt = verificationCodeModel.UpdatedAt

	return nil
}

func (r *VerificationCodeRepository) FindLatestActiveByUserID(ctx context.Context, userID uuid.UUID, purpose verification_code.Purpose) (*verification_code.VerificationCode, error) {
	verificationCodeModel, err := gorm.G[model.VerificationCodeModel](dbFromContext(ctx, r.db)).Where("user_id = ? AND purpose = ? AND used_at IS NULL AND expires_at > NOW()", userID, purpose).
		Order("created_at DESC").
		First(ctx)

	if err != nil {
		return nil, err
	}
	return mapper.ToVerificationCodeEntity(&verificationCodeModel), nil
}

func (r *VerificationCodeRepository) MarkAsUsed(ctx context.Context, codeID uuid.UUID, usedAt time.Time) error {
	updates := model.VerificationCodeModel{
		UsedAt: &usedAt,
	}
	_, err := gorm.G[model.VerificationCodeModel](dbFromContext(ctx, r.db)).Where("id = ?", codeID).Updates(ctx, updates)
	if err != nil {
		return err
	}
	return nil
}

func (r *VerificationCodeRepository) InvalidatePreviousActiveCodes(ctx context.Context, userID uuid.UUID, purpose verification_code.Purpose) error {
	_, err := gorm.G[model.VerificationCodeModel](dbFromContext(ctx, r.db)).Where("user_id = ? AND purpose = ? AND used_at IS NULL AND expires_at > NOW()", userID, purpose).Delete(ctx)
	if err != nil {
		return err
	}
	return nil
}
