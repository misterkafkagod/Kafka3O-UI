package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireKnownHostKeepsTheFrontsRule(t *testing.T) {
	origins := map[string]string{"localhost:5173": "http://localhost:5173", "kafka.example.org": "https://kafka.example.org"}
	handler := NewRequireKnownHost(origins)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	cases := []struct {
		host, origin string
		status       int
	}{
		{"localhost:5173", "", 204},
		{"localhost:5173", "http://localhost:5173", 204},
		{"kafka.example.org", "https://kafka.example.org", 204},
		{"evil.example", "", http.StatusMisdirectedRequest},
		{"localhost:5173", "https://kafka.example.org", http.StatusForbidden},
		{"kafka.example.org", "http://localhost:5173", http.StatusForbidden},
	}
	for _, c := range cases {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Host = c.host
		if c.origin != "" {
			request.Header.Set("Origin", c.origin)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != c.status {
			t.Fatalf("host %q origin %q = %d, want %d", c.host, c.origin, recorder.Code, c.status)
		}
	}
}
