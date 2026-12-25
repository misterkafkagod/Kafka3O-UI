package server

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/misterkafkagod/Kafka3O-UI/internal/config"
	"github.com/misterkafkagod/Kafka3O-UI/internal/console"
	"github.com/misterkafkagod/Kafka3O-UI/internal/handler"
	"github.com/misterkafkagod/Kafka3O-UI/internal/middleware"
	"github.com/misterkafkagod/Kafka3O-UI/internal/present"
	"github.com/misterkafkagod/Kafka3O-UI/internal/relay"
	"github.com/misterkafkagod/Kafka3O-UI/internal/route"
	"github.com/misterkafkagod/Kafka3O-UI/web"
	"github.com/misterkafkagod/Kafka3O-UI/web/pages"
)

const reactIndex = "<html>ui</html>"

// consoleSeen records the last request the fake Console received; nil means none arrived.
type consoleSeen struct{ request *http.Request }

// wholeConsoleServer builds the real route table and middleware chain against a fake TLS Console and a fake React
// build, configured with the public origin https://kafka.example.org beside the port-forward origin.
func wholeConsoleServer(t *testing.T) (http.Handler, *consoleSeen, string) {
	t.Helper()
	seen := &consoleSeen{}
	fake := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.request = r.Clone(r.Context())
		if r.URL.Path == "/api/redirect" {
			http.Redirect(w, r, "https://elsewhere.example/", http.StatusFound)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "__Host-kafka3o_session", Value: "s", Secure: true, HttpOnly: true, Path: "/"})
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(fake.Close)
	origin, _ := url.Parse(fake.URL)
	roots := fake.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	origins, err := config.ParsePublicOrigins(" https://kafka.example.org ,")
	if err != nil {
		t.Fatal(err)
	}
	build := fstest.MapFS{"index.html": {Data: []byte(reactIndex)}, "assets/app.js": {Data: []byte("js")}}
	routes := NewRoutes(
		relay.NewConsoleAPIRelay(origin, console.NewConsoleTransport(origin, roots)),
		relay.NewServeReactBuild(build),
		handler.NewGetStaticFile(web.StaticFiles(), route.StaticPath),
	)
	chain := NewHandler(routes, HandlerDeps{
		Log:       slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)),
		ErrorPage: handler.NewRenderErrorPage(middleware.RequestIDFrom, present.PresentErrorPage, pages.ErrorPage),
		Origins:   origins,
	})
	return chain, seen, fake.URL
}

// send makes one request through the chain with the given Host and optional Origin and header pairs.
func send(chain http.Handler, method, path, host, origin string, headers ...string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(`{"x":1}`))
	request.Host = host
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	recorder := httptest.NewRecorder()
	chain.ServeHTTP(recorder, request)
	return recorder
}
