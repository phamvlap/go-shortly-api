package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type URLModel struct {
	BaseModel
	UserID      uuid.UUID  `gorm:"type:uuid;not null"`
	ShortCode   string     `gorm:"type:varchar(255);uniqueIndex;not null"`
	OriginalURL string     `gorm:"type:text;not null"`
	Status      url.Status `gorm:"type:varchar(20);not null"`
	ExpiresAt   *time.Time `gorm:"type:timestamptz"`

	User *UserModel `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (URLModel) TableName() string {
	return "urls"
}
