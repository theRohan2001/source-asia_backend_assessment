// Package config loads runtime configuration for both server binaries from
// environment variables, applying documented defaults when values are absent.
package config

import (
	"os"
	"strconv"
	"time"
)

// RateLimitConfig is the configuration for the Part 1 rate-limited API server.
type RateLimitConfig struct {
	// Port the HTTP server listens on. Env: PORT. Default: 8000.
	Port string

	// RateLimitRequests is the max accepted requests per user per window.
	// Env: RATE_LIMIT_REQUESTS. Default: 5.
	RateLimitRequests int

	// RateLimitWindow is the rolling window duration.
	// Env: RATE_LIMIT_WINDOW_SECONDS. Default: 60.
	RateLimitWindow time.Duration
}

// ProductConfig is the configuration for the Part 2 product catalog API server.
type ProductConfig struct {
	// Port the HTTP server listens on. Env: PRODUCT_PORT. Default: 8001.
	Port string
}

// LoadRateLimit reads RateLimitConfig from the environment.
func LoadRateLimit() RateLimitConfig {
	return RateLimitConfig{
		Port:              getEnv("PORT", "8000"),
		RateLimitRequests: getEnvInt("RATE_LIMIT_REQUESTS", 5),
		RateLimitWindow:   getEnvDuration("RATE_LIMIT_WINDOW_SECONDS", 60),
	}
}

// LoadProduct reads ProductConfig from the environment.
func LoadProduct() ProductConfig {
	return ProductConfig{
		Port: getEnv("PRODUCT_PORT", "8001"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallbackSeconds int) time.Duration {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return time.Duration(fallbackSeconds) * time.Second
}