package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort           string
	DBPath            string
	LogLevel          string
	RunMigrations     bool
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	HTTPClientTimeout int
	QueueConcurrency  int
	QueueDB           int
	MinIOEndpoint     string
	MinIOPublicURL    string // public base URL for presigned URLs, e.g. http://localhost:9000
	MinIOAccessKey    string
	MinIOSecretKey    string
	MinIOBucket       string
	MinIOUseSSL       bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	return &Config{
		AppPort:           getEnv("APP_PORT", "8080"),
		DBPath:            getEnv("DB_PATH", "./data.db"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		RunMigrations:     getEnvBool("RUN_MIGRATIONS", false),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           getEnvInt("REDIS_DB", 0),
		HTTPClientTimeout: getEnvInt("HTTP_CLIENT_TIMEOUT_SECONDS", 30),
		QueueConcurrency:  getEnvInt("QUEUE_CONCURRENCY", 10),
		QueueDB:           getEnvInt("QUEUE_DB", 1),
		MinIOEndpoint:     getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinIOPublicURL:    getEnv("MINIO_PUBLIC_URL", ""),
		MinIOAccessKey:    getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey:    getEnv("MINIO_SECRET_KEY", "minioadmin"),
		MinIOBucket:       getEnv("MINIO_BUCKET", "media"),
		MinIOUseSSL:       getEnvBool("MINIO_USE_SSL", false),
	}, nil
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

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
