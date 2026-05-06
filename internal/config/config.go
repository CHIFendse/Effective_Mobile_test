package config

import (
	"os"
)

type Config struct {
	DBURL string
	Port  string
}

func New() *Config {
	return &Config{
		DBURL: getEnv("DATABASE_URL", "postgres://postgres:pass@localhost:5432/sub_db?sslmode=disable"),
		Port:  getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}