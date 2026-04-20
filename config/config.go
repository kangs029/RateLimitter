package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port          string
	RateLimit     int
	WindowSeconds int64
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		Port:          getEnv("PORT", "8080"),
		RateLimit:     getEnvInt("RATE_LIMIT", 5),
		WindowSeconds: int64(getEnvInt("RATE_WINDOW_SECONDS", 60)),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
