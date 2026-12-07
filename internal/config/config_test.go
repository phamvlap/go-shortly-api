package config

import (
	"strings"
	"testing"
	"time"
)

func validProdConfig() *Config {
	return &Config{
		App: AppConfig{
			Name:      "shortly-api",
			Port:      "8080",
			BaseURL:   "https://short.ly",
			Env:       "production",
			SecretKey: []byte(strings.Repeat("a", 32)),
		},
		Auth: AuthConfig{
			JWTSecretKey:    []byte(strings.Repeat("b", 32)),
			JWTIssuer:       "shortly-api",
			JWTAudience:     "shortly-api",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 7 * 24 * time.Hour,
		},
	}
}

func TestConfigValidate(t *testing.T) {
	t.Run("development allows default secrets (trimmed, case-insensitive)", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.App.Env = "  DEVELOPMENT "
		cfg.App.SecretKey = []byte(defaultAppSecretKey)
		cfg.Auth.JWTSecretKey = []byte(defaultJWTSecretKey)

		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid dev config, got error: %v", err)
		}
	})

	t.Run("production accepts strong 32-byte secrets", func(t *testing.T) {
		cfg := validProdConfig()
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid prod config, got error: %v", err)
		}
	})

	t.Run("staging enforces production secret rules", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.App.Env = "staging"
		cfg.App.SecretKey = []byte(strings.Repeat("a", 31))
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for 31-byte app secret in staging")
		}
	})

	t.Run("rejects empty secrets even in development", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.App.Env = "development"
		cfg.App.SecretKey = nil
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for empty app secret")
		}

		cfg = validProdConfig()
		cfg.App.Env = "development"
		cfg.Auth.JWTSecretKey = nil
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for empty jwt secret")
		}
	})

	t.Run("rejects empty or whitespace issuer and audience", func(t *testing.T) {
		for _, val := range []string{"", "   "} {
			cfg := validProdConfig()
			cfg.Auth.JWTIssuer = val
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for issuer %q", val)
			}

			cfg = validProdConfig()
			cfg.Auth.JWTAudience = val
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for audience %q", val)
			}
		}
	})

	t.Run("production rejects default app secret", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.App.SecretKey = []byte(defaultAppSecretKey)

		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for default app secret in production")
		}
	})

	t.Run("production rejects default jwt secret", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.Auth.JWTSecretKey = []byte(defaultJWTSecretKey)

		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for default jwt secret in production")
		}
	})

	t.Run("production rejects short secrets (31 bytes)", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.App.SecretKey = []byte(strings.Repeat("a", 31))

		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for 31-byte app secret in production")
		}

		cfg = validProdConfig()
		cfg.Auth.JWTSecretKey = []byte(strings.Repeat("b", 31))

		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for 31-byte jwt secret in production")
		}
	})

	t.Run("rejects non-positive token TTLs", func(t *testing.T) {
		for _, ttl := range []time.Duration{0, -time.Minute} {
			cfg := validProdConfig()
			cfg.Auth.AccessTokenTTL = ttl
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for access token TTL %v", ttl)
			}

			cfg = validProdConfig()
			cfg.Auth.RefreshTokenTTL = ttl
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for refresh token TTL %v", ttl)
			}
		}
	})

	t.Run("validates and normalizes APP_BASE_URL", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.App.BaseURL = "  http://localhost:8080///  "
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid base URL, got error: %v", err)
		}
		if cfg.App.BaseURL != "http://localhost:8080" {
			t.Fatalf("expected trimmed base URL, got %q", cfg.App.BaseURL)
		}

		for _, invalid := range []string{"", "   ///", "short.ly", "ftp://short.ly", "https:///no-host"} {
			cfg := validProdConfig()
			cfg.App.BaseURL = invalid
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for invalid APP_BASE_URL %q", invalid)
			}
		}
	})
}

