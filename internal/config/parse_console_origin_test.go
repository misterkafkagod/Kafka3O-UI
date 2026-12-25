package config

import "testing"

func TestParseConsoleOriginAcceptsOnlyAnHTTPSOrigin(t *testing.T) {
	for _, good := range []string{"https://127.0.0.1:8443", "https://console.internal"} {
		if origin, err := ParseConsoleOrigin(good); err != nil || origin.String() != good {
			t.Fatalf("%q = %v, %v", good, origin, err)
		}
	}
	for _, bad := range []string{
		"", "http://127.0.0.1:8443", "https://127.0.0.1:8443/", "https://127.0.0.1:8443/api", "https://127.0.0.1:8443?x",
		"https://127.0.0.1:8443#x", "https://user:pass@127.0.0.1:8443", "https://", "127.0.0.1:8443", "https:opaque",
	} {
		if _, err := ParseConsoleOrigin(bad); err == nil {
			t.Fatalf("%q was accepted", bad)
		}
	}
}
