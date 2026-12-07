package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecoverAnswersWithInternalServerErrorOnPanic(t *testing.T) {
	t.Parallel()
	// given
	handler := recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))
	recorder := httptest.NewRecorder()

	// when
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/events", nil))

	// then
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestRecoverPassesResponseThroughWithoutPanic(t *testing.T) {
	t.Parallel()
	// given
	handler := recoverPanics(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	recorder := httptest.NewRecorder()

	// when
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/events", nil))

	// then
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("code = %d, want %d", recorder.Code, http.StatusAccepted)
	}
}

func TestRecoverRepanicsWithErrAbortHandler(t *testing.T) {
	t.Parallel()
	// given
	handler := recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))
	defer func() {
		// then
		err, _ := recover().(error)
		if !errors.Is(err, http.ErrAbortHandler) {
			t.Fatalf("recovered %v, want http.ErrAbortHandler", err)
		}
	}()

	// when
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/events", nil))
}
