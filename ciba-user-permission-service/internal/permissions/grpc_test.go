package permissions

import (
	"context"
	"errors"
	"slices"
	"testing"

	permissionv1 "ciba-protobuf/gen/go/ciba/permission/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// stubService answers with fixed permissions or errors and records the last set.
type stubService struct {
	permissions []string
	err         error
	setUserID   string
}

func (s *stubService) FindPermissions(context.Context, string) ([]string, error) {
	return s.permissions, s.err
}

func (s *stubService) SetPermissions(
	_ context.Context,
	userID string,
	_ []string,
) ([]string, error) {
	s.setUserID = userID
	return s.permissions, s.err
}

func TestGetPermissions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		userID          string
		service         *stubService
		wantCode        codes.Code
		wantUserID      string
		wantPermissions []string
	}{
		{
			name:            "permissions",
			userID:          " alice ",
			service:         &stubService{permissions: []string{"events:read", "users:read"}},
			wantCode:        codes.OK,
			wantUserID:      "alice",
			wantPermissions: []string{"events:read", "users:read"},
		},
		{
			name:       "no permissions",
			userID:     "alice",
			service:    &stubService{},
			wantCode:   codes.OK,
			wantUserID: "alice",
		},
		{
			name:     "blank user id",
			userID:   " ",
			service:  &stubService{},
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "store error",
			userID:   "alice",
			service:  &stubService{err: errors.New("boom")},
			wantCode: codes.Internal,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			server := &GRPCServer{service: tt.service}

			// when
			response, err := server.GetPermissions(
				t.Context(),
				&permissionv1.GetPermissionsRequest{UserId: tt.userID},
			)

			// then
			if got := status.Code(err); got != tt.wantCode {
				t.Fatalf("code = %s, want %s", got, tt.wantCode)
			}
			if got := response.GetUserId(); got != tt.wantUserID {
				t.Errorf("user_id = %q, want %q", got, tt.wantUserID)
			}
			if got := response.GetPermissions(); !slices.Equal(got, tt.wantPermissions) {
				t.Errorf("permissions = %v, want %v", got, tt.wantPermissions)
			}
		})
	}
}

func TestSetPermissions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		request         *permissionv1.SetPermissionsRequest
		service         *stubService
		wantCode        codes.Code
		wantSetUserID   string
		wantPermissions []string
	}{
		{
			name: "permissions",
			request: &permissionv1.SetPermissionsRequest{
				UserId:      "alice",
				Permissions: []string{"users:read", "users:read"},
			},
			service:         &stubService{permissions: []string{"users:read"}},
			wantCode:        codes.OK,
			wantSetUserID:   "alice",
			wantPermissions: []string{"users:read"},
		},
		{
			name:          "empty list",
			request:       &permissionv1.SetPermissionsRequest{UserId: "alice"},
			service:       &stubService{permissions: []string{}},
			wantCode:      codes.OK,
			wantSetUserID: "alice",
		},
		{
			name:     "blank user id",
			request:  &permissionv1.SetPermissionsRequest{UserId: " "},
			service:  &stubService{},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "blank permission",
			request: &permissionv1.SetPermissionsRequest{
				UserId:      "alice",
				Permissions: []string{"users:read", " "},
			},
			service:  &stubService{},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "store error",
			request: &permissionv1.SetPermissionsRequest{
				UserId:      "alice",
				Permissions: []string{"users:read"},
			},
			service:       &stubService{err: errors.New("boom")},
			wantCode:      codes.Internal,
			wantSetUserID: "alice",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			server := &GRPCServer{service: tt.service}

			// when
			response, err := server.SetPermissions(t.Context(), tt.request)

			// then
			if got := status.Code(err); got != tt.wantCode {
				t.Fatalf("code = %s, want %s", got, tt.wantCode)
			}
			if tt.service.setUserID != tt.wantSetUserID {
				t.Errorf("set user = %q, want %q", tt.service.setUserID, tt.wantSetUserID)
			}
			if got := response.GetPermissions(); !slices.Equal(got, tt.wantPermissions) {
				t.Errorf("permissions = %v, want %v", got, tt.wantPermissions)
			}
		})
	}
}
