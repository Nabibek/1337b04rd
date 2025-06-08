package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
	S3Config    S3Config
}

type S3Config struct {
	Endpoint    string
	AccessKey   string
	SecretKey   string
	Bucket      string
	UseSSL      bool
}

func Load() (*Config, error) {
	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/board?sslmode=disable"),
		S3Config: S3Config{
			Endpoint:    getEnv("S3_ENDPOINT", "localhost:9000"),
			AccessKey:   getEnv("S3_ACCESS_KEY", "minioadmin"),
			SecretKey:   getEnv("S3_SECRET_KEY", "minioadmin"),
			Bucket:      getEnv("S3_BUCKET", "images"),
			UseSSL:      getEnv("S3_USE_SSL", "false") == "true",
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}