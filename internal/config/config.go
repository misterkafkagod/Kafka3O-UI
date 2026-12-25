// Package config holds the Go console's validated settings. Settings carry file paths only, never secrets or key
// material (F73-B8).
package config

import "net/url"

// Listener is one address the console serves. Plain HTTP when CertFile and KeyFile are empty; then the address
// must be a loopback one (see ValidateListen).
type Listener struct {
	Address  string
	CertFile string
	KeyFile  string
}

// Config is the whole validated configuration of the console server.
type Config struct {
	Listeners     []Listener
	ConsoleOrigin *url.URL
	ConsoleCAFile string
	// PublicOrigins maps each accepted Host header to the one browser Origin allowed with it.
	PublicOrigins map[string]string
	// ReactDir is the React build served for pages not yet ported (removed in M32).
	ReactDir string
}