func TestAppConfig_BaseHost(t *testing.T) {
	tests := []struct {
		baseURL string
		want    string
	}{
		{baseURL: "https://short.ly", want: "short.ly"},
		{baseURL: "http://localhost:8080/path", want: "localhost:8080"},
		{baseURL: "://bad-url", want: ""},
		{baseURL: "", want: ""},
	}
	for _, tc := range tests {
		got := (AppConfig{BaseURL: tc.baseURL}).BaseHost()
		if got != tc.want {
			t.Fatalf("BaseHost(%q) = %q, want %q", tc.baseURL, got, tc.want)
		}
	}
}

func TestRedisConfig_GetAddress(t *testing.T) {
	got := (RedisConfig{Host: "127.0.0.1", Port: "6379"}).GetAddress()
	if got != "127.0.0.1:6379" {
		t.Fatalf("GetAddress() = %q, want 127.0.0.1:6379", got)
	}
}

func TestLoad(t *testing.T) {
	// Run inside an isolated temp dir without a .env file.
	t.Chdir(t.TempDir())

	t.Run("loads defaults in development", func(t *testing.T) {
		for _, k := range []string{
			"APP_ENV", "APP_PORT", "APP_BASE_URL", "APP_NAME", "APP_SECRET_KEY",
			"SWAGGER_ENABLED", "REDIS_DB", "REDIS_TLS_ENABLED",
			"AUTH_JWT_SECRET_KEY", "AUTH_ACCESS_TOKEN_TTL", "AUTH_REFRESH_TOKEN_TTL",
		} {
			t.Setenv(k, "")
		}

		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected Load() error: %v", err)
		}
		if cfg.App.Env != "development" || cfg.App.Port != "8080" || cfg.App.BaseURL != "http://localhost:8080" {
			t.Fatalf("unexpected App defaults: %+v", cfg.App)
		}
		if !cfg.Swagger.Enabled {
			t.Fatal("expected Swagger enabled by default in development")
		}
		if cfg.Auth.AccessTokenTTL != 15*time.Minute || cfg.Auth.RefreshTokenTTL != 7*24*time.Hour {
			t.Fatalf("unexpected Auth TTL defaults: %+v", cfg.Auth)
		}
	})

	t.Run("overrides env vars and falls back on invalid int/bool", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("APP_PORT", "9090")
		t.Setenv("APP_BASE_URL", "https://go.short.ly///")
		t.Setenv("APP_SECRET_KEY", strings.Repeat("x", 32))
		t.Setenv("AUTH_JWT_SECRET_KEY", strings.Repeat("y", 32))
		t.Setenv("SWAGGER_ENABLED", "not-a-bool")
		t.Setenv("REDIS_DB", "not-an-int")
		t.Setenv("REDIS_TLS_ENABLED", "true")
		t.Setenv("AUTH_ACCESS_TOKEN_TTL", "30")
		t.Setenv("AUTH_REFRESH_TOKEN_TTL", "1440")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected Load() error: %v", err)
		}
		if cfg.App.BaseURL != "https://go.short.ly" {
			t.Fatalf("expected trimmed BaseURL, got %q", cfg.App.BaseURL)
		}
		if cfg.Swagger.Enabled {
			t.Fatal("expected Swagger disabled by default in production on invalid bool")
		}
		if cfg.Redis.DB != 0 || !cfg.Redis.TLSEnabled {
			t.Fatalf("unexpected Redis config: %+v", cfg.Redis)
		}
		if cfg.Auth.AccessTokenTTL != 30*time.Minute || cfg.Auth.RefreshTokenTTL != 24*time.Hour {
			t.Fatalf("unexpected Auth TTL overrides: %+v", cfg.Auth)
		}
	})

	t.Run("propagates validation error in production with default secrets", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("APP_SECRET_KEY", "")
		t.Setenv("AUTH_JWT_SECRET_KEY", "")

		if _, err := Load(); err == nil {
			t.Fatal("expected Load() error in production without strong secrets")
		}
	})
}
