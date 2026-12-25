//go:build browser

package browser

import (
	"crypto/subtle"
	"fmt"
	"html"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/misterkafkagod/Kafka3O-UI/internal/handler"
	"github.com/misterkafkagod/Kafka3O-UI/internal/middleware"
	"github.com/misterkafkagod/Kafka3O-UI/internal/present"
	"github.com/misterkafkagod/Kafka3O-UI/internal/route"
	"github.com/misterkafkagod/Kafka3O-UI/internal/server"
	"github.com/misterkafkagod/Kafka3O-UI/web"
	"github.com/misterkafkagod/Kafka3O-UI/web/pages"
)

// strictHtmxConfig is the <meta name="htmx-config"> value from TECH-SPEC "Go console".
const strictHtmxConfig = `{"allowEval":false,"allowScriptTags":false,"includeIndicatorStyles":false,` +
	`"selfRequestsOnly":true,"historyCacheSize":0}`

// probeCSRF stands in for the Console's CSRF value; the probe sets it as the real cookie name.
const probeCSRF = "probe-csrf-value-0123456789abcdef"

// probeServer is a test-only page with one element per htmx feature the console uses, served through the real
// middleware chain (so the F73-AC3 CSP and headers are the production ones) and the real hashed static route.
type probeServer struct {
	URL       string
	polls     atomic.Int32
	htmxGets  atomic.Int32
	goodPosts atomic.Int32
	badPosts  atomic.Int32
	crossHits atomic.Int32
}

// newProbeServer serves the probe with the given htmx config; an empty config leaves htmx on its defaults.
func newProbeServer(t *testing.T, htmxConfig string) *probeServer {
	t.Helper()
	probe := &probeServer{}

	cross := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probe.crossHits.Add(1)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		fmt.Fprint(w, "<p>cross-origin content</p>")
	}))
	t.Cleanup(cross.Close)

	site := httptest.NewUnstartedServer(nil)
	host := fmt.Sprintf("localhost:%d", site.Listener.Addr().(*net.TCPAddr).Port)
	probe.URL = "http://" + host

	routes := http.NewServeMux()
	routes.Handle("GET /static/{hash}/{name...}", handler.NewGetStaticFile(web.StaticFiles(), route.StaticPath))
	routes.HandleFunc("GET /probe", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "__Host-kafka3o_csrf", Value: probeCSRF, Path: "/", Secure: true,
			SameSite: http.SameSiteStrictMode})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, probePage(htmxConfig, cross.URL))
	})
	routes.HandleFunc("GET /fragment/poll", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "poll %d", probe.polls.Add(1))
	})
	routes.HandleFunc("GET /fragment/get", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("HX-Request") == "true" {
			probe.htmxGets.Add(1)
		}
		fmt.Fprint(w, "<p>got it</p>")
	})
	routes.HandleFunc("POST /fragment/post", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("__Host-kafka3o_csrf")
		field := r.PostFormValue("csrf")
		if err != nil || r.Header.Get("HX-Request") != "true" ||
			subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(field)) != 1 {
			probe.badPosts.Add(1)
			http.Error(w, "csrf mismatch", http.StatusForbidden)
			return
		}
		probe.goodPosts.Add(1)
		fmt.Fprint(w, "<p>posted</p>")
	})
	routes.HandleFunc("GET /fragment/script", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<p>fragment with script</p><script>document.body.dataset.ran = "yes"</script>`)
	})

	site.Config.Handler = server.NewHandler(routes, server.HandlerDeps{
		Log:       slog.New(slog.DiscardHandler),
		ErrorPage: handler.NewRenderErrorPage(middleware.RequestIDFrom, present.PresentErrorPage, pages.ErrorPage),
		Origins:   map[string]string{host: probe.URL},
	})
	site.Start()
	t.Cleanup(site.Close)
	return probe
}

// probePage is the probe document: no inline script, style or handler, so any CSP report comes from htmx itself.
func probePage(htmxConfig, crossOrigin string) string {
	meta := ""
	if htmxConfig != "" {
		meta = `<meta name="htmx-config" content="` + html.EscapeString(htmxConfig) + `">`
	}
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>htmx probe</title>` + meta +
		`<script src="` + route.StaticPath("htmx.min.js") + `"></script></head><body><h1>htmx probe</h1>` +
		`<div id="poll" hx-get="/fragment/poll" hx-trigger="every 15s">waiting</div>` +
		`<button id="get" hx-get="/fragment/get" hx-target="#get-result">get</button><div id="get-result"></div>` +
		`<form id="post" method="post" action="/fragment/post" hx-post="/fragment/post" hx-target="#post-result">` +
		`<input type="hidden" name="csrf" value="` + probeCSRF + `"><button id="post-submit">post</button></form>` +
		`<div id="post-result"></div>` +
		`<button id="script" hx-get="/fragment/script" hx-target="#script-result">script</button>` +
		`<div id="script-result"></div>` +
		`<button id="on" hx-on:click="document.body.dataset.evaluated = 'yes'">hx-on</button>` +
		`<button id="cross" hx-get="` + html.EscapeString(crossOrigin) + `/x" hx-target="#cross-result">cross</button>` +
		`<div id="cross-result"></div>` +
		`<button id="push" hx-get="/fragment/get" hx-target="#push-result" hx-push-url="/probe?pushed=1">push</button>` +
		`<div id="push-result"></div></body></html>`
}
