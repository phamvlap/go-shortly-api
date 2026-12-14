package postgres

import (
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func constructPostgresDSN(host string, port string, user string, password string, dbName string, sslMode string) string {
	return "host=" + host + " port=" + port + " user=" + user + " password=" + password + " dbname=" + dbName + " sslmode=" + sslMode + " search_path=public"
}

func NewConnection(host string, port string, user string, password string, dbName string, sslMode string) (*gorm.DB, error) {
	dsn := constructPostgresDSN(host, port, user, password, dbName, sslMode)

	db, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{
			TranslateError: true,
		},
	)
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(5 * time.Hour)
	sqlDB.SetConnMaxIdleTime(30 * time.Hour)

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, err
	}

	return db, nil
}
