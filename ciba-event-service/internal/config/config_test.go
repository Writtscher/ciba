package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		port string
		want string
	}{
		{"default", "", defaultPort},
		{"from env", "9000", "9000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			t.Setenv("PORT", tt.port)

			// when
			cfg := Load()

			// then
			if cfg.Port != tt.want {
				t.Fatalf("Port = %q, want %q", cfg.Port, tt.want)
			}
		})
	}
}
