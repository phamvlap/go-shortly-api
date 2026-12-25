package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/tag"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TagRepository struct {
	db *gorm.DB
}

var _ ports.TagRepository = (*TagRepository)(nil)

func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) GetOrCreate(ctx context.Context, userID uuid.UUID, name string) (*tag.Tag, bool, error) {
	entity, err := tag.NewTag(userID, name)
	if err != nil {
		return nil, false, err
	}

	db := dbFromContext(ctx, r.db).WithContext(ctx)
	tagModel := mapper.ToTagModel(entity)

	res := db.Clauses(clause.OnConflict{DoNothing: true}).Create(tagModel)
	if res.Error != nil {
		return nil, false, res.Error
	}
	if res.RowsAffected == 1 {
		entity.CreatedAt = tagModel.CreatedAt
		entity.UpdatedAt = tagModel.UpdatedAt
		return entity, true, nil
	}

	existing, err := gorm.G[model.TagModel](db).Where("user_id = ? AND lower(name) = lower(?)", userID, name).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, tag.ErrNotFound
		}
		return nil, false, err
	}

	return mapper.ToTagEntity(&existing), false, nil
}

func (r *TagRepository) ListByUser(ctx context.Context, userID uuid.UUID, filter ports.ListTagsFilter) ([]*tag.Tag, int64, error) {
	db := dbFromContext(ctx, r.db).WithContext(ctx)

	query := db.Model(&model.TagModel{}).
		Where("user_id = ?", userID)

	if filter.HasURLsOnly {
		subQuery := db.Model(&model.URLTagModel{}).
			Select("url_tags.tag_id").
			Joins("JOIN urls ON urls.id = url_tags.url_id AND urls.deleted_at IS NULL").
			Where("urls.user_id = ?", userID)
		query = query.Where("id IN (?)", subQuery)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []*tag.Tag{}, 0, nil
	}

	var tagModels []model.TagModel
	if err := query.
		Order("created_at DESC, id DESC").
		Offset(filter.Offset).
		Limit(filter.Limit).
		Find(&tagModels).Error; err != nil {
		return nil, 0, err
	}

	entities := make([]*tag.Tag, len(tagModels))
	for i := range tagModels {
		entities[i] = mapper.ToTagEntity(&tagModels[i])
	}

	return entities, total, nil
}

func (r *TagRepository) FindByIDsAndUser(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]*tag.Tag, error) {
	if len(ids) == 0 {
		return []*tag.Tag{}, nil
	}

	tagModels, err := gorm.G[model.TagModel](dbFromContext(ctx, r.db)).
		Where("user_id = ? AND id IN ?", userID, ids).
		Order("lower(name) ASC, id ASC").
		Find(ctx)
	if err != nil {
		return nil, err
	}

	entities := make([]*tag.Tag, len(tagModels))
	for i := range tagModels {
		entities[i] = mapper.ToTagEntity(&tagModels[i])
	}

	return entities, nil
}
