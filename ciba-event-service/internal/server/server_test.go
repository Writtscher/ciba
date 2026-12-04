package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ciba-event-service/internal/api"
)

func TestRunReturnsErrorWhenPortIsInUse(t *testing.T) {
	// given
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	srv := New(port, &stubActuator{}, &stubAPI{})

	// when
	err = srv.Run(context.Background())

	// then
	if err == nil {
		t.Fatal("Run returned nil, want an error for a port in use")
	}
}

func TestRunStopsWhenContextIsDone(t *testing.T) {
	// given
	srv := New("0", &stubActuator{}, &stubAPI{})
	ctx, cancel := context.WithCancel(context.Background())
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

func (stubActuator) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth503JSONResponse{Status: api.DOWN}, nil
}

func TestHealthzRoute(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		wantCode int
		wantBody string
	}{
		{"get", http.MethodGet, http.StatusServiceUnavailable, `{"status":"DOWN"}` + "\n"},
		{"other method", http.MethodPost, http.StatusMethodNotAllowed, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			router := newRouter(&apiHandler{ActuatorAPI: &stubActuator{}, EventsAPI: &stubAPI{}})
			recorder := httptest.NewRecorder()

			// when
			router.ServeHTTP(recorder, httptest.NewRequest(tt.method, "/healthz", nil))

			// then
			if recorder.Code != tt.wantCode {
				t.Fatalf("code = %d, want %d", recorder.Code, tt.wantCode)
			}
			if tt.wantBody != "" && recorder.Body.String() != tt.wantBody {
				t.Fatalf("body = %s, want %s", recorder.Body, tt.wantBody)
			}
		})
	}
}

type stubAPI struct {
	gotParams api.ListEventsParams
	wasCalled bool
}

func (s *stubAPI) ListEvents(_ context.Context, request api.ListEventsRequestObject) (api.ListEventsResponseObject, error) {
	s.wasCalled = true
	s.gotParams = request.Params
	return api.ListEvents200JSONResponse{{Id: "1", Type: "LOGIN"}}, nil
}

func serveAPI(eventsAPI EventsAPI, target string) *httptest.ResponseRecorder {
	router := newRouter(&apiHandler{ActuatorAPI: &stubActuator{}, EventsAPI: eventsAPI})
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestAPIRoutesPassParametersAndWriteJSON(t *testing.T) {
	// given
	handler := &stubAPI{}

	// when
	response := serveAPI(handler, "/api/events?realm=ciba&days=3")

	// then
	if handler.gotParams.Realm != "ciba" || handler.gotParams.Days == nil || *handler.gotParams.Days != 3 {
		t.Fatalf("params = %+v, want realm ciba, days 3", handler.gotParams)
	}
	want := `[{"id":"1","type":"LOGIN"}]` + "\n"
	if response.Code != http.StatusOK || response.Body.String() != want {
		t.Fatalf("code = %d, body = %s, want 200 %s", response.Code, response.Body, want)
	}
}

func TestAPIRoutesAnswerInvalidParametersWithJSON(t *testing.T) {
	tests := []struct {
		name   string
		target string
	}{
		{"realm missing", "/api/events"},
		{"days no number", "/api/events?realm=ciba&days=week"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			handler := &stubAPI{}

			// when
			response := serveAPI(handler, tt.target)

			// then
			if response.Code != http.StatusBadRequest || response.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("code = %d, content type = %q, want 400 application/json", response.Code, response.Header().Get("Content-Type"))
			}
			if handler.wasCalled {
				t.Fatal("handler was called for invalid parameters")
			}
		})
	}
}
