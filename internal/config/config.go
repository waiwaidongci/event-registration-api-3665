package config

import (
	"os"
	"time"
)

const (
	defaultHTTPPort    = "18103"
	defaultDatabaseURL = "postgres://postgres:postgres@127.0.0.1:55432/event_registration?sslmode=disable"
	defaultJWTSecret   = "event-registration-dev-secret"
	defaultTokenTTL    = 24 * time.Hour
)

type Config struct {
	HTTPPort    string
	DatabaseURL string
	JWTSecret   string
	TokenTTL    time.Duration
}

func Load() Config {
	return Config{
		HTTPPort:    getenv("HTTP_PORT", defaultHTTPPort),
		DatabaseURL: getenv("DATABASE_URL", defaultDatabaseURL),
		JWTSecret:   getenv("JWT_SECRET", defaultJWTSecret),
		TokenTTL:    getenvDuration("TOKEN_TTL", defaultTokenTTL),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return duration
}
