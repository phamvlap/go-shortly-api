package model

type UserModel struct {
	BaseModel
	Email    string `gorm:"type:varchar(256);not null" json:"email"`
	Username string `gorm:"type:varchar(256);unique;not null" json:"username"`
	Password string `gorm:"type:varchar(256);not null" json:"password"`
}

func (UserModel) TableName() string {
	return "users"
}
