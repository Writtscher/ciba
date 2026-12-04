package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ciba-event-service/internal/events"
)

type stubEventFinder struct {
	found     []events.UserEvent
	err       error
	gotRealm  string
	gotSince  time.Time
	wasCalled bool
}

func (f *stubEventFinder) FindSince(_ context.Context, realm string, since time.Time) ([]events.UserEvent, error) {
	f.wasCalled = true
	f.gotRealm = realm
	f.gotSince = since
	return f.found, f.err
}

var fixedNow = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

func newEventsTestRouter(finder EventFinder) http.Handler {
	mux := http.NewServeMux()
	newEventsRoutes(mux, &eventsHandler{finder: finder, now: func() time.Time { return fixedNow }})
	return mux
}

func get(router http.Handler, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestListEvents(t *testing.T) {
	// given
	finder := &stubEventFinder{found: []events.UserEvent{
		{
			ID: "1", Time: time.Date(2026, 12, 3, 8, 30, 0, 0, time.UTC).UnixMilli(), Type: "LOGIN_ERROR",
			RealmName: "ciba", ClientID: "ciba-dashboard", Error: "invalid_user_credentials",
			Details: map[string]string{"username": "max.mustermann"},
		},
		{ID: "2", Type: "LOGOUT"},
	}}

	// when
	response := get(newEventsTestRouter(finder), "/api/events?realm=ciba&days=3")

	// then
	if response.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200, body %s", response.Code, response.Body)
	}
	if finder.gotRealm != "ciba" || !finder.gotSince.Equal(fixedNow.AddDate(0, 0, -3)) {
		t.Fatalf("FindSince(%q, %v), want (ciba, %v)", finder.gotRealm, finder.gotSince, fixedNow.AddDate(0, 0, -3))
	}
	want := `[{"clientId":"ciba-dashboard","details":{"username":"max.mustermann"},"error":"invalid_user_credentials",` +
		`"id":"1","realmName":"ciba","time":"2026-12-03T08:30:00Z","type":"LOGIN_ERROR"},{"id":"2","type":"LOGOUT"}]` + "\n"
	if response.Body.String() != want {
		t.Fatalf("body = %s, want %s", response.Body, want)
	}
}

func TestListEventsDefaultsToSevenDays(t *testing.T) {
	// given
	finder := &stubEventFinder{}

	// when
	response := get(newEventsTestRouter(finder), "/api/events?realm=ciba")

	// then
	if response.Code != http.StatusOK || response.Body.String() != "[]\n" {
		t.Fatalf("code = %d, body = %s, want 200 []", response.Code, response.Body)
	}
	if !finder.gotSince.Equal(fixedNow.AddDate(0, 0, -7)) {
		t.Fatalf("since = %v, want %v", finder.gotSince, fixedNow.AddDate(0, 0, -7))
	}
}

func TestListEventsRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		name   string
		target string
	}{
		{"realm missing", "/api/events"},
		{"realm empty", "/api/events?realm="},
		{"days zero", "/api/events?realm=ciba&days=0"},
		{"days too many", "/api/events?realm=ciba&days=91"},
		{"days no number", "/api/events?realm=ciba&days=week"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			finder := &stubEventFinder{}

			// when
			response := get(newEventsTestRouter(finder), tt.target)

			// then
			if response.Code != http.StatusBadRequest {
				t.Fatalf("code = %d, want 400", response.Code)
			}
			if response.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("content type = %q, want application/json", response.Header().Get("Content-Type"))
			}
			if finder.wasCalled {
				t.Fatal("FindSince was called for invalid parameters")
			}
		})
	}
}

func TestListEventsAnswers500WhenEventsCannotBeRead(t *testing.T) {
	// given
	finder := &stubEventFinder{err: errors.New("connection refused")}

	// when
	response := get(newEventsTestRouter(finder), "/api/events?realm=ciba")

	// then
	want := `{"message":"events could not be read"}` + "\n"
	if response.Code != http.StatusInternalServerError || response.Body.String() != want {
		t.Fatalf("code = %d, body = %s, want 500 %s", response.Code, response.Body, want)
	}
}
