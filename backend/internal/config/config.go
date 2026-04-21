package config

import (
	"errors"
	"fmt"
	"os"
)

type Config struct {
	AppAddr          string
	AppEnv           string
	SQLitePath       string
	EncryptionKeyHex string
	EncryptionKeyVer string
	LogLevel         string
	FrontendDist     string
}

func Load() (Config, error) {
	cfg := Config{
		AppAddr:          getenv("APP_ADDR", ":8080"),
		AppEnv:           getenv("APP_ENV", "development"),
		SQLitePath:       getenv("SQLITE_PATH", "./data/manyclustermanager.db"),
		EncryptionKeyHex: os.Getenv("ENCRYPTION_KEY_HEX"),
		EncryptionKeyVer: getenv("ENCRYPTION_KEY_VERSION", "v1"),
		LogLevel:         getenv("LOG_LEVEL", "info"),
		FrontendDist:     getenv("FRONTEND_DIST", "./frontend/dist"),
	}

	if cfg.EncryptionKeyHex == "" {
		return Config{}, errors.New("ENCRYPTION_KEY_HEX is required")
	}
	if len(cfg.EncryptionKeyHex) != 64 {
		return Config{}, fmt.Errorf("ENCRYPTION_KEY_HEX must be 64 hex characters, got %d", len(cfg.EncryptionKeyHex))
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
