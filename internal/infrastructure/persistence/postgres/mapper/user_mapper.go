package mapper

import (
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
)

func ToUserModel(entity *user.User) *model.UserModel {
	if entity == nil {
		return nil
	}

	return &model.UserModel{
		BaseModel: model.BaseModel{
			ID:        entity.ID,
			CreatedAt: entity.CreatedAt,
			UpdatedAt: entity.UpdatedAt,
		},
		Email:           entity.Email,
		Username:        entity.Username,
		Password:        entity.Password,
		IsSuperUser:     entity.IsSuperUser,
		EmailVerifiedAt: entity.EmailVerifiedAt,
		Status:          entity.Status,
		SuspendedAt:     entity.SuspendedAt,
	}
}

func ToUserEntity(model *model.UserModel) *user.User {
	if model == nil {
		return nil
	}

	return &user.User{
		ID:              model.ID,
		Email:           model.Email,
		Username:        model.Username,
		Password:        model.Password,
		IsSuperUser:     model.IsSuperUser,
		EmailVerifiedAt: model.EmailVerifiedAt,
		Status:          model.Status,
		SuspendedAt:     model.SuspendedAt,
		CreatedAt:       model.CreatedAt,
		UpdatedAt:       model.UpdatedAt,
	}
}
