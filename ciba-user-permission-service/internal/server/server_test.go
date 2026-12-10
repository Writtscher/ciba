package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func TestRunReturnsErrorWhenPortIsInUse(t *testing.T) {
	t.Parallel()
	// given
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	srv := New(port, prometheus.NewRegistry(), stubActuator{}, stubPermissions{})

	// when
	err = srv.Run(t.Context())

	// then
	if err == nil {
		t.Fatal("Run returned nil, want an error for a port in use")
	}
}

func TestRunStopsWhenContextIsDone(t *testing.T) {
	t.Parallel()
	// given
	srv := New("0", prometheus.NewRegistry(), stubActuator{}, stubPermissions{})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	// when
	go func() { done <- srv.Run(ctx) }()
	cancel()

	// then
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v, want nil", err)
		}
	case <-time.After(shutdownTimeout):
		t.Fatal("Run did not return after the context was done")
	}
}

type stubActuator struct{}

func (stubActuator) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusTeapot)
}

type stubPermissions struct{}

func (stubPermissions) GetPermissions(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusAccepted)
}

func (stubPermissions) SetPermissions(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusCreated)
}

// Not parallel: swag writes the global SwaggerInfo on every request to /swagger/.
func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		target   string
		wantCode int
	}{
		{"health", http.MethodGet, "/healthz", http.StatusTeapot},
		{"permissions", http.MethodGet, "/api/users/alice/permissions", http.StatusAccepted},
		{"set permissions", http.MethodPut, "/api/users/alice/permissions", http.StatusCreated},
		{"other method", http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
		{"swagger ui", http.MethodGet, "/swagger/index.html", http.StatusOK},
		{"swagger doc", http.MethodGet, "/swagger/doc.json", http.StatusOK},
		{"swagger without slash", http.MethodGet, "/swagger", http.StatusMovedPermanently},
		{"metrics", http.MethodGet, "/metrics", http.StatusNonAuthoritativeInfo},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			router := newRouter(stubActuator{}, stubPermissions{}, stubMetrics)
			recorder := httptest.NewRecorder()

			// when
			router.ServeHTTP(recorder, httptest.NewRequest(tt.method, tt.target, nil))

			// then
			if recorder.Code != tt.wantCode {
				t.Fatalf("code = %d, want %d", recorder.Code, tt.wantCode)
			}
		})
	}
}

// Not parallel: swag writes the global SwaggerInfo on every request to /swagger/.
func TestSwaggerDocDescribesTheAPI(t *testing.T) {
	// given
	router := newRouter(stubActuator{}, stubPermissions{}, stubMetrics)
	recorder := httptest.NewRecorder()

	// when
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))

	// then
	for _, path := range []string{`"/healthz"`, `"/api/users/{userId}/permissions"`, `"put"`} {
		if !strings.Contains(recorder.Body.String(), path) {
			t.Fatalf("doc.json does not contain %s", path)
		}
	}
}

var stubMetrics = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNonAuthoritativeInfo)
})

func TestMetricsEndpointServesTheRegistry(t *testing.T) {
	t.Parallel()
	// given
	registry := prometheus.NewRegistry()
	registry.MustRegister(prometheus.NewCounter(prometheus.CounterOpts{Name: "registered_total"}))
	handler := New("0", registry, stubActuator{}, stubPermissions{}).server.Handler
	handler.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/healthz", nil),
	)
	recorder := httptest.NewRecorder()

	// when
	handler.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, "/metrics", nil),
	)

	// then
	if recorder.Code != http.StatusOK {
		t.Fatalf("code = %d, want %d", recorder.Code, http.StatusOK)
	}
	body := recorder.Body.String()
	for _, name := range []string{
		"registered_total",
		`ciba_user_permission_service_http_requests_total` +
			`{code="418",method="GET",route="GET /healthz"} 1`,
		"ciba_user_permission_service_http_request_duration_seconds",
		"ciba_user_permission_service_http_panics_total",
	} {
		if !strings.Contains(body, name) {
			t.Errorf("/metrics does not contain %s", name)
		}
	}
}
