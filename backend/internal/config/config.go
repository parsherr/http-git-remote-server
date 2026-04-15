package config

import (
	"fmt"
	"os"
)

// Config holds all configuration values for the application.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	StoragePath string
	CORSOrigin  string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		Port:        getEnv("PORT", "3000"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		JWTSecret:   getEnv("JWT_SECRET", ""),
		StoragePath: getEnv("STORAGE_PATH", "./data/repos"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "http://localhost:3001"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
