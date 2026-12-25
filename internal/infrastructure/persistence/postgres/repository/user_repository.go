package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db *gorm.DB
}

var _ ports.UserRepository = (*UserRepository)(nil)

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, entity *user.User) error {
	userModel := mapper.ToUserModel(entity)
	err := gorm.G[model.UserModel](dbFromContext(ctx, r.db)).Create(ctx, userModel)

	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "idx_email_active":
				return user.ErrEmailAlreadyExists
			case "idx_username_active":
				return user.ErrUsernameAlreadyExists
			}
		}
		return err
	}

	entity.CreatedAt = userModel.CreatedAt
	entity.UpdatedAt = userModel.UpdatedAt

	return nil
}

func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	count, err := gorm.G[model.UserModel](dbFromContext(ctx, r.db)).Where("email = ?", email).Count(ctx, "id")
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	userModel, err := gorm.G[model.UserModel](dbFromContext(ctx, r.db)).Where("id = ?", id).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrNotFound
		}
		return nil, err
	}
	return mapper.ToUserEntity(&userModel), nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	userModel, err := gorm.G[model.UserModel](dbFromContext(ctx, r.db)).Where("email = ?", email).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrNotFound
		}
		return nil, err
	}
	return mapper.ToUserEntity(&userModel), nil
}

func (r *UserRepository) FindByEmailForUpdate(ctx context.Context, email string) (*user.User, error) {
	var userModel model.UserModel

	err := dbFromContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("email = ?", email).
		First(&userModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrNotFound
		}
		return nil, err
	}

	return mapper.ToUserEntity(&userModel), nil
}

func (r *UserRepository) MarkEmailAsVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error {
	result := dbFromContext(ctx, r.db).
		Model(&model.UserModel{}).
		Where("id = ? AND email_verified_at IS NULL", userID).
		Update("email_verified_at", verifiedAt)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return user.ErrEmailAlreadyVerified
	}
	return nil
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	result := dbFromContext(ctx, r.db).WithContext(ctx).
		Model(&model.UserModel{}).
		Where("id = ?", userID).
		Update("password", passwordHash)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return user.ErrNotFound
	}
	return nil
}
