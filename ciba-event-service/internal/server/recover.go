package server

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/prometheus/client_golang/prometheus"
)

// recoverPanics turns a panic in a handler into a 500, counts it and logs it with slog. Without it net/http
// only drops the connection and logs through the standard log package. http.ErrAbortHandler is
// passed on, because net/http uses it to abort a response on purpose.
func recoverPanics(next http.Handler, panics prometheus.Counter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if err, ok := recovered.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(recovered)
			}
			panics.Inc()
			slog.Error("panic in http handler",
				"method", r.Method,
				"path", r.URL.Path,
				"panic", recovered,
				"stack", string(debug.Stack()),
			)
			// If the handler already wrote the header, this only logs a superfluous WriteHeader.
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}()
		next.ServeHTTP(w, r)
	})
}
