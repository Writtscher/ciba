package permissions

import (
	"context"
	"log/slog"
	"strings"

	permissionv1 "ciba-protobuf/gen/go/ciba/permission/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// permissionManager is the part of Service the gRPC server needs.
type permissionManager interface {
	FindPermissions(ctx context.Context, userID string) ([]string, error)
	SetPermissions(ctx context.Context, userID string, permissions []string) ([]string, error)
}

// GRPCServer serves the permissions of users as ciba.permission.v1.PermissionService.
type GRPCServer struct {
	permissionv1.UnimplementedPermissionServiceServer
	service permissionManager
}

// NewGRPCServer returns a GRPCServer that finds and sets the permissions through service.
func NewGRPCServer(service *Service) *GRPCServer {
	return &GRPCServer{service: service}
}

// GetPermissions returns the permissions set for the user, otherwise the default list.
func (s *GRPCServer) GetPermissions(
	ctx context.Context,
	request *permissionv1.GetPermissionsRequest,
) (*permissionv1.GetPermissionsResponse, error) {
	userID := strings.TrimSpace(request.GetUserId())
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	permissions, err := s.service.FindPermissions(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "permissions not read", "userId", userID, "error", err)
		return nil, status.Error(codes.Internal, "permissions could not be read")
	}
	return &permissionv1.GetPermissionsResponse{UserId: userID, Permissions: permissions}, nil
}

// SetPermissions replaces the permissions of the user. Protobuf does not tell a missing list from
// an empty one, so both remove all permissions.
func (s *GRPCServer) SetPermissions(
	ctx context.Context,
	request *permissionv1.SetPermissionsRequest,
) (*permissionv1.SetPermissionsResponse, error) {
	userID := strings.TrimSpace(request.GetUserId())
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	for _, permission := range request.GetPermissions() {
		if strings.TrimSpace(permission) == "" {
			return nil, status.Error(codes.InvalidArgument, "permissions must not be blank")
		}
	}

	permissions, err := s.service.SetPermissions(ctx, userID, request.GetPermissions())
	if err != nil {
		slog.ErrorContext(ctx, "permissions not set", "userId", userID, "error", err)
		return nil, status.Error(codes.Internal, "permissions could not be set")
	}
	return &permissionv1.SetPermissionsResponse{UserId: userID, Permissions: permissions}, nil
}
