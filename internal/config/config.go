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
	EnvDevelopment = "development"
	EnvStaging     = "staging"
	EnvProduction  = "production"

	defaultAppSecretKey       = "default_secret_key"
	defaultJWTSecretKey       = "default_jwt_secret_key"
	defaultClickVisitorSecret = "default_click_visitor_secret"
	minSecretKeyLength        = 32
)

type Config struct {
	App       AppConfig
	DB        DatabaseConfig
	Redis     RedisConfig
	Resend    ResendConfig
	Auth      AuthConfig
	Swagger   SwaggerConfig
	Click     ClickConfig
	HTTPProxy HTTPProxyConfig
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

func (a AppConfig) IsDevelopment() bool {
	return strings.EqualFold(strings.TrimSpace(a.Env), EnvDevelopment)
}

func (a AppConfig) IsStaging() bool {
	return strings.EqualFold(strings.TrimSpace(a.Env), EnvStaging)
}

func (a AppConfig) IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(a.Env), EnvProduction)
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

type ClickConfig struct {
	Enabled       bool
	BufferSize    int
	BatchSize     int
	FlushInterval time.Duration
	TaskMaxRetry  int
	TaskTimeout   time.Duration
	VisitorSecret []byte
}

type HTTPProxyConfig struct {
	TrustProxy     bool
	TrustedProxies []string
	ProxyHeader    string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	appEnv := strings.TrimSpace(getEnv("APP_ENV", EnvDevelopment))
	appPort := getEnv("APP_PORT", "8080")
	defaultBaseURL := fmt.Sprintf("http://localhost:%s", appPort)

	appCfg := AppConfig{
		Name:      getEnv("APP_NAME", "shortly-api"),
		Port:      appPort,
		BaseURL:   strings.TrimRight(strings.TrimSpace(getEnv("APP_BASE_URL", defaultBaseURL)), "/"),
		Env:       appEnv,
		SecretKey: []byte(getEnv("APP_SECRET_KEY", defaultAppSecretKey)),
	}

	cfg := &Config{
		App: appCfg,
		Swagger: SwaggerConfig{
			Enabled:       getEnvAsBool("SWAGGER_ENABLED", !appCfg.IsProduction()),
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
		Click: ClickConfig{
			Enabled:       getEnvAsBool("CLICK_TRACKING_ENABLED", false),
			BufferSize:    getEnvAsInt("CLICK_BUFFER_SIZE", 10000),
			BatchSize:     getEnvAsInt("CLICK_BATCH_SIZE", 200),
			FlushInterval: getEnvAsDuration("CLICK_FLUSH_INTERVAL", time.Second),
			TaskMaxRetry:  getEnvAsInt("CLICK_TASK_MAX_RETRY", 5),
			TaskTimeout:   getEnvAsDuration("CLICK_TASK_TIMEOUT", 30*time.Second),
			VisitorSecret: []byte(getEnv("CLICK_VISITOR_SECRET", defaultClickVisitorSecret)),
		},
		HTTPProxy: HTTPProxyConfig{
			TrustProxy:     getEnvAsBool("HTTP_TRUST_PROXY", false),
			TrustedProxies: getEnvAsStringSlice("HTTP_TRUSTED_PROXIES"),
			ProxyHeader:    strings.TrimSpace(getEnv("HTTP_PROXY_HEADER", "X-Forwarded-For")),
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

	isDevelopment := c.App.IsDevelopment()

	if err := validateSecret("APP_SECRET_KEY", c.App.SecretKey, defaultAppSecretKey, isDevelopment); err != nil {
		return err
	}
	if err := validateSecret("AUTH_JWT_SECRET_KEY", c.Auth.JWTSecretKey, defaultJWTSecretKey, isDevelopment); err != nil {
		return err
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

	if c.Click.Enabled {
		if c.Click.BufferSize <= 0 {
			return errors.New("CLICK_BUFFER_SIZE must be greater than 0")
		}
		if c.Click.BatchSize <= 0 {
			return errors.New("CLICK_BATCH_SIZE must be greater than 0")
		}
		if c.Click.FlushInterval <= 0 {
			return errors.New("CLICK_FLUSH_INTERVAL must be greater than 0")
		}
		if c.Click.TaskMaxRetry < 0 {
			return errors.New("CLICK_TASK_MAX_RETRY must be greater than or equal to 0")
		}
		if c.Click.TaskTimeout <= 0 {
			return errors.New("CLICK_TASK_TIMEOUT must be greater than 0")
		}
		if err := validateSecret("CLICK_VISITOR_SECRET", c.Click.VisitorSecret, defaultClickVisitorSecret, isDevelopment); err != nil {
			return err
		}
	}

	if c.HTTPProxy.TrustProxy {
		c.HTTPProxy.ProxyHeader = strings.TrimSpace(c.HTTPProxy.ProxyHeader)
		if c.HTTPProxy.ProxyHeader == "" {
			return errors.New("HTTP_PROXY_HEADER must not be empty when HTTP_TRUST_PROXY is true")
		}
	}

	return nil
}

func validateSecret(name string, secret []byte, defaultValue string, isDevelopment bool) error {
	if len(secret) == 0 {
		return fmt.Errorf("%s must not be empty", name)
	}
	if !isDevelopment {
		if string(secret) == defaultValue {
			return fmt.Errorf("%s must not use the default value outside %s", name, EnvDevelopment)
		}
		if len(secret) < minSecretKeyLength {
			return fmt.Errorf("%s must be at least %d bytes outside %s", name, minSecretKeyLength, EnvDevelopment)
		}
	}
	return nil
}
