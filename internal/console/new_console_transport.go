package console

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	dialTimeout           = 5 * time.Second
	responseHeaderTimeout = 20 * time.Second
	maxIdleConnsPerHost   = 16
)

// NewConsoleTransport returns the console server's only outbound transport: verified TLS 1.2+ to origin with
// roots as the only trust anchor, no environment proxy, and a guard that refuses every other destination.
func NewConsoleTransport(origin *url.URL, roots *x509.CertPool) http.RoundTripper {
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           (&net.Dialer{Timeout: dialTimeout}).DialContext,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots, ServerName: origin.Hostname()},
		TLSHandshakeTimeout:   dialTimeout,
		ResponseHeaderTimeout: responseHeaderTimeout,
		MaxIdleConnsPerHost:   maxIdleConnsPerHost,
		ForceAttemptHTTP2:     true,
	}
	return newConsoleOnlyRoundTripper(origin, transport)
}
