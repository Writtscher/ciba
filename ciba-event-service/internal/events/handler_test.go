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

func listEvents(t *testing.T, finder *stubFinder, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	(&Handler{service: finder}).ListEvents(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestListEvents(t *testing.T) {
	t.Parallel()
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
	response := listEvents(t, finder, "/api/events?realm=ciba&days=3")

	// then
	if finder.gotRealm != "ciba" {
		t.Errorf("FindUserEvents() realm = %q, want ciba", finder.gotRealm)
	}
	if finder.gotDays != 3 {
		t.Errorf("FindUserEvents() days = %d, want 3", finder.gotDays)
	}
	if response.Code != http.StatusOK {
		t.Errorf("code = %d, want %d", response.Code, http.StatusOK)
	}
	want := `[{"id":"1","time":"2026-12-03T08:30:00Z","type":"LOGIN_ERROR","realmName":"ciba","clientId":"ciba-dashboard",` +
		`"error":"invalid_user_credentials","details":{"username":"max.mustermann"}},{"id":"2","type":"LOGOUT"}]` + "\n"
	if got := response.Body.String(); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
}

func TestListEventsDefaultsToSevenDays(t *testing.T) {
	t.Parallel()
	// given
	finder := &stubFinder{}

	// when
	response := listEvents(t, finder, "/api/events?realm=ciba")

	// then
	if finder.gotDays != 7 {
		t.Errorf("days = %d, want 7", finder.gotDays)
	}
	if response.Code != http.StatusOK {
		t.Errorf("code = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Body.String(); got != "[]\n" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestListEventsRejectsInvalidParameters(t *testing.T) {
	t.Parallel()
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
			t.Parallel()
			// given
			finder := &stubFinder{}

			// when
			response := listEvents(t, finder, tt.target)

			// then
			if response.Code != http.StatusBadRequest {
				t.Errorf("code = %d, want %d", response.Code, http.StatusBadRequest)
			}
			if got := response.Body.String(); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
			if finder.wasCalled {
				t.Error("FindUserEvents was called for invalid parameters")
			}
		})
	}
}

func TestListEventsAnswers500WhenEventsCannotBeRead(t *testing.T) {
	t.Parallel()
	// given
	finder := &stubFinder{err: errors.New("connection refused")}

	// when
	response := listEvents(t, finder, "/api/events?realm=ciba")

	// then
	if response.Code != http.StatusInternalServerError {
		t.Errorf("code = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	want := `{"message":"events could not be read"}` + "\n"
	if got := response.Body.String(); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}
