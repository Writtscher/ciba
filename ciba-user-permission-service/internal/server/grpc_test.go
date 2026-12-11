package server

import (
	"context"
	"net"
	"testing"
	"time"

	permissionv1 "ciba-protobuf/gen/go/ciba/permission/v1"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const (
	getPermissionsMethod = "/ciba.permission.v1.PermissionService/GetPermissions"
	setPermissionsMethod = "/ciba.permission.v1.PermissionService/SetPermissions"
)

// stubPermissionService answers GetPermissions and panics on SetPermissions.
type stubPermissionService struct {
	permissionv1.UnimplementedPermissionServiceServer
}

func (stubPermissionService) GetPermissions(
	context.Context,
	*permissionv1.GetPermissionsRequest,
) (*permissionv1.GetPermissionsResponse, error) {
	return &permissionv1.GetPermissionsResponse{UserId: "alice"}, nil
}

func (stubPermissionService) SetPermissions(
	context.Context,
	*permissionv1.SetPermissionsRequest,
) (*permissionv1.SetPermissionsResponse, error) {
	panic("boom")
}

func registerStub(registrar grpc.ServiceRegistrar) {
	permissionv1.RegisterPermissionServiceServer(registrar, stubPermissionService{})
}

// startGRPC serves srv in memory until the test ends and returns a client of it.
func startGRPC(t *testing.T, srv *GRPCServer) permissionv1.PermissionServiceClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- srv.serve(ctx, listener) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return permissionv1.NewPermissionServiceClient(conn)
}

func TestGRPCServerCountsCalls(t *testing.T) {
	t.Parallel()
	// given
	srv := NewGRPCServer("0", prometheus.NewRegistry(), registerStub)
	client := startGRPC(t, srv)

	// when
	response, err := client.GetPermissions(
		t.Context(),
		&permissionv1.GetPermissionsRequest{UserId: "alice"},
	)

	// then
	if err != nil {
		t.Fatalf("GetPermissions() error = %v", err)
	}
	if got := response.GetUserId(); got != "alice" {
		t.Errorf("user_id = %q, want %q", got, "alice")
	}
	counter := srv.metrics.requests.WithLabelValues(getPermissionsMethod, "OK")
	if got := testutil.ToFloat64(counter); got != 1 {
		t.Errorf("requests{%s, OK} = %v, want 1", getPermissionsMethod, got)
	}
	if got := testutil.CollectAndCount(srv.metrics.duration); got != 1 {
		t.Errorf("duration series = %d, want 1", got)
	}
}

func TestGRPCServerAnswersPanicWithInternal(t *testing.T) {
	t.Parallel()
	// given
	srv := NewGRPCServer("0", prometheus.NewRegistry(), registerStub)
	client := startGRPC(t, srv)

	// when
	_, err := client.SetPermissions(
		t.Context(),
		&permissionv1.SetPermissionsRequest{UserId: "alice"},
	)

	// then
	if got := status.Code(err); got != codes.Internal {
		t.Fatalf("code = %s, want %s", got, codes.Internal)
	}
	if got := testutil.ToFloat64(srv.metrics.panics); got != 1 {
		t.Errorf("panics = %v, want 1", got)
	}
	counter := srv.metrics.requests.WithLabelValues(setPermissionsMethod, "Internal")
	if got := testutil.ToFloat64(counter); got != 1 {
		t.Errorf("requests{%s, Internal} = %v, want 1", setPermissionsMethod, got)
	}
}

func TestGRPCServerRegistersReflection(t *testing.T) {
	t.Parallel()
	// given
	srv := NewGRPCServer("0", prometheus.NewRegistry(), registerStub)

	// when
	services := srv.server.GetServiceInfo()

	// then
	for _, name := range []string{
		"ciba.permission.v1.PermissionService",
		"grpc.reflection.v1.ServerReflection",
	} {
		if _, ok := services[name]; !ok {
			t.Errorf("service %s not registered", name)
		}
	}
}

func TestGRPCRunReturnsErrorWhenPortIsInUse(t *testing.T) {
	t.Parallel()
	// given
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	srv := NewGRPCServer(port, prometheus.NewRegistry(), registerStub)

	// when
	err = srv.Run(t.Context())

	// then
	if err == nil {
		t.Fatal("Run returned nil, want an error for a port in use")
	}
}

func TestGRPCRunStopsWhenContextIsDone(t *testing.T) {
	t.Parallel()
	// given
	srv := NewGRPCServer("0", prometheus.NewRegistry(), registerStub)
	ctx, cancel := context.WithCancel(t.Context())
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
	case <-time.After(2 * shutdownTimeout):
		t.Fatal("Run did not return after the context was done")
	}
}
