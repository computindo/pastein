// Command pastein adalah entrypoint server: membaca konfigurasi dari
// environment, membuka store di DATA_DIR, menjalankan cleanup worker,
// lalu melayani HTTP lewat internal/server.Router.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"pastein/internal/logx"
	"pastein/internal/server"
	"pastein/internal/store"
)

// getEnv membaca environment variable dengan fallback default.
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// getEnvInt membaca environment variable integer; nilai invalid
// dicatat sebagai warning lalu fallback ke default.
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

func main() {
	dataDir := getEnv("DATA_DIR", "./data")
	baseURL := getEnv("BASE_URL", "http://localhost:8282")
	maxUpload := getEnvInt("MAX_UPLOAD_SIZE", 52428800)
	defaultExpiry := getEnvInt("DEFAULT_EXPIRY", 86400)
	cleanupInterval := getEnvInt("CLEANUP_INTERVAL", 900)
	port := getEnv("PORT", "8282")

	st := store.New(dataDir)
	go store.StartWorker(st, time.Duration(cleanupInterval)*time.Second)

	h := server.New(st, baseURL, maxUpload, defaultExpiry)
	addr := ":" + port
	logx.InfoF("Server", "PASTEIN starting on "+addr,
		fmt.Sprintf("log_level=%s", logx.CurrentLevel().LevelName()))
	if err := http.ListenAndServe(addr, h.Router()); err != nil {
		logx.Error("Server", "Fatal: "+err.Error())
	}
}
