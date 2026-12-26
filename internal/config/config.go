// Package config loads pastein server configuration from environment variables
// with fallback defaults.
package config

import (
	"log"
	"os"
	"strconv"
)

// Config holds runtime settings for the pastein HTTP server and storage worker.
type Config struct {
	DataDir         string // env DATA_DIR, default "./data"
	BaseURL         string // env BASE_URL, default "http://localhost:8282"
	MaxUploadSize   int    // env MAX_UPLOAD_SIZE, default 52428800
	DefaultExpiry   int    // env DEFAULT_EXPIRY, default 86400
	CleanupInterval int    // env CLEANUP_INTERVAL, default 900
	Port            string // env PORT, default "8282"
}

// Load reads configuration from environment variables, falling back to defaults
// and logging a warning if an integer variable has an invalid value.
func Load() Config {
	return Config{
		DataDir:         getEnv("DATA_DIR", "./data"),
		BaseURL:         getEnv("BASE_URL", "http://localhost:8282"),
		MaxUploadSize:   getEnvInt("MAX_UPLOAD_SIZE", 52428800),
		DefaultExpiry:   getEnvInt("DEFAULT_EXPIRY", 86400),
		CleanupInterval: getEnvInt("CLEANUP_INTERVAL", 900),
		Port:            getEnv("PORT", "8282"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		i, err := strconv.Atoi(v)
		if err != nil {
			log.Printf("WARNING: env var %q invalid integer value %q, using default", key, v)
			return def
		}
		return i
	}
	return def
}
