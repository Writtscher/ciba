// Package config reads the configuration of the service from environment variables.
package config

import "os"

const (
	defaultPort         = "8083"
	defaultNATSURL      = "nats://localhost:4222"
	defaultNATSStream   = "KEYCLOAK_EVENTS"
	defaultNATSConsumer = "ciba-event-service"
	defaultDatabaseURL  = "postgres://events:events@localhost:5432/ciba?search_path=events"
)

// Config is the configuration of the service.
type Config struct {
	Port         string
	NATSURL      string
	NATSStream   string
	NATSConsumer string
	DatabaseURL  string
}

// Load reads the configuration; unset variables get their defaults.
func Load() Config {
	return Config{
		Port:         getenv("PORT", defaultPort),
		NATSURL:      getenv("NATS_URL", defaultNATSURL),
		NATSStream:   getenv("NATS_STREAM", defaultNATSStream),
		NATSConsumer: getenv("NATS_CONSUMER", defaultNATSConsumer),
		DatabaseURL:  getenv("DATABASE_URL", defaultDatabaseURL),
	}
}

func getenv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
