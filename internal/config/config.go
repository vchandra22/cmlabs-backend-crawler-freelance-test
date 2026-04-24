package config

import (
	"os"
	"strconv"
	"time"
)

// Config menyimpan konfigurasi aplikasi
type Config struct {
	Port           string
	OutputDir      string
	RequestTimeout time.Duration
	BrowserTimeout time.Duration
	LogLevel       string
}

// Load membaca konfigurasi dari environment variables
func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		OutputDir:      getEnv("OUTPUT_DIR", "output"),
		RequestTimeout: getDurationEnv("REQUEST_TIMEOUT", 30) * time.Second,
		BrowserTimeout: getDurationEnv("BROWSER_TIMEOUT", 60) * time.Second,
		LogLevel:       getEnv("LOG_LEVEL", "info"),
	}
}

// getEnv mengambil nilai environment variable dengan fallback ke default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getDurationEnv mengambil nilai duration dari environment variable
func getDurationEnv(key string, defaultValue int) time.Duration {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return time.Duration(intVal)
		}
	}
	return time.Duration(defaultValue)
}
