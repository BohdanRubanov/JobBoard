package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App       AppConfig
	HTTP      HTTPConfig
	DB        DBConfig
	Redis     RedisConfig
	Auth      AuthConfig
	Admin     AdminConfig
	CORS      CORSConfig
	RateLimit RateLimitConfig
	Email     EmailConfig
	Storage   StorageConfig
}

type AdminConfig struct {
	Emails []string
}

type AppConfig struct {
	Name            string
	Env             string
	LogLevel        string
	ShutdownTimeout time.Duration
}

type HTTPConfig struct {
	Host           string
	Port           int
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	BodyLimitBytes int
}

type DBConfig struct {
	URL               string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
	MigrationsDir     string
}

type AuthConfig struct {
	JWTIssuer                 string
	JWTAudience               string
	JWTAccessSecret           string
	TwoFactorIssuer           string
	AccessTokenTTL            time.Duration
	RefreshTokenTTL           time.Duration
	TwoFactorTempTokenTTL     time.Duration
	EmailVerificationTokenTTL time.Duration
}

type CORSConfig struct {
	AllowOrigins []string
}

type RateLimitConfig struct {
	Enabled bool

	AuthWindow                    time.Duration
	AuthMaxRequests               int
	LoginWindow                   time.Duration
	LoginMaxRequests              int
	RegisterWindow                time.Duration
	RegisterMaxRequests           int
	ResendVerificationWindow      time.Duration
	ResendVerificationMaxRequests int
	TwoFactorWindow               time.Duration
	TwoFactorMaxRequests          int
	PublicWindow                  time.Duration
	PublicMaxRequests             int
	FileUploadWindow              time.Duration
	FileUploadMaxRequests         int
}

type EmailConfig struct {
	Adapter      string
	From         string
	FrontendURL  string
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
}

type RedisConfig struct {
	Addr       string
	Password   string
	DB         int
	Enabled    bool
	DefaultTTL time.Duration
}

