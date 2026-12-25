package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/refreshtoken"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RefreshTokenRepository struct {
	db *gorm.DB
}

var _ ports.RefreshTokenRepository = (*RefreshTokenRepository)(nil)

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, entity *refreshtoken.RefreshToken) error {
	refreshTokenModel := mapper.ToRefreshTokenModel(entity)

	err := gorm.G[model.RefreshTokenModel](dbFromContext(ctx, r.db)).Create(ctx, refreshTokenModel)
	if err != nil {
		return err
	}

	entity.CreatedAt = refreshTokenModel.CreatedAt
	entity.UpdatedAt = refreshTokenModel.UpdatedAt

	return nil
}

func (r *RefreshTokenRepository) FindByTokenHashForUpdate(ctx context.Context, tokenHash []byte) (*refreshtoken.RefreshToken, error) {
	var refreshTokenModel model.RefreshTokenModel

	err := dbFromContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("token_hash = ?", tokenHash).
		First(&refreshTokenModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, refreshtoken.ErrNotFound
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
		return refreshtoken.ErrInvalidToken
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeByFamilyID(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) error {
	return dbFromContext(ctx, r.db).
		Model(&model.RefreshTokenModel{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", revokedAt).Error
}

func (r *RefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error {
	return dbFromContext(ctx, r.db).WithContext(ctx).
		Model(&model.RefreshTokenModel{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
}
