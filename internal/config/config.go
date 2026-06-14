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
	DB        DBConfig
	LLM       LLMConfig
	RateLimit RateLimitConfig
	Upload    UploadConfig
	Session   SessionConfig
	CORS      CORSConfig
}

type AppConfig struct {
	Env       string
	Port      string
	SecretKey string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

type LLMConfig struct {
	Provider string
	APIKey   string
	Model    string
	BaseURL  string
	Scope    string
	ChatURL  string
}

type RateLimitConfig struct {
	Requests      int
	WindowSeconds int
	Window        time.Duration
}

type UploadConfig struct {
	MaxSizeMB int
	Dir       string
}

type SessionConfig struct {
	TTL time.Duration
}

type CORSConfig struct {
	AllowedOrigins   []string
	AllowCredentials bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Env:       getEnv("APP_ENV", "development"),
			Port:      getEnv("APP_PORT", "8080"),
			SecretKey: getEnv("APP_SECRET_KEY", "change-me-please-32-characters!!"),
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "quizgen"),
			Password: getEnv("DB_PASSWORD", "quizgen_secret"),
			Name:     getEnv("DB_NAME", "quizgen"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		LLM: LLMConfig{
			Provider: getEnv("LLM_PROVIDER", "anthropic"),
			APIKey:   getEnv("LLM_API_KEY", ""),
			Model:    getEnv("LLM_MODEL", "claude-sonnet-4-20250514"),
			BaseURL:  getEnv("LLM_BASE_URL", "https://api.anthropic.com"),
			Scope:    getEnv("LLM_SCOPE", "GIGACHAT_API_PERS"),
			ChatURL:  getEnv("LLM_CHAT_URL", ""),
		},
		Upload: UploadConfig{
			MaxSizeMB: getEnvInt("MAX_UPLOAD_SIZE_MB", 10),
			Dir:       getEnv("UPLOAD_DIR", "/tmp/quizgen_uploads"),
		},
	}

	windowSecs := getEnvInt("RATE_LIMIT_WINDOW_SECONDS", 3600)
	cfg.RateLimit = RateLimitConfig{
		Requests:      getEnvInt("RATE_LIMIT_REQUESTS", 20),
		WindowSeconds: windowSecs,
		Window:        time.Duration(windowSecs) * time.Second,
	}

	sessionTTLHours := getEnvInt("SESSION_TTL_HOURS", 24)
	cfg.Session = SessionConfig{
		TTL: time.Duration(sessionTTLHours) * time.Hour,
	}

	cfg.CORS = CORSConfig{
		AllowedOrigins:   getEnvSlice("CORS_ALLOWED_ORIGINS", ","),
		AllowCredentials: getEnvBool("CORS_ALLOW_CREDENTIALS", true),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvSlice(key, sep string) []string {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, sep)
		result := make([]string, 0, len(parts))
		for _, p := range parts {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		return result
	}
	return []string{}
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
