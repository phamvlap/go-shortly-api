package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type URLRepository struct {
	db *gorm.DB
}

var _ ports.URLRepository = (*URLRepository)(nil)

func NewURLRepository(db *gorm.DB) *URLRepository {
	return &URLRepository{
		db: db,
	}
}

func (r *URLRepository) Save(ctx context.Context, entity *url.URL) error {
	urlModel := mapper.ToURLModel(entity)
	err := gorm.G[model.URLModel](dbFromContext(ctx, r.db)).Create(ctx, urlModel)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "idx_urls_short_code" {
				return url.ErrShortCodeAlreadyExists
			}
		}
		return err
	}

	entity.CreatedAt = urlModel.CreatedAt
	entity.UpdatedAt = urlModel.UpdatedAt

	return nil
}

func (r *URLRepository) List(ctx context.Context, userID uuid.UUID, offset int, limit int) ([]*url.URL, int64, error) {
	var urlModels []model.URLModel

	// Build the base query to count total items and fetch paginated results
	query := gorm.G[model.URLModel](dbFromContext(ctx, r.db)).Where("user_id = ?", userID)

	// Count total items for pagination metadata
	total, err := query.Count(ctx, "id")
	if err != nil {
		return nil, 0, err
	}

	// If there are no items, return an empty slice and total count of 0
	if total == 0 {
		return []*url.URL{}, 0, nil
	}

	// Fetch paginated results with offset and limit
	urlModels, err = query.Offset(offset).Limit(limit).Order("created_at DESC, id DESC").Find(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Map the URL models to URL entities
	urlEntities := make([]*url.URL, len(urlModels))
	for i, urlModel := range urlModels {
		urlEntities[i] = mapper.ToURLEntity(&urlModel)
	}

	return urlEntities, total, nil
}

func (r *URLRepository) GetByID(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*url.URL, error) {
	urlModel, err := gorm.G[model.URLModel](dbFromContext(ctx, r.db)).Where("user_id = ? AND id = ?", userID, urlID).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, url.ErrURLNotFound
		}
		return nil, err
	}

	urlEntity := mapper.ToURLEntity(&urlModel)
	return urlEntity, nil
}

func (r *URLRepository) Delete(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (string, error) {
	var deleted model.URLModel
	tx := dbFromContext(ctx, r.db).WithContext(ctx).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "short_code"}}}).
		Where("user_id = ? AND id = ?", userID, urlID).
		Delete(&deleted)
	if tx.Error != nil {
		return "", tx.Error
	}

	if tx.RowsAffected == 0 {
		return "", url.ErrURLNotFound
	}

	return deleted.ShortCode, nil
}

func (r *URLRepository) GetByShortCode(ctx context.Context, shortCode string) (*url.URL, error) {
	urlModel, err := gorm.G[model.URLModel](dbFromContext(ctx, r.db)).Where("short_code = ?", shortCode).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, url.ErrURLNotFound
		}
		return nil, err
	}

	urlEntity := mapper.ToURLEntity(&urlModel)
	return urlEntity, nil
}
