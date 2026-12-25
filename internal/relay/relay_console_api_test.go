package relay

import (
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/misterkafkagod/Kafka3O-UI/internal/console"
)

type seenRequest struct {
	method, path, query, host, origin, cookie, body string
	header                                          http.Header
}

func fakeConsole(t *testing.T) (*httptest.Server, *seenRequest) {
	t.Helper()
	seen := &seenRequest{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*seen = seenRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, host: r.Host,
			origin: r.Header.Get("Origin"), cookie: r.Header.Get("Cookie"), body: string(body), header: r.Header.Clone()}
		if r.URL.Path == "/api/redirect" {
			http.Redirect(w, r, "https://elsewhere.example/", http.StatusFound)
			return
		}
		w.Header().Add("Set-Cookie", "__Host-kafka3o_session=s; Path=/; Secure; HttpOnly; SameSite=Strict")
		w.Header().Add("Set-Cookie", "__Host-kafka3o_csrf=c; Path=/; Secure; SameSite=Strict")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(server.Close)
	return server, seen
}

func relayTo(server *httptest.Server, roots *x509.CertPool) http.Handler {
	origin, _ := url.Parse(server.URL)
	return NewConsoleAPIRelay(origin, console.NewConsoleTransport(origin, roots))
}

func trustedRoots(server *httptest.Server) *x509.CertPool {
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	return roots
}

func TestRelayRewritesOriginDropsRoutingHeadersAndKeepsCookies(t *testing.T) {
	server, seen := fakeConsole(t)
	relay := relayTo(server, trustedRoots(server))
	request := httptest.NewRequest(http.MethodPost, "http://localhost:5173/api/session/local?a=1&b=%20x", strings.NewReader(`{"x":1}`))
	request.Host = "localhost:5173"
	request.Header.Set("Origin", "http://localhost:5173")
	request.Header.Set("Cookie", "a=b")
	for _, name := range clientRoutingHeaders {
		request.Header.Set(name, "client-value")
	}
	recorder := httptest.NewRecorder()
	relay.ServeHTTP(recorder, request)

	if recorder.Code != 200 || seen.origin != server.URL || seen.host != strings.TrimPrefix(server.URL, "https://") ||
		seen.cookie != "a=b" || seen.body != `{"x":1}` || seen.query != "a=1&b=%20x" || seen.path != "/api/session/local" {
		t.Fatalf("relayed %+v, response %d", seen, recorder.Code)
	}
	for _, name := range clientRoutingHeaders {
		if seen.header.Get(name) != "" {
			t.Fatalf("%s reached the Console", name)
		}
	}
	cookies := recorder.Header().Values("Set-Cookie")
	if len(cookies) != 2 || cookies[0] != "__Host-kafka3o_session=s; Path=/; Secure; HttpOnly; SameSite=Strict" ||
		cookies[1] != "__Host-kafka3o_csrf=c; Path=/; Secure; SameSite=Strict" {
		t.Fatalf("Set-Cookie = %q", cookies)
	}
}

func TestRelayLeavesOriginAbsentOnSameOriginGets(t *testing.T) {
	server, seen := fakeConsole(t)
	request := httptest.NewRequest(http.MethodGet, "http://localhost:5173/api/session", nil)
	recorder := httptest.NewRecorder()
	relayTo(server, trustedRoots(server)).ServeHTTP(recorder, request)
	if recorder.Code != 200 || seen.origin != "" {
		t.Fatalf("GET = %d origin %q", recorder.Code, seen.origin)
	}
}

func TestRelayRefusesConsoleRedirectsAndUnverifiedConsoles(t *testing.T) {
	server, _ := fakeConsole(t)
	cases := map[string]http.Handler{
		"/api/redirect": relayTo(server, trustedRoots(server)),
		"/api/session":  relayTo(server, x509.NewCertPool()), // nothing trusted
	}
	for path, relay := range cases {
		recorder := httptest.NewRecorder()
		relay.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://localhost:5173"+path, nil))
		if recorder.Code != http.StatusBadGateway || recorder.Header().Get("Content-Type") != "application/problem+json" ||
			!strings.Contains(recorder.Body.String(), `"code":"console_unavailable"`) {
			t.Fatalf("%s = %d %q", path, recorder.Code, recorder.Body.String())
		}
	}
}

func TestRelayAnswers502WhenTheConsoleIsDown(t *testing.T) {
	server, _ := fakeConsole(t)
	relay := relayTo(server, trustedRoots(server))
	server.Close()
	recorder := httptest.NewRecorder()
	relay.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://localhost:5173/api/clusters", nil))
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("Console down = %d", recorder.Code)
	}
}
