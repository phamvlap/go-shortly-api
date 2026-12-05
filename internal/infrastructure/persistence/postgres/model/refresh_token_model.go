package model

import (
	"time"

	"github.com/google/uuid"
)

type RefreshTokenModel struct {
	BaseModel
	UserID    uuid.UUID  `gorm:"type:uuid;not null"`
	FamilyID  uuid.UUID  `gorm:"type:uuid;not null"`
	TokenHash []byte     `gorm:"type:bytea;not null"`
	ExpiresAt time.Time  `gorm:"type:timestamptz;not null"`
	RevokedAt *time.Time `gorm:"type:timestamptz"`

	User *UserModel `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (RefreshTokenModel) TableName() string {
	return "refresh_tokens"
}
