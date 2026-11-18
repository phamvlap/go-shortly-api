package repository

import (
	"context"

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

	err := gorm.G[model.RefreshTokenModel](r.db).Create(ctx, refreshTokenModel)
	if err != nil {
		return err
	}

	entity.CreatedAt = refreshTokenModel.CreatedAt
	entity.UpdatedAt = refreshTokenModel.UpdatedAt

	return nil
}

func (r *RefreshTokenRepository) FindByTokenHashForUpdate(ctx context.Context, tokenHash string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		_, err := gorm.G[model.RefreshTokenModel](tx, clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", tokenHash).First(ctx)
		if err != nil {
			return err
		}
		return nil
	})
}

func (r *RefreshTokenRepository) RevokeByUserID(ctx context.Context, userID uuid.UUID) error {
	return nil
}

func (r *RefreshTokenRepository) RevokeByFamilyID(ctx context.Context, familyID uuid.UUID) error {
	return nil
}