type StorageConfig struct {
	FileStorageDir string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		App: AppConfig{
			Name:            envString("APP_NAME", "job-platform-api"),
			Env:             envString("APP_ENV", "development"),
			LogLevel:        envString("LOG_LEVEL", "debug"),
			ShutdownTimeout: envDuration("APP_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		HTTP: HTTPConfig{
			Host:           envString("HTTP_HOST", "0.0.0.0"),
			Port:           envInt("HTTP_PORT", 8080),
			ReadTimeout:    envDuration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:   envDuration("HTTP_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:    envDuration("HTTP_IDLE_TIMEOUT", 30*time.Second),
			BodyLimitBytes: envInt("HTTP_BODY_LIMIT_BYTES", 6<<20),
		},
		DB: DBConfig{
			URL:               envString("DATABASE_URL", ""),
			MaxConns:          int32(envInt("DB_MAX_CONNS", 10)),
			MinConns:          int32(envInt("DB_MIN_CONNS", 2)),
			MaxConnLifetime:   envDuration("DB_MAX_CONN_LIFETIME", 30*time.Minute),
			MaxConnIdleTime:   envDuration("DB_MAX_CONN_IDLE_TIME", 5*time.Minute),
			HealthCheckPeriod: envDuration("DB_HEALTH_CHECK_PERIOD", 1*time.Minute),
			MigrationsDir:     envString("MIGRATIONS_DIR", "./migrations"),
		},
		Auth: AuthConfig{
			JWTIssuer:                 envString("JWT_ISSUER", "job-platform-api"),
			JWTAudience:               envString("JWT_AUDIENCE", "job-platform-clients"),
			JWTAccessSecret:           envString("JWT_ACCESS_SECRET", "change-me-in-production"),
			TwoFactorIssuer:           envString("TWO_FACTOR_ISSUER", "JobBoard"),
			AccessTokenTTL:            envDuration("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTokenTTL:           envDuration("JWT_REFRESH_TTL", 30*24*time.Hour),
			TwoFactorTempTokenTTL:     envDuration("TWO_FACTOR_TEMP_TOKEN_TTL", 5*time.Minute),
			EmailVerificationTokenTTL: envDuration("EMAIL_VERIFICATION_TOKEN_TTL", 24*time.Hour),
		},
		CORS: CORSConfig{
			AllowOrigins: envCSV("CORS_ALLOW_ORIGINS", []string{"http://localhost:3000"}),
		},
		RateLimit: RateLimitConfig{
			Enabled: envBool("RATE_LIMIT_ENABLED", true),

			AuthWindow:      envDuration("RATE_LIMIT_AUTH_WINDOW", time.Minute),
			AuthMaxRequests: envInt("RATE_LIMIT_AUTH_MAX_REQUESTS", 20),

			LoginWindow:      envDuration("RATE_LIMIT_LOGIN_WINDOW", time.Minute),
			LoginMaxRequests: envInt("RATE_LIMIT_LOGIN_MAX_REQUESTS", 5),

			RegisterWindow:      envDuration("RATE_LIMIT_REGISTER_WINDOW", time.Minute),
			RegisterMaxRequests: envInt("RATE_LIMIT_REGISTER_MAX_REQUESTS", 3),

			ResendVerificationWindow:      envDuration("RATE_LIMIT_RESEND_VERIFICATION_WINDOW", 10*time.Minute),
			ResendVerificationMaxRequests: envInt("RATE_LIMIT_RESEND_VERIFICATION_MAX_REQUESTS", 3),

			TwoFactorWindow:      envDuration("RATE_LIMIT_2FA_WINDOW", 5*time.Minute),
			TwoFactorMaxRequests: envInt("RATE_LIMIT_2FA_MAX_REQUESTS", 5),

			PublicWindow:      envDuration("RATE_LIMIT_PUBLIC_WINDOW", time.Minute),
			PublicMaxRequests: envInt("RATE_LIMIT_PUBLIC_MAX_REQUESTS", 60),

			FileUploadWindow:      envDuration("RATE_LIMIT_FILE_UPLOAD_WINDOW", 10*time.Minute),
			FileUploadMaxRequests: envInt("RATE_LIMIT_FILE_UPLOAD_MAX_REQUESTS", 10),
		},
		Email: EmailConfig{
			Adapter:      envString("EMAIL_ADAPTER", "log"),
			From:         envString("EMAIL_FROM", ""),
			FrontendURL:  envString("FRONTEND_URL", "http://localhost:3000"),
			SMTPHost:     envString("EMAIL_SMTP_HOST", ""),
			SMTPPort:     envInt("EMAIL_SMTP_PORT", 587),
			SMTPUser:     envString("EMAIL_SMTP_USER", ""),
			SMTPPassword: envString("EMAIL_SMTP_PASSWORD", ""),
		},
		Redis: RedisConfig{
			Addr:       envString("REDIS_ADDR", "localhost:6379"),
			Password:   envString("REDIS_PASSWORD", ""),
			DB:         envInt("REDIS_DB", 0),
			Enabled:    envBool("REDIS_ENABLED", false),
			DefaultTTL: envDuration("REDIS_DEFAULT_TTL", 60*time.Second),
		},
		Storage: StorageConfig{
			FileStorageDir: envString("FILE_STORAGE_DIR", "./storage/uploads"),
		},
		Admin: AdminConfig{
			Emails: envCSV("ADMIN_EMAILS", []string{}),
		},
	}

	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.DB.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.DB.MaxConns <= 0 {
		return fmt.Errorf("DB_MAX_CONNS must be greater than zero")
	}
	if c.DB.MinConns < 0 || c.DB.MinConns > c.DB.MaxConns {
		return fmt.Errorf("DB_MIN_CONNS must be between zero and DB_MAX_CONNS")
	}
	if c.HTTP.Port <= 0 || c.HTTP.Port > 65535 {
		return fmt.Errorf("HTTP_PORT must be a valid TCP port")
	}
	if c.HTTP.BodyLimitBytes <= 0 {
		return fmt.Errorf("HTTP_BODY_LIMIT_BYTES must be greater than zero")
	}
	if c.Auth.JWTAccessSecret == "" {
		return fmt.Errorf("JWT_ACCESS_SECRET is required")
	}
	if strings.EqualFold(c.App.Env, "production") && c.Auth.JWTAccessSecret == "change-me-in-production" {
		return fmt.Errorf("JWT_ACCESS_SECRET must be changed in production")
	}
	if c.Auth.AccessTokenTTL <= 0 || c.Auth.RefreshTokenTTL <= 0 {
		return fmt.Errorf("JWT token TTLs must be greater than zero")
	}
	if c.Auth.TwoFactorTempTokenTTL <= 0 {
		return fmt.Errorf("TWO_FACTOR_TEMP_TOKEN_TTL must be greater than zero")
	}
	if c.Auth.EmailVerificationTokenTTL <= 0 {
		return fmt.Errorf("EMAIL_VERIFICATION_TOKEN_TTL must be greater than zero")
	}
	if len(c.CORS.AllowOrigins) == 0 {
		return fmt.Errorf("CORS_ALLOW_ORIGINS must contain at least one origin")
	}
	if strings.TrimSpace(c.Storage.FileStorageDir) == "" {
		return fmt.Errorf("FILE_STORAGE_DIR is required")
	}
	if strings.TrimSpace(c.Email.FrontendURL) == "" {
		return fmt.Errorf("FRONTEND_URL is required")
	}
	if c.RateLimit.Enabled {
		if err := validatePositiveDuration("RATE_LIMIT_AUTH_WINDOW", c.RateLimit.AuthWindow); err != nil {
			return err
		}
		if err := validatePositiveDuration("RATE_LIMIT_LOGIN_WINDOW", c.RateLimit.LoginWindow); err != nil {
			return err
		}
		if err := validatePositiveDuration("RATE_LIMIT_REGISTER_WINDOW", c.RateLimit.RegisterWindow); err != nil {
			return err
		}
		if err := validatePositiveDuration("RATE_LIMIT_RESEND_VERIFICATION_WINDOW", c.RateLimit.ResendVerificationWindow); err != nil {
			return err
		}
		if err := validatePositiveDuration("RATE_LIMIT_2FA_WINDOW", c.RateLimit.TwoFactorWindow); err != nil {
			return err
		}
		if err := validatePositiveDuration("RATE_LIMIT_PUBLIC_WINDOW", c.RateLimit.PublicWindow); err != nil {
			return err
		}
		if err := validatePositiveDuration("RATE_LIMIT_FILE_UPLOAD_WINDOW", c.RateLimit.FileUploadWindow); err != nil {
			return err
		}
		if c.RateLimit.AuthMaxRequests <= 0 ||
			c.RateLimit.LoginMaxRequests <= 0 ||
			c.RateLimit.RegisterMaxRequests <= 0 ||
			c.RateLimit.ResendVerificationMaxRequests <= 0 ||
			c.RateLimit.TwoFactorMaxRequests <= 0 ||
			c.RateLimit.PublicMaxRequests <= 0 ||
			c.RateLimit.FileUploadMaxRequests <= 0 {
			return fmt.Errorf("rate limit request counts must be greater than zero")
		}
	}

	return nil
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func validatePositiveDuration(name string, value time.Duration) error {
	if value <= 0 {
		return fmt.Errorf("%s must be greater than zero", name)
	}
	return nil
}

func envCSV(key string, fallback []string) []string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}

	if len(out) == 0 {
		return fallback
	}

	return out
}
