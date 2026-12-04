package actuator

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubHealthChecker Status

func (s stubHealthChecker) Check(context.Context) Status {
	return Status(s)
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name     string
		status   Status
		wantCode int
		wantBody string
	}{
		{"up", StatusUp, http.StatusOK, `{"status":"UP"}` + "\n"},
		{"down", StatusDown, http.StatusServiceUnavailable, `{"status":"DOWN"}` + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			handler := &Handler{health: stubHealthChecker(tt.status)}
			recorder := httptest.NewRecorder()

			// when
			handler.Health(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))

			// then
			if recorder.Code != tt.wantCode || recorder.Body.String() != tt.wantBody {
				t.Fatalf("code = %d, body = %s, want %d %s", recorder.Code, recorder.Body, tt.wantCode, tt.wantBody)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", got)
			}
		})
	}
}
