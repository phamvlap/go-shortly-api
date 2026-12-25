package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type URLModel struct {
	BaseModel
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index:idx_urls_user_created,priority:1,where:deleted_at IS NULL;index:idx_urls_user_created,expression:created_at,sort:desc,priority:2;index:idx_urls_user_created,expression:id,sort:desc,priority:3"`
	ShortCode   string     `gorm:"type:varchar(255);uniqueIndex:idx_urls_short_code,where:deleted_at IS NULL;not null"`
	OriginalURL string     `gorm:"type:text;not null"`
	Title       *string    `gorm:"type:varchar(255)"`
	Status      url.Status `gorm:"type:varchar(20);not null"`
	ExpiresAt   *time.Time `gorm:"type:timestamptz"`

	User *UserModel `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (URLModel) TableName() string {
	return "urls"
}
