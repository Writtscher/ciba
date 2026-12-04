package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	// given
	for _, key := range []string{"PORT", "NATS_URL", "NATS_STREAM", "NATS_CONSUMER", "DATABASE_URL"} {
		t.Setenv(key, "")
	}

	// when
	cfg := Load()

	// then
	want := Config{
		Port:         defaultPort,
		NatsURL:      defaultNatsURL,
		NatsStream:   defaultNatsStream,
		NatsConsumer: defaultNatsConsumer,
		DatabaseURL:  defaultDatabaseURL,
	}
	if cfg != want {
		t.Fatalf("Load() = %+v, want %+v", cfg, want)
	}
}

func TestLoadFromEnv(t *testing.T) {
	// given
	t.Setenv("PORT", "9000")
	t.Setenv("NATS_URL", "nats://nats:4222")
	t.Setenv("NATS_STREAM", "EVENTS")
	t.Setenv("NATS_CONSUMER", "other")
	t.Setenv("DATABASE_URL", "postgres://db/events")

	// when
	cfg := Load()

	// then
	want := Config{
		Port:         "9000",
		NatsURL:      "nats://nats:4222",
		NatsStream:   "EVENTS",
		NatsConsumer: "other",
		DatabaseURL:  "postgres://db/events",
	}
	if cfg != want {
		t.Fatalf("Load() = %+v, want %+v", cfg, want)
	}
}
