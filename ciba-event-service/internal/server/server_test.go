package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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
	srv := New(port, stubActuator{}, stubEvents{})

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
	srv := New("0", stubActuator{}, stubEvents{})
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

type stubEvents struct{}

func (stubEvents) ListEvents(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusAccepted)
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
		{"events", http.MethodGet, "/api/events?realm=ciba", http.StatusAccepted},
		{"other method", http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
		{"swagger ui", http.MethodGet, "/swagger/index.html", http.StatusOK},
		{"swagger doc", http.MethodGet, "/swagger/doc.json", http.StatusOK},
		{"swagger without slash", http.MethodGet, "/swagger", http.StatusMovedPermanently},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			router := newRouter(stubActuator{}, stubEvents{})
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
	router := newRouter(stubActuator{}, stubEvents{})
	recorder := httptest.NewRecorder()

	// when
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))

	// then
	for _, path := range []string{`"/healthz"`, `"/api/events"`} {
		if !strings.Contains(recorder.Body.String(), path) {
			t.Fatalf("doc.json does not contain %s", path)
		}
	}
}
