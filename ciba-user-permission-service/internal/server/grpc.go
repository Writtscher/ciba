package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// GRPCServer serves the gRPC services registered on it.
type GRPCServer struct {
	addr    string
	server  *grpc.Server
	metrics *grpcMetrics
}

// NewGRPCServer returns a GRPCServer on port. register adds the services to it; server
// reflection is added too, so clients such as grpcurl need no .proto file. It registers its own
// gRPC metrics in registerer.
func NewGRPCServer(
	port string,
	registerer prometheus.Registerer,
	register func(grpc.ServiceRegistrar),
) *GRPCServer {
	metrics := newGRPCMetrics(registerer)
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(
		instrumentGRPC(metrics),
		recoverGRPCPanics(metrics.panics),
	))
	register(server)
	reflection.Register(server)
	return &GRPCServer{addr: net.JoinHostPort("", port), server: server, metrics: metrics}
}

// Run binds the port, serves until ctx is done, then lets running calls finish for up to
// shutdownTimeout and stops the rest. It returns at once with an error if the port cannot be
// bound.
func (s *GRPCServer) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.addr, err)
	}
	slog.Info("grpc server started", "addr", listener.Addr().String())
	return s.serve(ctx, listener)
}

func (s *GRPCServer) serve(ctx context.Context, listener net.Listener) error {
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.server.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	slog.Info("grpc server shutting down")
	stopped := make(chan struct{})
	go func() {
		s.server.GracefulStop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(shutdownTimeout):
		s.server.Stop()
	}
	return nil
}

// grpcMetrics counts the calls of the gRPC server and the panics of its handlers.
type grpcMetrics struct {
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
	panics   prometheus.Counter
}

func newGRPCMetrics(registerer prometheus.Registerer) *grpcMetrics {
	factory := promauto.With(registerer)
	return &grpcMetrics{
		requests: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "ciba_user_permission_service_grpc_requests_total",
				Help: "Unary gRPC calls by full method name and status code.",
			},
			[]string{"method", "code"},
		),
		duration: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "ciba_user_permission_service_grpc_request_duration_seconds",
				Help:    "Duration of unary gRPC calls by full method name.",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method"},
		),
		panics: factory.NewCounter(prometheus.CounterOpts{
			Name: "ciba_user_permission_service_grpc_panics_total",
			Help: "Panics in gRPC handlers that were answered with INTERNAL.",
		}),
	}
}

// observe counts a call of method that ended with code and records its duration.
func (m *grpcMetrics) observe(method string, code codes.Code, duration time.Duration) {
	m.requests.WithLabelValues(method, code.String()).Inc()
	m.duration.WithLabelValues(method).Observe(duration.Seconds())
}

// instrumentGRPC returns an interceptor that counts every call and measures its duration in
// metrics. The method is the full name the server registered, so unknown methods do not reach
// it and cannot create new series.
func instrumentGRPC(metrics *grpcMetrics) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		request any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		response, err := handler(ctx, request)
		metrics.observe(info.FullMethod, status.Code(err), time.Since(start))
		return response, err
	}
}
