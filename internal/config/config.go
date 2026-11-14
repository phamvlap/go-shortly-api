package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	App    AppConfig
	DB     DatabaseConfig
	Redis  RedisConfig
	Resend ResendConfig
}

type AppConfig struct {
	Name      string
	Port      string
	Env       string
	SecretKey string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	UserName string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Host       string
	Port       string
	Password   string
	DB         int
	Username   string
	TLSEnabled bool
}

type ResendConfig struct {
	APIKey    string
	FromEmail string
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}

func getEnvAsInt(name string, defaultValue int) int {
	valueStr := os.Getenv(name)
	if valueStr == "" {
		return defaultValue
	}

	var value int
	_, err := fmt.Sscanf(valueStr, "%d", &value)
	if err != nil {
		return defaultValue
	}

	return value
}

func getEnvAsBool(name string, defaultValue bool) bool {
	valueStr := os.Getenv(name)
	if valueStr == "" {
		return defaultValue
	}

	var value bool
	_, err := fmt.Sscanf(valueStr, "%t", &value)
	if err != nil {
		return defaultValue
	}

	return value
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		App: AppConfig{
			Name:      getEnv("APP_NAME", "shortly-api"),
			Port:      getEnv("APP_PORT", "8080"),
			Env:       getEnv("APP_ENV", "development"),
			SecretKey: getEnv("APP_SECRET_KEY", "default_secret_key"),
		},
		DB: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			UserName: getEnv("DB_USERNAME", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			Name:     getEnv("DB_NAME", "shortly"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Host:       getEnv("REDIS_HOST", "localhost"),
			Port:       getEnv("REDIS_PORT", "6379"),
			Password:   getEnv("REDIS_PASSWORD", ""),
			DB:         getEnvAsInt("REDIS_DB", 0),
			Username:   getEnv("REDIS_USERNAME", ""),
			TLSEnabled: getEnvAsBool("REDIS_TLS_ENABLED", false),
		},
		Resend: ResendConfig{
			APIKey:    getEnv("RESEND_API_KEY", ""),
			FromEmail: getEnv("RESEND_FROM_EMAIL", ""),
		},
	}

	return cfg, nil
}
