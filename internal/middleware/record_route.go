package middleware

import "net/http"

// NewRecordRoute runs innermost, around the router: after the router has matched, it hands the matched pattern
// (never the raw path) back to NewRequestLog, also when the handler panics.
func NewRecordRoute() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Deferred, so a request whose handler panics is still logged with its route.
			defer func() {
				if route, ok := r.Context().Value(routeKey{}).(*string); ok {
					*route = r.Pattern
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
