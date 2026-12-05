package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultAppSecretKey = "default_secret_key"
	defaultJWTSecretKey = "default_jwt_secret_key"
	minSecretKeyLength  = 32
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
	BaseURL   string
	Env       string
	SecretKey []byte
}

func (a AppConfig) BaseHost() string {
	parsed, err := url.Parse(a.BaseURL)
	if err != nil {
		return ""
	}
	return parsed.Host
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
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	appEnv := getEnv("APP_ENV", "development")
	appPort := getEnv("APP_PORT", "8080")
	defaultBaseURL := fmt.Sprintf("http://localhost:%s", appPort)

	cfg := &Config{
		App: AppConfig{
			Name:      getEnv("APP_NAME", "shortly-api"),
			Port:      appPort,
			BaseURL:   strings.TrimRight(strings.TrimSpace(getEnv("APP_BASE_URL", defaultBaseURL)), "/"),
			Env:       appEnv,
			SecretKey: []byte(getEnv("APP_SECRET_KEY", defaultAppSecretKey)),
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
			JWTSecretKey:    []byte(getEnv("AUTH_JWT_SECRET_KEY", defaultJWTSecretKey)),
			JWTIssuer:       getEnv("AUTH_JWT_ISSUER", "shortly-api"),
			JWTAudience:     getEnv("AUTH_JWT_AUDIENCE", "shortly-api"),
			AccessTokenTTL:  time.Duration(getEnvAsInt("AUTH_ACCESS_TOKEN_TTL", 15)) * time.Minute,
			RefreshTokenTTL: time.Duration(getEnvAsInt("AUTH_REFRESH_TOKEN_TTL", 7*24*60)) * time.Minute, // 7 days
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	c.App.BaseURL = strings.TrimRight(strings.TrimSpace(c.App.BaseURL), "/")
	if c.App.BaseURL == "" {
		return errors.New("APP_BASE_URL must not be empty")
	}
	parsedBaseURL, err := url.ParseRequestURI(c.App.BaseURL)
	if err != nil || (parsedBaseURL.Scheme != "http" && parsedBaseURL.Scheme != "https") || parsedBaseURL.Hostname() == "" {
		return errors.New("APP_BASE_URL must be a valid http or https URL")
	}

	if len(c.App.SecretKey) == 0 {
		return errors.New("APP_SECRET_KEY must not be empty")
	}
	if len(c.Auth.JWTSecretKey) == 0 {
		return errors.New("AUTH_JWT_SECRET_KEY must not be empty")
	}
	if strings.TrimSpace(c.Auth.JWTIssuer) == "" {
		return errors.New("AUTH_JWT_ISSUER must not be empty")
	}
	if strings.TrimSpace(c.Auth.JWTAudience) == "" {
		return errors.New("AUTH_JWT_AUDIENCE must not be empty")
	}
	if c.Auth.AccessTokenTTL <= 0 {
		return errors.New("AUTH_ACCESS_TOKEN_TTL must be greater than 0")
	}
	if c.Auth.RefreshTokenTTL <= 0 {
		return errors.New("AUTH_REFRESH_TOKEN_TTL must be greater than 0")
	}

	if !strings.EqualFold(strings.TrimSpace(c.App.Env), "development") {
		if string(c.App.SecretKey) == defaultAppSecretKey {
			return errors.New("APP_SECRET_KEY must not use the default value outside development")
		}
		if len(c.App.SecretKey) < minSecretKeyLength {
			return fmt.Errorf("APP_SECRET_KEY must be at least %d bytes outside development", minSecretKeyLength)
		}
		if string(c.Auth.JWTSecretKey) == defaultJWTSecretKey {
			return errors.New("AUTH_JWT_SECRET_KEY must not use the default value outside development")
		}
		if len(c.Auth.JWTSecretKey) < minSecretKeyLength {
			return fmt.Errorf("AUTH_JWT_SECRET_KEY must be at least %d bytes outside development", minSecretKeyLength)
		}
	}

	return nil
}
