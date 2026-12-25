package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCrossOriginRefusesUnsafeCrossSiteRequests(t *testing.T) {
	calls := 0
	handler := NewCrossOrigin()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(204) }))
	cases := []struct {
		method, site string
		status       int
	}{
		{http.MethodPost, "cross-site", http.StatusForbidden},
		{http.MethodPost, "same-site", http.StatusForbidden},
		{http.MethodPost, "same-origin", 204},
		{http.MethodGet, "cross-site", 204},
	}
	for _, c := range cases {
		request := httptest.NewRequest(c.method, "http://localhost:5173/api/session/logout", nil)
		request.Header.Set("Sec-Fetch-Site", c.site)
		recorder := httptest.NewRecorder()
		before := calls
		handler.ServeHTTP(recorder, request)
		if recorder.Code != c.status {
			t.Fatalf("%s %s = %d, want %d", c.method, c.site, recorder.Code, c.status)
		}
		if c.status == http.StatusForbidden && calls != before {
			t.Fatalf("%s %s reached the handler", c.method, c.site)
		}
	}
}
