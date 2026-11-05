package model

type UserModel struct {
	BaseModel
	Email    string `gorm:"type:varchar(256);not null;uniqueIndex:idx_email_active,where:deleted_at IS NULL" json:"email"`
	Username string `gorm:"type:varchar(256);not null;uniqueIndex:idx_username_active,where:deleted_at IS NULL" json:"username"`
	Password string `gorm:"type:varchar(256);not null" json:"password"`
}

func (UserModel) TableName() string {
	return "users"
}
