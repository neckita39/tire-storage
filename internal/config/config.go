package config

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

// Config holds the application configuration.
type Config struct {
	EncryptionKey []byte // 32 bytes for AES-256
	DatabasePath  string
	SessionSecret string
	Port          string
	SecureCookie  bool
}

// Load reads configuration from environment variables with sensible defaults.
// ENCRYPTION_KEY must be a 64-character hex string (32 bytes decoded).
// SESSION_SECRET must be present.
func Load() (*Config, error) {
	cfg := &Config{
		DatabasePath: getEnv("DATABASE_PATH", "/data/tire-storage.db"),
		Port:         getEnv("PORT", "8080"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
	}

	// Validate and decode encryption key
	keyHex := os.Getenv("ENCRYPTION_KEY")
	if keyHex == "" {
		return nil, fmt.Errorf("ENCRYPTION_KEY environment variable is required")
	}

	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("ENCRYPTION_KEY must be valid hex: %w", err)
	}

	if len(key) != 32 {
		return nil, fmt.Errorf("ENCRYPTION_KEY must be exactly 32 bytes (64 hex chars), got %d bytes", len(key))
	}

	cfg.EncryptionKey = key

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
