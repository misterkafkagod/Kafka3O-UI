package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type routeKey struct{}

// NewRequestLog writes one JSON line per request: request ID, method, route pattern, status and duration. It never
// logs the path's query, headers, cookies or body (F73-B7).
func NewRequestLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			route := new(string)
			recorder := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(recorder, r.WithContext(context.WithValue(r.Context(), routeKey{}, route)))
			if recorder.status == 0 {
				recorder.status = http.StatusOK
			}
			log.Info("request", "request_id", RequestIDFrom(r.Context()), "method", r.Method, "route", *route,
				"status", recorder.status, "duration_ms", time.Since(started).Milliseconds())
		})
	}
}
