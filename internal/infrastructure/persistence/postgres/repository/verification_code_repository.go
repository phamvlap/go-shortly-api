package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *VerificationCodeRepository) FindLatestByUserIDForUpdate(ctx context.Context, userID uuid.UUID, purpose verification_code.Purpose) (*verification_code.VerificationCode, error) {
	var verificationCodeModel model.VerificationCodeModel

	err := dbFromContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND purpose = ?", userID, purpose).
		Order("created_at DESC").
		First(&verificationCodeModel).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, verification_code.ErrNotFound
		}
		return nil, err
	}
	return mapper.ToVerificationCodeEntity(&verificationCodeModel), nil
}

func (r *VerificationCodeRepository) MarkAsUsed(ctx context.Context, codeID uuid.UUID, usedAt time.Time) error {
	result := dbFromContext(ctx, r.db).
		Model(&model.VerificationCodeModel{}).
		Where("id = ? AND used_at IS NULL", codeID).
		Update("used_at", usedAt)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return verification_code.ErrExpiredOrUsed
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
