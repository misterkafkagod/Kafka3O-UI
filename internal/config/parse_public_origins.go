package config

import (
	"fmt"
	"net/url"
	"strings"
)

// The port-forward origin is always accepted beside any configured public origin.
const (
	forwardedHost   = "localhost:5173"
	forwardedOrigin = "http://localhost:5173"
)

// ParsePublicOrigins maps each Host header the console accepts to the one browser Origin allowed with it. value
// adds comma-separated HTTPS origins (lowercase, no path, no default port) served on a real host name.
func ParsePublicOrigins(value string) (map[string]string, error) {
	origins := map[string]string{forwardedHost: forwardedOrigin}
	for position, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		parsed, err := url.Parse(item)
		if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Opaque != "" ||
			parsed.Path != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" ||
			parsed.Port() == "443" || strings.ToLower(parsed.Host) != parsed.Host {
			return nil, fmt.Errorf("public origin %d must be a lowercase https://host[:port] with no path and no :443", position+1)
		}
		origins[parsed.Host] = "https://" + parsed.Host
	}
	return origins, nil
}
