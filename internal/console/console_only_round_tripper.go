package console

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// consoleOnlyRoundTripper refuses, before any connection, every request that is not for the Console origin, so
// no route or bug can make the server call a Gateway or any other host (F73-B10).
type consoleOnlyRoundTripper struct {
	origin *url.URL
	next   http.RoundTripper
}

func newConsoleOnlyRoundTripper(origin *url.URL, next http.RoundTripper) http.RoundTripper {
	return consoleOnlyRoundTripper{origin: origin, next: next}
}

// RoundTrip passes the request on only when its scheme and host are exactly the Console origin's.
func (r consoleOnlyRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL == nil || request.URL.Scheme != r.origin.Scheme || !strings.EqualFold(request.URL.Host, r.origin.Host) {
		if request.Body != nil {
			_ = request.Body.Close()
		}
		return nil, fmt.Errorf("refused a request that is not for the Console origin")
	}
	return r.next.RoundTrip(request)
}
