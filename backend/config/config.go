package config

import (
	"os"
	"strings"
)

type Config struct {
	Port          string
	DatabasePath  string
	SessionSecret string
	FrontendURL   string
	CookieSecure  bool
}

func Load() Config {
	return Config{
		Port:          getEnv("PORT", "8080"),
		DatabasePath:  getEnv("DATABASE_PATH", "./scankart.db"),
		SessionSecret: getEnv("SESSION_SECRET", "dev-insecure-secret-change-me"),
		FrontendURL:   getEnv("FRONTEND_URL", "http://localhost:5173"),
		CookieSecure:  strings.EqualFold(getEnv("COOKIE_SECURE", "false"), "true"),
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
