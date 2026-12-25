package repository

import (
	"context"
	"errors"
	"strings"
	"time"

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
	db := dbFromContext(ctx, r.db)
	urlModel := mapper.ToURLModel(entity)

	err := gorm.G[model.URLModel](db).Create(ctx, urlModel)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "idx_urls_short_code" {
				return url.ErrShortCodeAlreadyExists
			}
		}
		return err
	}

	if len(entity.Tags) > 0 {
		urlTags := make([]model.URLTagModel, len(entity.Tags))
		for i, t := range entity.Tags {
			urlTags[i] = model.URLTagModel{
				URLID: urlModel.ID,
				TagID: t.ID,
			}
		}
		if err := db.WithContext(ctx).Create(&urlTags).Error; err != nil {
			return err
		}
	}

	entity.CreatedAt = urlModel.CreatedAt
	entity.UpdatedAt = urlModel.UpdatedAt

	return nil
}

func (r *URLRepository) List(ctx context.Context, userID uuid.UUID, filter ports.ListURLsFilter) ([]*url.URL, int64, error) {
	db := dbFromContext(ctx, r.db).WithContext(ctx)

	query := db.Model(&model.URLModel{}).Where("user_id = ?", userID)

	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + escapeLikePattern(q) + "%"
		query = query.Where(
			`(title ILIKE ? ESCAPE '\' OR short_code ILIKE ? ESCAPE '\' OR original_url ILIKE ? ESCAPE '\')`,
			pattern,
			pattern,
			pattern,
		)
	}

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	if filter.HasExpiration != nil {
		if *filter.HasExpiration {
			query = query.Where("expires_at IS NOT NULL")
		} else {
			query = query.Where("expires_at IS NULL")
		}
	}

	now := time.Now().UTC()
	switch filter.ExpirationStatus {
	case "active":
		query = query.Where("(expires_at IS NULL OR expires_at > ?)", now)
	case "expired":
		query = query.Where("expires_at IS NOT NULL AND expires_at <= ?", now)
	}

	if filter.TagID != nil {
		subQuery := db.Model(&model.URLTagModel{}).
			Select("url_tags.url_id").
			Where("url_tags.tag_id = ?", *filter.TagID)
		query = query.Where("id IN (?)", subQuery)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []*url.URL{}, 0, nil
	}

	orderClause := resolveURLSortOrder(filter.Sort)

	var urlModels []model.URLModel
	if err := query.
		Order(orderClause).
		Offset(filter.Offset).
		Limit(filter.Limit).
		Find(&urlModels).Error; err != nil {
		return nil, 0, err
	}

	urlIDs := make([]uuid.UUID, len(urlModels))
	urlEntities := make([]*url.URL, len(urlModels))
	for i := range urlModels {
		urlIDs[i] = urlModels[i].ID
		urlEntities[i] = mapper.ToURLEntity(&urlModels[i])
	}

	tagsByURLID, err := r.loadTagsForURLs(ctx, db, urlIDs)
	if err != nil {
		return nil, 0, err
	}
	for _, entity := range urlEntities {
		if tags, ok := tagsByURLID[entity.ID]; ok {
			entity.Tags = tags
		}
	}

	return urlEntities, total, nil
}

func escapeLikePattern(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)
	return replacer.Replace(s)
}

func resolveURLSortOrder(sort string) string {
	switch sort {
	case "created_at:asc":
		return "created_at ASC, id ASC"
	case "updated_at:desc":
		return "updated_at DESC, id DESC"
	default:
		return "created_at DESC, id DESC"
	}
}

func (r *URLRepository) GetByID(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*url.URL, error) {
	db := dbFromContext(ctx, r.db)

	urlModel, err := gorm.G[model.URLModel](db).Where("user_id = ? AND id = ?", userID, urlID).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, url.ErrNotFound
		}
		return nil, err
	}

	urlEntity := mapper.ToURLEntity(&urlModel)

	tagsByURLID, err := r.loadTagsForURLs(ctx, db, []uuid.UUID{urlEntity.ID})
	if err != nil {
		return nil, err
	}
	if tags, ok := tagsByURLID[urlEntity.ID]; ok {
		urlEntity.Tags = tags
	}

	return urlEntity, nil
}

