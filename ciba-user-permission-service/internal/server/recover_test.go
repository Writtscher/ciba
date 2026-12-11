package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRecoverAnswersWithInternalServerErrorOnPanic(t *testing.T) {
	t.Parallel()
	// given
	panics := prometheus.NewCounter(prometheus.CounterOpts{Name: "panics_total"})
	handler := recoverPanics(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("boom")
		}),
		panics,
	)
	recorder := httptest.NewRecorder()

	// when
	handler.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, "/healthz", nil),
	)

	// then
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if got := testutil.ToFloat64(panics); got != 1 {
		t.Errorf("panics = %v, want 1", got)
	}
}

func TestRecoverPassesResponseThroughWithoutPanic(t *testing.T) {
	t.Parallel()
	// given
	panics := prometheus.NewCounter(prometheus.CounterOpts{Name: "panics_total"})
	handler := recoverPanics(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}),
		panics,
	)
	recorder := httptest.NewRecorder()

	// when
	handler.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, "/healthz", nil),
	)

	// then
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("code = %d, want %d", recorder.Code, http.StatusAccepted)
	}
}

func TestRecoverRepanicsWithErrAbortHandler(t *testing.T) {
	t.Parallel()
	// given
	panics := prometheus.NewCounter(prometheus.CounterOpts{Name: "panics_total"})
	handler := recoverPanics(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		}),
		panics,
	)
	defer func() {
		// then
		err, _ := recover().(error)
		if !errors.Is(err, http.ErrAbortHandler) {
			t.Fatalf("recovered %v, want http.ErrAbortHandler", err)
		}
	}()

	// when
	handler.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/healthz", nil),
	)
}

var grpcInfo = &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}

func TestRecoverGRPCAnswersWithInternalOnPanic(t *testing.T) {
	t.Parallel()
	// given
	panics := prometheus.NewCounter(prometheus.CounterOpts{Name: "panics_total"})
	interceptor := recoverGRPCPanics(panics)

	// when
	response, err := interceptor(
		t.Context(),
		nil,
		grpcInfo,
		func(context.Context, any) (any, error) { panic("boom") },
	)

	// then
	if got := status.Code(err); got != codes.Internal {
		t.Fatalf("code = %s, want %s", got, codes.Internal)
	}
	if response != nil {
		t.Errorf("response = %v, want nil", response)
	}
	if got := testutil.ToFloat64(panics); got != 1 {
		t.Errorf("panics = %v, want 1", got)
	}
}

func TestRecoverGRPCPassesResponseThroughWithoutPanic(t *testing.T) {
	t.Parallel()
	// given
	panics := prometheus.NewCounter(prometheus.CounterOpts{Name: "panics_total"})
	interceptor := recoverGRPCPanics(panics)

	// when
	response, err := interceptor(
		t.Context(),
		nil,
		grpcInfo,
		func(context.Context, any) (any, error) { return "ok", nil },
	)

	// then
	if err != nil {
		t.Fatalf("interceptor() error = %v", err)
	}
	if response != "ok" {
		t.Errorf("response = %v, want ok", response)
	}
	if got := testutil.ToFloat64(panics); got != 0 {
		t.Errorf("panics = %v, want 0", got)
	}
}
