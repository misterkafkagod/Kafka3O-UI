package config

import (
	"errors"
	"net/url"
)

// ParseConsoleOrigin accepts only an HTTPS origin (scheme and host, nothing else): the one place the console
// server sends requests (F73-B8, F73-B10).
func ParseConsoleOrigin(value string) (*url.URL, error) {
	origin, err := url.Parse(value)
	if err != nil || origin.Scheme != "https" || origin.Host == "" || origin.Hostname() == "" || origin.User != nil ||
		origin.Opaque != "" || origin.Path != "" || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" {
		return nil, errors.New("the Console origin must be https://host[:port] with nothing after it")
	}
	return origin, nil
}
