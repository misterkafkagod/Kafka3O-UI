package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequestTimeoutCancelsTheContext(t *testing.T) {
	var ended error
	handler := NewRequestTimeout(20 * time.Millisecond)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			ended = r.Context().Err()
		case <-time.After(2 * time.Second):
		}
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if !errors.Is(ended, context.DeadlineExceeded) {
		t.Fatalf("context ended with %v", ended)
	}
}
