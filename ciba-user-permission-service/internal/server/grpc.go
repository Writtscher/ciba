package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"runtime/debug"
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
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(metrics.instrument, metrics.recoverPanics))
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

// instrument counts every call and measures its duration. The method is the full name the
// server registered, so unknown methods do not reach it and cannot create new series.
func (m *grpcMetrics) instrument(
	ctx context.Context,
	request any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	response, err := handler(ctx, request)
	m.requests.WithLabelValues(info.FullMethod, status.Code(err).String()).Inc()
	m.duration.WithLabelValues(info.FullMethod).Observe(time.Since(start).Seconds())
	return response, err
}

// recoverPanics turns a panic in a handler into INTERNAL, counts it and logs it with slog.
// Without it a panic would stop the whole service.
func (m *grpcMetrics) recoverPanics(
	ctx context.Context,
	request any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (response any, err error) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}
		m.panics.Inc()
		slog.ErrorContext(ctx, "panic in grpc handler",
			"method", info.FullMethod,
			"panic", recovered,
			"stack", string(debug.Stack()),
		)
		response, err = nil, status.Error(codes.Internal, "internal error")
	}()
	return handler(ctx, request)
}
