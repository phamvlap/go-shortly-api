package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type VerificationCodeRepository struct {
	db *gorm.DB
}

var _ ports.VerificationCodeRepository = (*VerificationCodeRepository)(nil)

func NewVerificationCodeRepository(db *gorm.DB) *VerificationCodeRepository {
	return &VerificationCodeRepository{db: db}
}

func (r *VerificationCodeRepository) Save(ctx context.Context, entity *verificationcode.VerificationCode) error {
	verificationCodeModel := mapper.ToVerificationCodeModel(entity)

	err := gorm.G[model.VerificationCodeModel](dbFromContext(ctx, r.db)).Create(ctx, verificationCodeModel)
	if err != nil {
		return err
	}

	entity.CreatedAt = verificationCodeModel.CreatedAt
	entity.UpdatedAt = verificationCodeModel.UpdatedAt

	return nil
}

func (r *VerificationCodeRepository) FindLatestByUserIDForUpdate(ctx context.Context, userID uuid.UUID, purpose verificationcode.Purpose) (*verificationcode.VerificationCode, error) {
	var verificationCodeModel model.VerificationCodeModel

	err := dbFromContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND purpose = ?", userID, purpose).
		Order("created_at DESC").
		First(&verificationCodeModel).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, verificationcode.ErrNotFound
		}
		return nil, err
	}
	return mapper.ToVerificationCodeEntity(&verificationCodeModel), nil
}

func (r *VerificationCodeRepository) FindByCodeHashForUpdate(ctx context.Context, codeHash string, purpose verificationcode.Purpose) (*verificationcode.VerificationCode, error) {
	var verificationCodeModel model.VerificationCodeModel

	err := dbFromContext(ctx, r.db).WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("code_hash = ? AND purpose = ?", codeHash, purpose).
		First(&verificationCodeModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, verificationcode.ErrNotFound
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
		return verificationcode.ErrExpiredOrUsed
	}
	return nil
}

func (r *VerificationCodeRepository) InvalidatePreviousActiveCodes(ctx context.Context, userID uuid.UUID, purpose verificationcode.Purpose) error {
	_, err := gorm.G[model.VerificationCodeModel](dbFromContext(ctx, r.db)).Where("user_id = ? AND purpose = ? AND used_at IS NULL AND expires_at > NOW()", userID, purpose).Delete(ctx)
	if err != nil {
		return err
	}
	return nil
}
