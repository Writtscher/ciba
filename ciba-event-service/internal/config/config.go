// Package config reads the configuration of the service from environment variables.
package config

import "os"

const defaultPort = "8083"

type Config struct {
	Port string
}

// Load reads the configuration; unset variables get their defaults.
func Load() Config {
	return Config{
		Port: getenv("PORT", defaultPort),
	}
}

func getenv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
