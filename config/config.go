package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	StorageDir       string
	MaxConcurrency   int
	DefaultTimeoutMS int
	DefaultWaitMS    int
	ChromePath       string
	ChromeRemoteURL  string
	GinMode          string
}

func Load() *Config {
	// Best effort load .env (dev). Di production env biasanya udah di-inject.
	_ = godotenv.Load()

	return &Config{
		Port:             getEnv("PORT", "8080"),
		StorageDir:       getEnv("STORAGE_DIR", "storage/snapshots"),
		MaxConcurrency:   getEnvInt("MAX_CONCURRENCY", 5),
		DefaultTimeoutMS: getEnvInt("DEFAULT_TIMEOUT_MS", 15000),
		DefaultWaitMS:    getEnvInt("DEFAULT_WAIT_MS", 1500),
		ChromePath:       getEnv("CHROME_PATH", ""),
		ChromeRemoteURL:  getEnv("CHROME_REMOTE_URL", ""),
		GinMode:          getEnv("GIN_MODE", "release"),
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
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
