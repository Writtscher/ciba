package permissions

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// stubService answers with fixed permissions or errors and records the last set.
type stubService struct {
	permissions []string
	err         error
	setUserID   string
	setInput    []string
}

func (s *stubService) FindPermissions(context.Context, string) ([]string, error) {
	return s.permissions, s.err
}

func (s *stubService) SetPermissions(
	_ context.Context,
	userID string,
	permissions []string,
) ([]string, error) {
	s.setUserID = userID
	s.setInput = permissions
	return s.permissions, s.err
}

func TestGetPermissions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		userID   string
		service  *stubService
		wantCode int
		wantBody string
	}{
		{
			name:     "permissions",
			userID:   "alice",
			service:  &stubService{permissions: []string{"events:read", "users:read"}},
			wantCode: http.StatusOK,
			wantBody: `{"userId":"alice","permissions":["events:read","users:read"]}` + "\n",
		},
		{
			name:     "no permissions",
			userID:   "alice",
			service:  &stubService{},
			wantCode: http.StatusOK,
			wantBody: `{"userId":"alice","permissions":[]}` + "\n",
		},
		{
			name:     "blank user id",
			userID:   " ",
			service:  &stubService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"userId is required"}` + "\n",
		},
		{
			name:     "store error",
			userID:   "alice",
			service:  &stubService{err: errors.New("boom")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"message":"permissions could not be read"}` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			handler := &Handler{service: tt.service}
			request := httptest.NewRequest(http.MethodGet, "/api/users/x/permissions", nil)
			request.SetPathValue("userId", tt.userID)
			recorder := httptest.NewRecorder()

			// when
			handler.GetPermissions(recorder, request)

			// then
			if recorder.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", recorder.Code, tt.wantCode)
			}
			if got := recorder.Body.String(); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
		})
	}
}

func TestSetPermissions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		userID   string
		body     string
		service  *stubService
		wantCode int
		wantBody string
	}{
		{
			name:     "permissions",
			userID:   "alice",
			body:     `{"permissions":["users:read"]}`,
			service:  &stubService{permissions: []string{"users:read"}},
			wantCode: http.StatusOK,
			wantBody: `{"userId":"alice","permissions":["users:read"]}` + "\n",
		},
		{
			name:     "empty list",
			userID:   "alice",
			body:     `{"permissions":[]}`,
			service:  &stubService{permissions: []string{}},
			wantCode: http.StatusOK,
			wantBody: `{"userId":"alice","permissions":[]}` + "\n",
		},
		{
			name:     "blank user id",
			userID:   " ",
			body:     `{"permissions":["users:read"]}`,
			service:  &stubService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"userId is required"}` + "\n",
		},
		{
			name:     "invalid json",
			userID:   "alice",
			body:     `{"permissions":`,
			service:  &stubService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"body must be {\"permissions\":[...]}"}` + "\n",
		},
		{
			name:     "wrong type",
			userID:   "alice",
			body:     `{"permissions":"users:read"}`,
			service:  &stubService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"body must be {\"permissions\":[...]}"}` + "\n",
		},
		{
			name:     "permissions missing",
			userID:   "alice",
			body:     `{}`,
			service:  &stubService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"permissions is required"}` + "\n",
		},
		{
			name:     "permissions null",
			userID:   "alice",
			body:     `{"permissions":null}`,
			service:  &stubService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"permissions is required"}` + "\n",
		},
		{
			name:     "blank permission",
			userID:   "alice",
			body:     `{"permissions":["users:read"," "]}`,
			service:  &stubService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"permissions must not be blank"}` + "\n",
		},
		{
			name:     "store error",
			userID:   "alice",
			body:     `{"permissions":["users:read"]}`,
			service:  &stubService{err: errors.New("boom")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"message":"permissions could not be set"}` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			handler := &Handler{service: tt.service}
			request := httptest.NewRequest(
				http.MethodPut,
				"/api/users/x/permissions",
				strings.NewReader(tt.body),
			)
			request.SetPathValue("userId", tt.userID)
			recorder := httptest.NewRecorder()

			// when
			handler.SetPermissions(recorder, request)

			// then
			if recorder.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", recorder.Code, tt.wantCode)
			}
			if got := recorder.Body.String(); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
		})
	}
}

func TestSetPermissionsPassesUserAndListToTheService(t *testing.T) {
	t.Parallel()
	// given
	service := &stubService{permissions: []string{"users:read"}}
	handler := &Handler{service: service}
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/users/alice/permissions",
		strings.NewReader(`{"permissions":["users:read","events:read"]}`),
	)
	request.SetPathValue("userId", " alice ")

	// when
	handler.SetPermissions(httptest.NewRecorder(), request)

	// then
	if service.setUserID != "alice" {
		t.Errorf("userId = %q, want alice", service.setUserID)
	}
	if want := []string{"users:read", "events:read"}; !slices.Equal(service.setInput, want) {
		t.Errorf("permissions = %v, want %v", service.setInput, want)
	}
}
