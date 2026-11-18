package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/mapper"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, entity *user.User) error {
	userModel := mapper.ToUseModel(entity)
	err := gorm.G[model.UserModel](r.db).Create(ctx, userModel)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "idx_email_active" {
				return user.ErrEmailAlreadyExists

			} else if pgErr.ConstraintName == "idx_username_active" {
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
	count, err := gorm.G[model.UserModel](r.db).Where("email = ?", email).Count(ctx, "id")
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	userModel, err := gorm.G[model.UserModel](r.db).Where("id = ?", id).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrUserNotFound
		}
		return nil, err
	}
	return mapper.ToUserEntity(&userModel), nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	userModel, err := gorm.G[model.UserModel](r.db).Where("email = ?", email).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrUserNotFound
		}
		return nil, err
	}
	return mapper.ToUserEntity(&userModel), nil
}

func (r *UserRepository) MarkEmailAsVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error {
	updates := model.UserModel{
		EmailVerifiedAt: &verifiedAt,
	}
	rowAffected, err := gorm.G[model.UserModel](r.db).Where("id = ?", userID).Updates(ctx, updates)
	if err != nil {
		return err
	}
	if rowAffected == 0 {
		return user.ErrUserNotFound
	}
	return nil
}
