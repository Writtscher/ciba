package events

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type stubFinder struct {
	found     []UserEvent
	err       error
	gotRealm  string
	gotDays   int
	wasCalled bool
}

func (f *stubFinder) FindUserEvents(_ context.Context, realm string, days int) ([]UserEvent, error) {
	f.wasCalled = true
	f.gotRealm = realm
	f.gotDays = days
	return f.found, f.err
}

func listEvents(finder *stubFinder, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	(&Handler{service: finder}).ListEvents(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestListEvents(t *testing.T) {
	// given
	finder := &stubFinder{found: []UserEvent{
		{
			ID: "1", Time: time.Date(2026, 12, 3, 8, 30, 0, 0, time.UTC).UnixMilli(), Type: "LOGIN_ERROR",
			RealmName: "ciba", ClientID: "ciba-dashboard", Error: "invalid_user_credentials",
			Details: map[string]string{"username": "max.mustermann"},
		},
		{ID: "2", Type: "LOGOUT"},
	}}

	// when
	response := listEvents(finder, "/api/events?realm=ciba&days=3")

	// then
	if finder.gotRealm != "ciba" || finder.gotDays != 3 {
		t.Fatalf("FindUserEvents(%q, %d), want (ciba, 3)", finder.gotRealm, finder.gotDays)
	}
	want := `[{"id":"1","time":"2026-12-03T08:30:00Z","type":"LOGIN_ERROR","realmName":"ciba","clientId":"ciba-dashboard",` +
		`"error":"invalid_user_credentials","details":{"username":"max.mustermann"}},{"id":"2","type":"LOGOUT"}]` + "\n"
	if response.Code != http.StatusOK || response.Body.String() != want {
		t.Fatalf("code = %d, body = %s, want 200 %s", response.Code, response.Body, want)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
}

func TestListEventsDefaultsToSevenDays(t *testing.T) {
	// given
	finder := &stubFinder{}

	// when
	response := listEvents(finder, "/api/events?realm=ciba")

	// then
	if finder.gotDays != 7 {
		t.Fatalf("days = %d, want 7", finder.gotDays)
	}
	if response.Code != http.StatusOK || response.Body.String() != "[]\n" {
		t.Fatalf("code = %d, body = %s, want 200 []", response.Code, response.Body)
	}
}

func TestListEventsRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		wantBody string
	}{
		{"realm missing", "/api/events", `{"message":"realm is required"}` + "\n"},
		{"realm empty", "/api/events?realm=", `{"message":"realm is required"}` + "\n"},
		{"days zero", "/api/events?realm=ciba&days=0", `{"message":"days must be a number between 1 and 90"}` + "\n"},
		{"days too many", "/api/events?realm=ciba&days=91", `{"message":"days must be a number between 1 and 90"}` + "\n"},
		{"days no number", "/api/events?realm=ciba&days=week", `{"message":"days must be a number between 1 and 90"}` + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			finder := &stubFinder{}

			// when
			response := listEvents(finder, tt.target)

			// then
			if response.Code != http.StatusBadRequest || response.Body.String() != tt.wantBody {
				t.Fatalf("code = %d, body = %s, want 400 %s", response.Code, response.Body, tt.wantBody)
			}
			if finder.wasCalled {
				t.Fatal("FindUserEvents was called for invalid parameters")
			}
		})
	}
}

func TestListEventsAnswers500WhenEventsCannotBeRead(t *testing.T) {
	// given
	finder := &stubFinder{err: errors.New("connection refused")}

	// when
	response := listEvents(finder, "/api/events?realm=ciba")

	// then
	want := `{"message":"events could not be read"}` + "\n"
	if response.Code != http.StatusInternalServerError || response.Body.String() != want {
		t.Fatalf("code = %d, body = %s, want 500 %s", response.Code, response.Body, want)
	}
}
