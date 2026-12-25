// Package middleware holds the console's HTTP decorators, one concern each, applied in the order fixed by
// server.NewHandler.
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

type requestIDKey struct{}

// NewRequestID gives every request a fresh 128-bit random ID in its context. A client-sent ID is never used.
func NewRequestID() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var id [16]byte
			_, _ = rand.Read(id[:]) // crypto/rand.Read never fails
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, hex.EncodeToString(id[:]))))
		})
	}
}
