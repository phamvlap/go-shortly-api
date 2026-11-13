package model

import (
	"time"

	"github.com/google/uuid"
)

type Purpose string

const (
	PurposeEmailVerification Purpose = "email_verification"
	PurposePasswordReset     Purpose = "password_reset"
)

type VerificationCodeModel struct {
	BaseModel
	CodeHash  string     `gorm:"type:varchar(64);not null"`
	Purpose   Purpose    `gorm:"type:varchar(64);not null"`
	ExpiresAt time.Time  `gorm:"type:timestamptz;not null"`
	UsedAt    *time.Time `gorm:"type:timestamptz"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null"`
	User      UserModel  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (VerificationCodeModel) TableName() string {
	return "verification_codes"
}
