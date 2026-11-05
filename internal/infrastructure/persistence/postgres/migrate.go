package postgres

import (
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.UserModel{},
	)

	if err != nil {
		return err
	}

	return nil
}
