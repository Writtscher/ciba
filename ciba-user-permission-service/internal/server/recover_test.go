package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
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
		httptest.NewRequest(http.MethodGet, "/api/users/alice/permissions", nil),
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
		httptest.NewRequest(http.MethodGet, "/api/users/alice/permissions", nil),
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
		httptest.NewRequest(http.MethodGet, "/api/users/alice/permissions", nil),
	)
}
