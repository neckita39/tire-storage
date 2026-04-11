package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds the application configuration.
type Config struct {
	DatabasePath  string
	SessionSecret string
	Port          string
	SecureCookie  bool
}

// Load reads configuration from environment variables with sensible defaults.
// SESSION_SECRET must be present.
func Load() (*Config, error) {
	cfg := &Config{
		DatabasePath:  getEnv("DATABASE_PATH", "/data/tire-storage.db"),
		Port:          getEnv("PORT", "8080"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
	}

	// Validate session secret
	if cfg.SessionSecret == "" {
		return nil, fmt.Errorf("SESSION_SECRET environment variable is required")
	}

	// Secure cookie flag (default true)
	secureCookieEnv := os.Getenv("SECURE_COOKIE")
	cfg.SecureCookie = true
	if strings.ToLower(secureCookieEnv) == "false" {
		cfg.SecureCookie = false
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
