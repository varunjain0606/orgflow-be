package config

import (
	"os"
)

// Config holds all configuration for the application
type Config struct {
	Environment string
	Port        string
	DatabaseURL string
	RedisURL    string
	JWTSecret   string

	// External API configurations
	GitLabToken  string
	SlackToken   string
	OutlookToken string
}

// Load returns configuration loaded from environment variables
func Load() *Config {
	return &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Port:        getEnv("PORT", "8081"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://agent:password@localhost:5433/orgflow_admin?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6380"),
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key"),

		// External APIs
		GitLabToken:  getEnv("GITLAB_TOKEN", ""),
		SlackToken:   getEnv("SLACK_TOKEN", ""),
		OutlookToken: getEnv("OUTLOOK_TOKEN", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
