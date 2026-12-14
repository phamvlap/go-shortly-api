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

func ToUserEntity(m *model.UserModel) *user.User {
	if m == nil {
		return nil
	}

	return &user.User{
		ID:              m.ID,
		Email:           m.Email,
		Username:        m.Username,
		Password:        m.Password,
		IsSuperUser:     m.IsSuperUser,
		EmailVerifiedAt: m.EmailVerifiedAt,
		Status:          m.Status,
		SuspendedAt:     m.SuspendedAt,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}
