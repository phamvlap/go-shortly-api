package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type URLRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) *URLRepository {
	return &URLRepository{
		db: db,
	}
}

func (r *URLRepository) Save(ctx context.Context, entity *url.URL) error {
	urlModel := mapper.ToURLModel(entity)
	err := gorm.G[model.URLModel](r.db).Create(ctx, urlModel)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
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
