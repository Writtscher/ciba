package config

import (
	"testing"
	"time"
)

// Not parallel: t.Setenv changes the process environment.
func TestLoad(t *testing.T) {
	tests := []struct {
		name             string
		port             string
		grpcPort         string
		valkeyAddr       string
		cacheTimeout     string
		wantPort         string
		wantGRPCPort     string
		wantValkeyAddr   string
		wantCacheTimeout time.Duration
	}{
		{
			name:             "defaults",
			wantPort:         "8082",
			wantGRPCPort:     "9082",
			wantValkeyAddr:   "localhost:6379",
			wantCacheTimeout: 200 * time.Millisecond,
		},
		{
			name:             "from env",
			port:             "9000",
			grpcPort:         "9001",
			valkeyAddr:       "valkey:6379",
			cacheTimeout:     "1s",
			wantPort:         "9000",
			wantGRPCPort:     "9001",
			wantValkeyAddr:   "valkey:6379",
			wantCacheTimeout: time.Second,
		},
		{
			name:             "invalid cache timeout",
			cacheTimeout:     "soon",
			wantPort:         "8082",
			wantGRPCPort:     "9082",
			wantValkeyAddr:   "localhost:6379",
			wantCacheTimeout: 200 * time.Millisecond,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			t.Setenv("PORT", tt.port)
			t.Setenv("GRPC_PORT", tt.grpcPort)
			t.Setenv("VALKEY_ADDR", tt.valkeyAddr)
			t.Setenv("CACHE_TIMEOUT", tt.cacheTimeout)

			// when
			cfg := Load()

			// then
			if cfg.Port != tt.wantPort {
				t.Errorf("Port = %q, want %q", cfg.Port, tt.wantPort)
			}
			if cfg.GRPCPort != tt.wantGRPCPort {
				t.Errorf("GRPCPort = %q, want %q", cfg.GRPCPort, tt.wantGRPCPort)
			}
			if cfg.ValkeyAddr != tt.wantValkeyAddr {
				t.Errorf("ValkeyAddr = %q, want %q", cfg.ValkeyAddr, tt.wantValkeyAddr)
			}
			if cfg.CacheTimeout != tt.wantCacheTimeout {
				t.Errorf("CacheTimeout = %v, want %v", cfg.CacheTimeout, tt.wantCacheTimeout)
			}
		})
	}
}
