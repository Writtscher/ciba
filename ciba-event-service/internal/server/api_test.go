package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"ciba-event-service/internal/api"
)

type stubAPI struct {
	gotParams api.ListEventsParams
	wasCalled bool
}

func (s *stubAPI) ListEvents(_ context.Context, request api.ListEventsRequestObject) (api.ListEventsResponseObject, error) {
	s.wasCalled = true
	s.gotParams = request.Params
	return api.ListEvents200JSONResponse{{Id: "1", Type: "LOGIN"}}, nil
}

func serveAPI(handler api.StrictServerInterface, target string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	newAPIRoutes(mux, handler)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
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
