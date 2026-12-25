package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDIsFreshAndIgnoresClientValues(t *testing.T) {
	seen := map[string]bool{}
	handler := NewRequestID()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen[RequestIDFrom(r.Context())] = true
	}))
	for i := 0; i < 50; i++ {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-Request-ID", "client-chosen")
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}
	if len(seen) != 50 || seen["client-chosen"] || seen[""] {
		t.Fatalf("ids = %v", seen)
	}
	for id := range seen {
		if len(id) != 32 {
			t.Fatalf("id %q is not 128 bits of hex", id)
		}
	}
	if RequestIDFrom(httptest.NewRequest(http.MethodGet, "/", nil).Context()) != "" {
		t.Fatal("a request without the middleware has an ID")
	}
}