func (r *URLRepository) GetByIDForUpdate(ctx context.Context, userID uuid.UUID, urlID uuid.UUID) (*url.URL, error) {
	db := dbFromContext(ctx, r.db)

	var urlModel model.URLModel
	err := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND id = ?", userID, urlID).
		First(&urlModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, url.ErrNotFound
		}
		return nil, err
	}

	urlEntity := mapper.ToURLEntity(&urlModel)

	tagsByURLID, err := r.loadTagsForURLs(ctx, db, []uuid.UUID{urlEntity.ID})
	if err != nil {
		return nil, err
	}
	if tags, ok := tagsByURLID[urlEntity.ID]; ok {
		urlEntity.Tags = tags
	}

	return urlEntity, nil
}

func (r *URLRepository) Update(ctx context.Context, entity *url.URL, replaceTags bool) error {
	db := dbFromContext(ctx, r.db).WithContext(ctx)

	updates := map[string]any{
		"original_url": entity.OriginalURL,
		"title":        entity.Title,
		"status":       entity.Status,
		"expires_at":   entity.ExpiresAt,
		"updated_at":   entity.UpdatedAt,
	}

	tx := db.Model(&model.URLModel{}).
		Where("user_id = ? AND id = ?", entity.UserID, entity.ID).
		Updates(updates)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return url.ErrNotFound
	}

	if replaceTags {
		if err := db.Where("url_id = ?", entity.ID).Delete(&model.URLTagModel{}).Error; err != nil {
			return err
		}
		if len(entity.Tags) > 0 {
			urlTags := make([]model.URLTagModel, len(entity.Tags))
			for i, t := range entity.Tags {
				urlTags[i] = model.URLTagModel{
					URLID: entity.ID,
					TagID: t.ID,
				}
			}
			if err := db.Create(&urlTags).Error; err != nil {
				return err
			}
		}
	}

	return nil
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
		return "", url.ErrNotFound
	}

	return deleted.ShortCode, nil
}

func (r *URLRepository) GetByShortCode(ctx context.Context, shortCode string) (*url.URL, error) {
	urlModel, err := gorm.G[model.URLModel](dbFromContext(ctx, r.db)).Where("short_code = ?", shortCode).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, url.ErrNotFound
		}
		return nil, err
	}

	urlEntity := mapper.ToURLEntity(&urlModel)
	return urlEntity, nil
}

type urlTagRow struct {
	URLID   uuid.UUID `gorm:"column:url_id"`
	TagID   uuid.UUID `gorm:"column:tag_id"`
	TagName string    `gorm:"column:tag_name"`
}

func (r *URLRepository) loadTagsForURLs(ctx context.Context, db *gorm.DB, urlIDs []uuid.UUID) (map[uuid.UUID][]url.URLTag, error) {
	if len(urlIDs) == 0 {
		return map[uuid.UUID][]url.URLTag{}, nil
	}

	var rows []urlTagRow
	err := db.WithContext(ctx).
		Model(&model.URLTagModel{}).
		Select("url_tags.url_id, tags.id AS tag_id, tags.name AS tag_name").
		Joins("JOIN tags ON tags.id = url_tags.tag_id AND tags.deleted_at IS NULL").
		Where("url_tags.url_id IN ?", urlIDs).
		Order("lower(tags.name) ASC, tags.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID][]url.URLTag, len(urlIDs))
	for _, row := range rows {
		result[row.URLID] = append(result[row.URLID], url.URLTag{
			ID:   row.TagID,
			Name: row.TagName,
		})
	}

	return result, nil
}
