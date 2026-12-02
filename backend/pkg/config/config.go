package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port        string
	Environment string
	CORSOrigins   string
	WebDir        string
	MigrationsDir string
	DatabaseURL   string
	RedisURL    string
	JWTSecret      string
	JWTExpiryHours int
	YGOAPIBaseURL        string
	YGOSyncIntervalHours int
	R2AccountID   string
	R2AccessKeyID string
	R2SecretKey   string
	R2Bucket      string
	R2PublicURL   string
	StripeSecretKey     string
	StripeWebhookSecret string
}

func Load() *Config {
	port := getEnv("PORT", getEnv("SERVER_PORT", "8080"))
	return &Config{
		Port:        port,
		Environment: getEnv("SERVER_ENV", "development"),
		CORSOrigins:   getEnv("CORS_ORIGINS", "*"),
		WebDir:        getEnv("WEB_DIR", "../web"),
		MigrationsDir: getEnv("MIGRATIONS_DIR", "./migrations"),
		DatabaseURL:   buildDSN(),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:      mustEnv("JWT_SECRET"),
		JWTExpiryHours: 72,
		YGOAPIBaseURL:        getEnv("YGO_API_BASE_URL", "https://db.ygoprodeck.com/api/v7"),
		YGOSyncIntervalHours: 24,
		R2AccountID:   getEnv("R2_ACCOUNT_ID", ""),
		R2AccessKeyID: getEnv("R2_ACCESS_KEY_ID", ""),
		R2SecretKey:   getEnv("R2_ACCESS_KEY_SECRET", ""),
		R2Bucket:      getEnv("R2_BUCKET", "duelworld-cards"),
		R2PublicURL:   getEnv("R2_PUBLIC_URL", ""),
		StripeSecretKey:     getEnv("STRIPE_SECRET_KEY", ""),
		StripeWebhookSecret: getEnv("STRIPE_WEBHOOK_SECRET", ""),
	}
}

func buildDSN() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		getEnv("DB_USER", "duelworld"),
		getEnv("DB_PASSWORD", "duelworld_dev"),
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_NAME", "duelworld"),
		getEnv("DB_SSL_MODE", "disable"),
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required env var %q not set", key))
	}
	return v
}
