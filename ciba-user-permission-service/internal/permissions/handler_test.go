package permissions

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetPermissions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		userID   string
		finder   stubFinder
		wantCode int
		wantBody string
	}{
		{
			name:     "permissions",
			userID:   "alice",
			finder:   stubFinder{permissions: []string{"events:read", "users:read"}},
			wantCode: http.StatusOK,
			wantBody: `{"userId":"alice","permissions":["events:read","users:read"]}` + "\n",
		},
		{
			name:     "no permissions",
			userID:   "alice",
			finder:   stubFinder{},
			wantCode: http.StatusOK,
			wantBody: `{"userId":"alice","permissions":[]}` + "\n",
		},
		{
			name:     "blank user id",
			userID:   " ",
			finder:   stubFinder{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"message":"userId is required"}` + "\n",
		},
		{
			name:     "store error",
			userID:   "alice",
			finder:   stubFinder{err: errors.New("boom")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"message":"permissions could not be read"}` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			handler := &Handler{service: tt.finder}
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
