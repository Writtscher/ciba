package events

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"ciba-event-service/internal/api"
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

func listEvents(t *testing.T, finder *stubFinder, params api.ListEventsParams) api.ListEventsResponseObject {
	t.Helper()
	response, err := (&Handler{service: finder}).ListEvents(context.Background(), api.ListEventsRequestObject{Params: params})
	if err != nil {
		t.Fatalf("ListEvents() error = %v", err)
	}
	return response
}

func pointer[T any](value T) *T { return &value }

func TestListEvents(t *testing.T) {
	// given
	eventTime := time.Date(2026, 12, 3, 8, 30, 0, 0, time.UTC)
	finder := &stubFinder{found: []UserEvent{
		{
			ID: "1", Time: eventTime.UnixMilli(), Type: "LOGIN_ERROR", RealmName: "ciba",
			ClientID: "ciba-dashboard", Error: "invalid_user_credentials",
			Details: map[string]string{"username": "max.mustermann"},
		},
		{ID: "2", Type: "LOGOUT"},
	}}

	// when
	response := listEvents(t, finder, api.ListEventsParams{Realm: "ciba", Days: pointer(3)})

	// then
	if finder.gotRealm != "ciba" || finder.gotDays != 3 {
		t.Fatalf("FindUserEvents(%q, %d), want (ciba, 3)", finder.gotRealm, finder.gotDays)
	}
	want := api.ListEvents200JSONResponse{
		{
			Id: "1", Time: &eventTime, Type: "LOGIN_ERROR", RealmName: pointer("ciba"),
			ClientId: pointer("ciba-dashboard"), Error: pointer("invalid_user_credentials"),
			Details: &map[string]string{"username": "max.mustermann"},
		},
		{Id: "2", Type: "LOGOUT"},
	}
	if !reflect.DeepEqual(response, want) {
		t.Fatalf("response = %+v, want %+v", response, want)
	}
}

func TestListEventsDefaultsToSevenDays(t *testing.T) {
	// given
	finder := &stubFinder{}

	// when
	response := listEvents(t, finder, api.ListEventsParams{Realm: "ciba"})

	// then
	if finder.gotDays != 7 {
		t.Fatalf("days = %d, want 7", finder.gotDays)
	}
	if !reflect.DeepEqual(response, api.ListEvents200JSONResponse{}) {
		t.Fatalf("response = %#v, want an empty list", response)
	}
}

func TestListEventsRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		name   string
		params api.ListEventsParams
	}{
		{"realm empty", api.ListEventsParams{}},
		{"days zero", api.ListEventsParams{Realm: "ciba", Days: pointer(0)}},
		{"days too many", api.ListEventsParams{Realm: "ciba", Days: pointer(91)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			finder := &stubFinder{}

			// when
			response := listEvents(t, finder, tt.params)

			// then
			if _, ok := response.(api.ListEvents400JSONResponse); !ok {
				t.Fatalf("response = %#v, want 400", response)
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
	response := listEvents(t, finder, api.ListEventsParams{Realm: "ciba"})

	// then
	want := api.ListEvents500JSONResponse{Message: "events could not be read"}
	if !reflect.DeepEqual(response, want) {
		t.Fatalf("response = %#v, want %#v", response, want)
	}
}
