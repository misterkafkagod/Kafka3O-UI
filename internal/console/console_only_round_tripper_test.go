package console

import (
	"net/http"
	"net/url"
	"testing"
)

type countingRoundTripper struct{ calls int }

func (c *countingRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	c.calls++
	return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
}

func TestConsoleOnlyRoundTripperRefusesOtherDestinations(t *testing.T) {
	origin, _ := url.Parse("https://127.0.0.1:8443")
	next := &countingRoundTripper{}
	guard := newConsoleOnlyRoundTripper(origin, next)
	for _, target := range []string{
		"https://gateway.example:8081/api/v1/cluster", "http://127.0.0.1:8443/api/session",
		"https://127.0.0.1:8444/api/session", "https://127.0.0.1/api/session", "https://localhost:8443/api/session",
	} {
		request, _ := http.NewRequest(http.MethodGet, target, nil)
		if _, err := guard.RoundTrip(request); err == nil {
			t.Fatalf("%s was not refused", target)
		}
	}
	if next.calls != 0 {
		t.Fatalf("refused requests reached the transport %d times", next.calls)
	}
	request, _ := http.NewRequest(http.MethodGet, "https://127.0.0.1:8443/api/session", nil)
	if _, err := guard.RoundTrip(request); err != nil || next.calls != 1 {
		t.Fatalf("the Console request = %v after %d calls", err, next.calls)
	}
}
