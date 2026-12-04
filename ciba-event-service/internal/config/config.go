// Package config reads the configuration of the service from environment variables.
package config

import "os"

const (
	defaultPort         = "8083"
	defaultNatsURL      = "nats://localhost:4222"
	defaultNatsStream   = "KEYCLOAK_EVENTS"
	defaultNatsConsumer = "ciba-event-service"
)

type Config struct {
	Port         string
	NatsURL      string
	NatsStream   string
	NatsConsumer string
}

// Load reads the configuration; unset variables get their defaults.
func Load() Config {
	return Config{
		Port:         getenv("PORT", defaultPort),
		NatsURL:      getenv("NATS_URL", defaultNatsURL),
		NatsStream:   getenv("NATS_STREAM", defaultNatsStream),
		NatsConsumer: getenv("NATS_CONSUMER", defaultNatsConsumer),
	}
}

func getenv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
