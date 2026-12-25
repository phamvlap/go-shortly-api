package model

import (
	"github.com/google/uuid"
)

type TagModel struct {
	BaseModel
	UserID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_tags_user_name,priority:1,where:deleted_at IS NULL"`
	Name   string    `gorm:"type:varchar(50);not null;uniqueIndex:idx_tags_user_name,expression:lower(name),priority:2"`

	User *UserModel `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (TagModel) TableName() string {
	return "tags"
}

type URLTagModel struct {
	URLID uuid.UUID `gorm:"column:url_id;type:uuid;primaryKey"`
	TagID uuid.UUID `gorm:"column:tag_id;type:uuid;primaryKey;index:idx_url_tags_tag_id"`

	URL *URLModel `gorm:"foreignKey:URLID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Tag *TagModel `gorm:"foreignKey:TagID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (URLTagModel) TableName() string {
	return "url_tags"
}
