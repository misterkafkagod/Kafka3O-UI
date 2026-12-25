package middleware

import "net/http"

// NewRequireKnownHost keeps the front's rule: the Host must be one of the configured console hosts (421 otherwise),
// and a browser Origin, when sent, must be the one paired with that Host (403 otherwise).
func NewRequireKnownHost(origins map[string]string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, known := origins[r.Host]
			if !known {
				http.Error(w, "unexpected host", http.StatusMisdirectedRequest)
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" && origin != allowed {
				http.Error(w, "unexpected origin", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
