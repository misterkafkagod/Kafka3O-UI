package relay

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func reactBuild() fstest.MapFS {
	return fstest.MapFS{
		"index.html":         {Data: []byte("<html>ui</html>")},
		"assets/app-1a2b.js": {Data: []byte("js")},
		"favicon.svg":        {Data: []byte("<svg/>")},
		"docs/readme.txt":    {Data: []byte("inner")},
	}
}

func serve(handler http.Handler, method, target string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "http://localhost:5173/", nil)
	request.URL.Path = target // keep the raw path, including any ".." a client could send
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestServeReactBuildServesAssetsFilesAndClientRoutes(t *testing.T) {
	handler := NewServeReactBuild(reactBuild())
	cases := []struct {
		path, body, cache string
	}{
		{"/assets/app-1a2b.js", "js", "public, max-age=31536000, immutable"},
		{"/favicon.svg", "<svg/>", "no-cache"},
		{"/", "<html>ui</html>", "no-cache"},
		{"/clusters/kafka-a/topics/orders/messages", "<html>ui</html>", "no-cache"},
		{"/docs", "<html>ui</html>", "no-cache"}, // a directory: index.html, never a listing
		{"/docs/", "<html>ui</html>", "no-cache"},
	}
	for _, c := range cases {
		response := serve(handler, http.MethodGet, c.path)
		if response.Code != 200 || response.Body.String() != c.body || response.Header().Get("Cache-Control") != c.cache {
			t.Fatalf("%s = %d %q cache %q", c.path, response.Code, response.Body.String(), response.Header().Get("Cache-Control"))
		}
	}
}

func TestServeReactBuildRefusesWritesMissingAssetsAndTraversal(t *testing.T) {
	handler := NewServeReactBuild(reactBuild())
	if response := serve(handler, http.MethodPost, "/clusters"); response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST = %d", response.Code)
	}
	if response := serve(handler, http.MethodGet, "/assets/missing.js"); response.Code != http.StatusNotFound {
		t.Fatalf("missing asset = %d", response.Code)
	}
	for _, path := range []string{"/../../etc/passwd", "/..%2f..%2fetc/passwd", "/%2e%2e/%2e%2e/etc/passwd", "/docs/../../secret"} {
		response := serve(handler, http.MethodGet, path)
		if strings.Contains(response.Body.String(), "root:") || (response.Code == 200 && response.Body.String() != "<html>ui</html>") {
			t.Fatalf("%s served %d %q", path, response.Code, response.Body.String())
		}
	}
	if response := serve(handler, http.MethodHead, "/assets/app-1a2b.js"); response.Code != 200 {
		t.Fatalf("HEAD = %d", response.Code)
	}
}
