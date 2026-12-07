package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestInstrumentCountsRequestsByRouteAndCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		method    string
		target    string
		wantRoute string
		wantCode  string
	}{
		{"matched route", http.MethodGet, "/items/42", "GET /items/{id}", "201"},
		{"unknown path", http.MethodGet, "/unknown", "unmatched", "404"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			metrics := newHTTPMetrics(prometheus.NewRegistry())
			mux := http.NewServeMux()
			mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
			})
			handler := metrics.instrument(mux)

			// when
			handler.ServeHTTP(
				httptest.NewRecorder(),
				httptest.NewRequest(tt.method, tt.target, nil),
			)

			// then
			counter := metrics.requests.WithLabelValues(tt.method, tt.wantRoute, tt.wantCode)
			if got := testutil.ToFloat64(counter); got != 1 {
				t.Errorf(
					"requests{%s, %s, %s} = %v, want 1",
					tt.method,
					tt.wantRoute,
					tt.wantCode,
					got,
				)
			}
			if got := testutil.CollectAndCount(metrics.duration); got != 1 {
				t.Errorf("duration series = %d, want 1", got)
			}
		})
	}
}

func TestInstrumentCountsImplicitStatusOK(t *testing.T) {
	t.Parallel()
	// given
	metrics := newHTTPMetrics(prometheus.NewRegistry())
	handler := metrics.instrument(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))

	// when
	handler.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil),
	)

	// then
	counter := metrics.requests.WithLabelValues(http.MethodGet, "unmatched", "200")
	if got := testutil.ToFloat64(counter); got != 1 {
		t.Errorf("requests{GET, unmatched, 200} = %v, want 1", got)
	}
}
