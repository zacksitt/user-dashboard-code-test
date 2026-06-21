package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppPort int
	AppEnv  string
	GinMode string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	MongoURI        string
	MongoDatabase   string
	MongoCollection string

	JWTSecret      string
	JWTExpiryHours int

	SeedAdminEmail    string
	SeedAdminPassword string
	SeedAdminRole     string

	LogChannelBuffer int
	LogWorkerCount   int

	CORSAllowedOrigins []string
}

func Load() (*Config, error) {
	cfg := &Config{
		AppPort:            getEnvInt("APP_PORT", 8080),
		AppEnv:             getEnv("APP_ENV", "development"),
		GinMode:            getEnv("GIN_MODE", "debug"),
		DBHost:             getEnv("DB_HOST", "localhost"),
		DBPort:             getEnv("DB_PORT", "5432"),
		DBUser:             getEnv("DB_USER", "app"),
		DBPassword:         getEnv("DB_PASSWORD", "app"),
		DBName:             getEnv("DB_NAME", "user_dashboard"),
		DBSSLMode:          getEnv("DB_SSLMODE", "disable"),
		MongoURI:           getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDatabase:      getEnv("MONGODB_DATABASE", "user_dashboard"),
		MongoCollection:    getEnv("MONGODB_LOG_COLLECTION", "user_logs"),
		JWTSecret:          getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		JWTExpiryHours:     getEnvInt("JWT_EXPIRY_HOURS", 24),
		SeedAdminEmail:     getEnv("SEED_ADMIN_EMAIL", "admin@example.com"),
		SeedAdminPassword:  getEnv("SEED_ADMIN_PASSWORD", "changeme"),
		SeedAdminRole:      getEnv("SEED_ADMIN_ROLE", "SUPERADMIN"),
		LogChannelBuffer:   getEnvInt("LOG_CHANNEL_BUFFER", 1024),
		LogWorkerCount:     getEnvInt("LOG_WORKER_COUNT", 2),
		CORSAllowedOrigins: strings.Split(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:3000"), ","),
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func (c *Config) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
