package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/refresh_token"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RefreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, entity *refresh_token.RefreshToken) error {
	refreshTokenModel := mapper.ToRefreshTokenModel(entity)

	err := gorm.G[model.RefreshTokenModel](dbFromContext(ctx, r.db)).Create(ctx, refreshTokenModel)
	if err != nil {
		return err
	}

	entity.CreatedAt = refreshTokenModel.CreatedAt
	entity.UpdatedAt = refreshTokenModel.UpdatedAt

	return nil
}

func (r *RefreshTokenRepository) FindByTokenHashForUpdate(ctx context.Context, tokenHash []byte) (*refresh_token.RefreshToken, error) {
	var refreshTokenModel model.RefreshTokenModel

	err := dbFromContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("token_hash = ?", tokenHash).
		First(&refreshTokenModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, refresh_token.ErrNotFound
	}

	if err != nil {
		return nil, err

	}

	return mapper.ToRefreshTokenEntity(&refreshTokenModel), nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error {
	result := dbFromContext(ctx, r.db).
		Model(&model.RefreshTokenModel{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", revokedAt)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return refresh_token.ErrInvalidToken
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeByFamilyID(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) error {
	return dbFromContext(ctx, r.db).
		Model(&model.RefreshTokenModel{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", revokedAt).Error
}
