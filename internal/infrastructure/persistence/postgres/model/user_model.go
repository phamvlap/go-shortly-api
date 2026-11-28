package model

import (
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type UserModel struct {
	BaseModel
	Email           string      `gorm:"type:varchar(256);not null;uniqueIndex:idx_email_active,where:deleted_at IS NULL" json:"email"`
	Username        string      `gorm:"type:varchar(256);not null;uniqueIndex:idx_username_active,where:deleted_at IS NULL" json:"username"`
	Password        string      `gorm:"type:varchar(256);not null" json:"password"`
	IsSuperUser     bool        `gorm:"type:boolean;default:false" json:"is_superuser"`
	EmailVerifiedAt *time.Time  `gorm:"type:timestamptz" json:"email_verified_at"`
	Status          user.Status `gorm:"type:varchar(20);not null;default:'active'" json:"status"`
	SuspendedAt     *time.Time  `gorm:"type:timestamptz" json:"suspended_at"`
}

func (UserModel) TableName() string {
	return "users"
}
