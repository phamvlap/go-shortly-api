package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App     AppConfig
	DB      DatabaseConfig
	Redis   RedisConfig
	Resend  ResendConfig
	Auth    AuthConfig
	Swagger SwaggerConfig
}

type SwaggerConfig struct {
	Enabled       bool
	Path          string
	Host          string
	BasePath      string
	PersistAuth   bool
	FilterEnabled bool
}

type AppConfig struct {
	Name      string
	Port      string
	Env       string
	SecretKey []byte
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

func (c RedisConfig) GetAddress() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

type AuthConfig struct {
	JWTSecretKey    []byte
	JWTIssuer       string
	JWTAudience     string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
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

	appEnv := getEnv("APP_ENV", "development")

	cfg := &Config{
		App: AppConfig{
			Name:      getEnv("APP_NAME", "shortly-api"),
			Port:      getEnv("APP_PORT", "8080"),
			Env:       appEnv,
			SecretKey: []byte(getEnv("APP_SECRET_KEY", "default_secret_key")),
		},
		Swagger: SwaggerConfig{
			Enabled:       getEnvAsBool("SWAGGER_ENABLED", appEnv != "production"),
			Path:          getEnv("SWAGGER_PATH", "/swagger/*"),
			Host:          getEnv("SWAGGER_HOST", ""),
			BasePath:      getEnv("SWAGGER_BASE_PATH", "/"),
			PersistAuth:   getEnvAsBool("SWAGGER_PERSIST_AUTH", true),
			FilterEnabled: getEnvAsBool("SWAGGER_FILTER_ENABLED", true),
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
		Auth: AuthConfig{
			JWTSecretKey:    []byte(getEnv("AUTH_JWT_SECRET_KEY", "default_jwt_secret_key")),
			JWTIssuer:       getEnv("AUTH_JWT_ISSUER", "shortly-api"),
			JWTAudience:     getEnv("AUTH_JWT_AUDIENCE", "shortly-api"),
			AccessTokenTTL:  time.Duration(getEnvAsInt("AUTH_ACCESS_TOKEN_TTL", 15)) * time.Minute,
			RefreshTokenTTL: time.Duration(getEnvAsInt("AUTH_REFRESH_TOKEN_TTL", 7*24*60)) * time.Minute, // 7 days
		},
	}

	return cfg, nil
}
