package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"ciba-event-service/internal/health"
)

type stubHealthChecker health.Status

func (s stubHealthChecker) Check(context.Context) health.Status {
	return health.Status(s)
}

func TestHealthz(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		status   health.Status
		wantCode int
		wantBody string
	}{
		{"up", http.MethodGet, health.StatusUp, http.StatusOK, `{"status":"UP"}` + "\n"},
		{"down", http.MethodGet, health.StatusDown, http.StatusServiceUnavailable, `{"status":"DOWN"}` + "\n"},
		{"other method", http.MethodPost, health.StatusUp, http.StatusMethodNotAllowed, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			router := newRouter(&apiHandler{EventsAPI: &stubAPI{}, healthChecker: stubHealthChecker(tt.status)})
			req := httptest.NewRequest(tt.method, "/healthz", nil)
			rec := httptest.NewRecorder()

			// when
			router.ServeHTTP(rec, req)

			// then
			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.wantBody == "" {
				return
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want %q", got, "application/json")
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}
