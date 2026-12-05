package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/verification_code"
)

type VerificationCodeModel struct {
	BaseModel
	CodeHash  string                    `gorm:"type:varchar(64);not null"`
	Purpose   verification_code.Purpose `gorm:"type:varchar(64);not null"`
	ExpiresAt time.Time                 `gorm:"type:timestamptz;not null"`
	UsedAt    *time.Time                `gorm:"type:timestamptz"`
	UserID    uuid.UUID                 `gorm:"type:uuid;not null"`
	User      *UserModel                `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (VerificationCodeModel) TableName() string {
	return "verification_codes"
}
