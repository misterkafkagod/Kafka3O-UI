package middleware

import "net/http"

// NewCrossOrigin refuses unsafe cross-site requests (POST, PUT, DELETE, …) with Go's CrossOriginProtection, which
// checks Sec-Fetch-Site and falls back to comparing Origin with Host. No extra origin is trusted.
func NewCrossOrigin() func(http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	return protection.Handler
}
