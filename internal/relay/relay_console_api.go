// Package relay serves what the Go pages have not replaced yet: the React build and its /api calls to the Console.
// It is removed with the React build in M32.
package relay

import (
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
)

// clientRoutingHeaders are dropped so the Console never sees client-chosen forwarding or credential headers.
// Authorization is dropped too: the Console authenticates browsers by cookie, and no Gateway token may travel.
var clientRoutingHeaders = []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-Ip", "Authorization"}

// consoleUnavailable is the problem body for a Console that failed, could not be verified, or tried to redirect.
const consoleUnavailable = `{"title":"The Console is unavailable","status":502,"code":"console_unavailable"}` + "\n"

// NewConsoleAPIRelay relays /api requests to the Console origin over transport, as the front did: the browser's
// Origin (already checked) becomes the Console's own, cookies and Set-Cookie pass unchanged, and a Console
// redirect is refused.
func NewConsoleAPIRelay(origin *url.URL, transport http.RoundTripper) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(origin)
			r.Out.Host = origin.Host
			if r.In.Header.Get("Origin") != "" {
				r.Out.Header.Set("Origin", origin.Scheme+"://"+origin.Host)
			}
			for _, header := range clientRoutingHeaders {
				r.Out.Header.Del(header)
			}
		},
		Transport: transport,
		ModifyResponse: func(response *http.Response) error {
			if response.StatusCode >= 300 && response.StatusCode < 400 {
				return errors.New("the Console must not redirect")
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(consoleUnavailable))
		},
	}
}
