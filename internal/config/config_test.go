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
			Env:       EnvProduction,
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

	t.Run("click tracking validation when enabled", func(t *testing.T) {
		validClick := func() ClickConfig {
			return ClickConfig{
				Enabled:       true,
				BufferSize:    10000,
				BatchSize:     200,
				FlushInterval: time.Second,
				TaskMaxRetry:  5,
				TaskTimeout:   30 * time.Second,
				VisitorSecret: []byte(strings.Repeat("c", 32)),
			}
		}

		// Valid in production
		cfg := validProdConfig()
		cfg.Click = validClick()
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid click config in production, got %v", err)
		}

		// Development allows default visitor secret
		cfg = validProdConfig()
		cfg.App.Env = "development"
		cfg.Click = validClick()
		cfg.Click.VisitorSecret = []byte(defaultClickVisitorSecret)
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected default click secret allowed in development, got %v", err)
		}

		// Empty visitor secret rejected even in development
		cfg = validProdConfig()
		cfg.App.Env = "development"
		cfg.Click = validClick()
		cfg.Click.VisitorSecret = nil
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for empty click visitor secret in development")
		}

		// Production rejects default and short (<32 bytes) visitor secret
		cfg = validProdConfig()
		cfg.Click = validClick()
		cfg.Click.VisitorSecret = []byte(defaultClickVisitorSecret)
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for default click visitor secret in production")
		}

		cfg = validProdConfig()
		cfg.Click = validClick()
		cfg.Click.VisitorSecret = []byte(strings.Repeat("c", 31))
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for 31-byte click visitor secret in production")
		}

		// Numeric and duration bounds
		cases := []struct {
			name   string
			mutate func(*ClickConfig)
		}{
			{name: "zero buffer", mutate: func(c *ClickConfig) { c.BufferSize = 0 }},
			{name: "zero batch", mutate: func(c *ClickConfig) { c.BatchSize = 0 }},
			{name: "zero flush interval", mutate: func(c *ClickConfig) { c.FlushInterval = 0 }},
			{name: "negative retry", mutate: func(c *ClickConfig) { c.TaskMaxRetry = -1 }},
			{name: "zero task timeout", mutate: func(c *ClickConfig) { c.TaskTimeout = 0 }},
		}
		for _, tc := range cases {
			cfg = validProdConfig()
			cfg.Click = validClick()
			tc.mutate(&cfg.Click)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		}
	})

	t.Run("http proxy validation when TrustProxy is enabled", func(t *testing.T) {
		cfg := validProdConfig()
		cfg.HTTPProxy = HTTPProxyConfig{
			TrustProxy:  true,
			ProxyHeader: "   ",
		}
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for empty HTTP_PROXY_HEADER when TrustProxy is true")
		}

		cfg.HTTPProxy.ProxyHeader = " CF-Connecting-IP "
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid HTTPProxy config, got %v", err)
		}
		if cfg.HTTPProxy.ProxyHeader != "CF-Connecting-IP" {
			t.Fatalf("expected trimmed ProxyHeader, got %q", cfg.HTTPProxy.ProxyHeader)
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

func TestAppConfig_EnvHelpers(t *testing.T) {
	tests := []struct {
		env    string
		isDev  bool
		isStg  bool
		isProd bool
	}{
		{env: EnvDevelopment, isDev: true},
		{env: "  DEVELOPMENT ", isDev: true},
		{env: EnvStaging, isStg: true},
		{env: " Staging ", isStg: true},
		{env: EnvProduction, isProd: true},
		{env: " PRODUCTION ", isProd: true},
		{env: "unknown"},
	}

	for _, tc := range tests {
		cfg := AppConfig{Env: tc.env}
		if cfg.IsDevelopment() != tc.isDev || cfg.IsStaging() != tc.isStg || cfg.IsProduction() != tc.isProd {
			t.Fatalf("AppConfig{Env:%q}: got (dev=%v, stg=%v, prod=%v), want (%v, %v, %v)",
				tc.env, cfg.IsDevelopment(), cfg.IsStaging(), cfg.IsProduction(), tc.isDev, tc.isStg, tc.isProd)
		}
	}
}

func TestEnvHelpers(t *testing.T) {
	t.Setenv("TEST_INT_VALID", " 42 ")
	t.Setenv("TEST_INT_BAD", "12abc")
	t.Setenv("TEST_BOOL_VALID", " true ")
	t.Setenv("TEST_BOOL_BAD", "yes")
	t.Setenv("TEST_DUR_VALID", " 500ms ")
	t.Setenv("TEST_DUR_BAD", "500")
	t.Setenv("TEST_SLICE_VALID", " a , , b ")
	t.Setenv("TEST_SLICE_EMPTY", " , , ")

	if got := getEnvAsInt("TEST_INT_VALID", 1); got != 42 {
		t.Fatalf("getEnvAsInt valid = %d, want 42", got)
	}
	if got := getEnvAsInt("TEST_INT_BAD", 7); got != 7 {
		t.Fatalf("getEnvAsInt bad = %d, want 7", got)
	}
	if got := getEnvAsBool("TEST_BOOL_VALID", false); !got {
		t.Fatal("getEnvAsBool valid = false, want true")
	}
	if got := getEnvAsBool("TEST_BOOL_BAD", true); !got {
		t.Fatal("getEnvAsBool bad = false, want default true")
	}
	if got := getEnvAsDuration("TEST_DUR_VALID", time.Second); got != 500*time.Millisecond {
		t.Fatalf("getEnvAsDuration valid = %v, want 500ms", got)
	}
	if got := getEnvAsDuration("TEST_DUR_BAD", time.Second); got != time.Second {
		t.Fatalf("getEnvAsDuration bad = %v, want 1s", got)
	}
	if got := getEnvAsStringSlice("TEST_SLICE_VALID"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("getEnvAsStringSlice valid = %v, want [a b]", got)
	}
	if got := getEnvAsStringSlice("TEST_SLICE_EMPTY"); got != nil {
		t.Fatalf("getEnvAsStringSlice empty = %v, want nil", got)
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
			"CLICK_TRACKING_ENABLED", "CLICK_BUFFER_SIZE", "CLICK_BATCH_SIZE",
			"CLICK_FLUSH_INTERVAL", "CLICK_TASK_MAX_RETRY", "CLICK_TASK_TIMEOUT", "CLICK_VISITOR_SECRET",
			"HTTP_TRUST_PROXY", "HTTP_TRUSTED_PROXIES", "HTTP_PROXY_HEADER",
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
		if cfg.Click.Enabled || cfg.Click.BufferSize != 10000 || cfg.Click.BatchSize != 200 ||
			cfg.Click.FlushInterval != time.Second || cfg.Click.TaskMaxRetry != 5 ||
			cfg.Click.TaskTimeout != 30*time.Second || string(cfg.Click.VisitorSecret) != defaultClickVisitorSecret {
			t.Fatalf("unexpected Click defaults: %+v", cfg.Click)
		}
		if cfg.HTTPProxy.TrustProxy || len(cfg.HTTPProxy.TrustedProxies) != 0 || cfg.HTTPProxy.ProxyHeader != "X-Forwarded-For" {
			t.Fatalf("unexpected HTTPProxy defaults: %+v", cfg.HTTPProxy)
		}
	})

	t.Run("overrides env vars and falls back on invalid int/bool/duration", func(t *testing.T) {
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
		t.Setenv("CLICK_TRACKING_ENABLED", "true")
		t.Setenv("CLICK_BUFFER_SIZE", "5000")
		t.Setenv("CLICK_BATCH_SIZE", "100")
		t.Setenv("CLICK_FLUSH_INTERVAL", "250ms")
		t.Setenv("CLICK_TASK_MAX_RETRY", "3")
		t.Setenv("CLICK_TASK_TIMEOUT", "not-a-duration")
		t.Setenv("CLICK_VISITOR_SECRET", strings.Repeat("z", 32))
		t.Setenv("HTTP_TRUST_PROXY", "true")
		t.Setenv("HTTP_TRUSTED_PROXIES", " 10.0.0.0/8 , , 172.16.0.0/12 ")
		t.Setenv("HTTP_PROXY_HEADER", "X-Real-IP")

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
		if !cfg.Click.Enabled || cfg.Click.BufferSize != 5000 || cfg.Click.BatchSize != 100 ||
			cfg.Click.FlushInterval != 250*time.Millisecond || cfg.Click.TaskMaxRetry != 3 ||
			cfg.Click.TaskTimeout != 30*time.Second || string(cfg.Click.VisitorSecret) != strings.Repeat("z", 32) {
			t.Fatalf("unexpected Click overrides: %+v", cfg.Click)
		}
		if !cfg.HTTPProxy.TrustProxy || cfg.HTTPProxy.ProxyHeader != "X-Real-IP" ||
			len(cfg.HTTPProxy.TrustedProxies) != 2 ||
			cfg.HTTPProxy.TrustedProxies[0] != "10.0.0.0/8" ||
			cfg.HTTPProxy.TrustedProxies[1] != "172.16.0.0/12" {
			t.Fatalf("unexpected HTTPProxy overrides: %+v", cfg.HTTPProxy)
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
