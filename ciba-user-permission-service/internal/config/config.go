// Package config reads the configuration of the service from environment variables.
package config

import (
	"log/slog"
	"os"
	"time"
)

const (
	defaultPort         = "8082"
	defaultGRPCPort     = "9082"
	defaultValkeyAddr   = "localhost:6379"
	defaultCacheTimeout = 200 * time.Millisecond
)

// Config is the configuration of the service.
type Config struct {
	Port         string
	GRPCPort     string
	ValkeyAddr   string
	CacheTimeout time.Duration
}

// Load reads the configuration; unset variables get their defaults.
func Load() Config {
	return Config{
		Port:         getenv("PORT", defaultPort),
		GRPCPort:     getenv("GRPC_PORT", defaultGRPCPort),
		ValkeyAddr:   getenv("VALKEY_ADDR", defaultValkeyAddr),
		CacheTimeout: getDuration("CACHE_TIMEOUT", defaultCacheTimeout),
	}
}

func getenv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

// getDuration reads a duration such as "200ms"; an invalid value is logged and replaced by
// fallback.
func getDuration(key string, fallback time.Duration) time.Duration {
	value := getenv(key, "")
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		slog.Warn("invalid duration, using default", "key", key, "value", value, "default", fallback)
		return fallback
	}
	return duration
}
