package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/misterkafkagod/Kafka3O-UI/internal/route"
)

// The cases of the front's TestFrontRelaysOnlyTheForwardedOriginAndServesTheUI, end to end through the Go server.
func TestRoutesKeepTheFrontsRelayAndUIBehavior(t *testing.T) {
	chain, seen, consoleURL := wholeConsoleServer(t)
	consoleHost := strings.TrimPrefix(consoleURL, "https://")

	response := send(chain, "POST", "/api/session/local", "localhost:5173", "http://localhost:5173", "X-Forwarded-For", "1.2.3.4", "Cookie", "a=b")
	if response.Code != 200 || seen.request.Header.Get("Origin") != consoleURL || seen.request.Host != consoleHost ||
		seen.request.Header.Get("X-Forwarded-For") != "" || seen.request.Header.Get("Cookie") != "a=b" ||
		!strings.Contains(response.Header().Get("Set-Cookie"), "__Host-kafka3o_session") {
		t.Fatalf("relay = %d", response.Code)
	}
	if response := send(chain, "GET", "/api/session", "localhost:5173", ""); response.Code != 200 || seen.request.Header.Get("Origin") != "" {
		t.Fatalf("same-origin GET without Origin = %d", response.Code)
	}
	for _, c := range []struct {
		host, origin string
		status       int
	}{
		{"127.0.0.1:5173", "", http.StatusMisdirectedRequest}, {"attacker.example", "", http.StatusMisdirectedRequest},
		{"localhost:5173", "https://attacker.example", http.StatusForbidden}, {"localhost:5173", "http://localhost:5174", http.StatusForbidden},
		{"localhost:5173", "https://kafka.example.org", http.StatusForbidden}, {"kafka.example.org", "http://localhost:5173", http.StatusForbidden},
		{"kafka.example.org", "http://kafka.example.org", http.StatusForbidden}, {"kafka.example.org:443", "", http.StatusMisdirectedRequest},
	} {
		seen.request = nil
		if response := send(chain, "POST", "/api/session/local", c.host, c.origin); response.Code != c.status || seen.request != nil {
			t.Fatalf("host=%s origin=%s status=%d relayed=%t", c.host, c.origin, response.Code, seen.request != nil)
		}
	}
	if response := send(chain, "POST", "/api/session/local", "kafka.example.org", "https://kafka.example.org"); response.Code != 200 ||
		seen.request.Header.Get("Origin") != consoleURL || seen.request.Host != consoleHost {
		t.Fatalf("public origin relay = %d", response.Code)
	}
	if response := send(chain, "GET", "/", "kafka.example.org", ""); response.Code != 200 || response.Body.String() != reactIndex {
		t.Fatalf("public origin UI = %d", response.Code)
	}
	if response := send(chain, "GET", "/api/redirect", "localhost:5173", ""); response.Code != http.StatusBadGateway {
		t.Fatalf("redirecting Console = %d", response.Code)
	}
	if response := send(chain, "GET", "/clusters/kafka-b/topics", "localhost:5173", ""); response.Code != 200 ||
		response.Body.String() != reactIndex || !strings.Contains(response.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("client route = %d %q", response.Code, response.Body.String())
	}
	if response := send(chain, "GET", "/assets/app.js", "localhost:5173", ""); response.Code != 200 || response.Body.String() != "js" {
		t.Fatalf("asset = %d", response.Code)
	}
	if response := send(chain, "POST", "/clusters", "localhost:5173", ""); response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("non-API POST = %d", response.Code)
	}
	if response := send(chain, "GET", "/../../etc/passwd", "localhost:5173", ""); strings.Contains(response.Body.String(), "root:") {
		t.Fatalf("path traversal served %d", response.Code)
	}
	if response := send(chain, "GET", route.StaticPath("app.css"), "localhost:5173", ""); response.Code != 200 ||
		response.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("Go static file = %d %v", response.Code, response.Header())
	}
}

// F73-AC10: Gateway paths reach only the Console, and no Gateway credential travels.
func TestRoutesReachNoGatewayDirectly(t *testing.T) {
	chain, seen, consoleURL := wholeConsoleServer(t)
	response := send(chain, "GET", "/api/clusters/kafka-a/gateway/api/v1/cluster", "localhost:5173", "", "Authorization", "Bearer gateway-token")
	if response.Code != 200 || seen.request == nil || seen.request.Host != strings.TrimPrefix(consoleURL, "https://") ||
		seen.request.URL.Path != "/api/clusters/kafka-a/gateway/api/v1/cluster" || seen.request.Header.Get("Authorization") != "" {
		t.Fatalf("gateway path = %d %+v", response.Code, seen.request)
	}
}
