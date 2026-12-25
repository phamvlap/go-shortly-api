package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

type VerificationCodeModel struct {
	BaseModel
	CodeHash  string                   `gorm:"type:varchar(64);not null;index:idx_verification_codes_hash_purpose,priority:1,where:deleted_at IS NULL"`
	Purpose   verificationcode.Purpose `gorm:"type:varchar(64);not null;index:idx_verification_codes_hash_purpose,priority:2;index:idx_verification_codes_user_purpose_created,priority:2"`
	ExpiresAt time.Time                `gorm:"type:timestamptz;not null"`
	UsedAt    *time.Time               `gorm:"type:timestamptz"`
	UserID    uuid.UUID                `gorm:"type:uuid;not null;index:idx_verification_codes_user_purpose_created,priority:1,where:deleted_at IS NULL;index:idx_verification_codes_user_purpose_created,expression:created_at,sort:desc,priority:3"`
	User      *UserModel               `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (VerificationCodeModel) TableName() string {
	return "verification_codes"
}
