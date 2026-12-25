package route

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestHashStaticFilesChangesWithTheContent(t *testing.T) {
	first := HashStaticFiles(fstest.MapFS{"app.css": {Data: []byte("a")}, "fonts/x.woff2": {Data: []byte("f")}})
	second := HashStaticFiles(fstest.MapFS{"app.css": {Data: []byte("b")}})
	if len(first["app.css"]) != 16 || first["app.css"] == second["app.css"] || first["fonts/x.woff2"] == "" {
		t.Fatalf("hashes = %v and %v", first, second)
	}
}

func TestStaticPathPointsAtTheEmbeddedFile(t *testing.T) {
	path := StaticPath("app.css")
	if !strings.HasPrefix(path, "/static/") || !strings.HasSuffix(path, "/app.css") || strings.Contains(path, "unknown") {
		t.Fatalf("StaticPath(app.css) = %q", path)
	}
	if StaticPath("missing.css") != "/static/unknown/missing.css" {
		t.Fatalf("a missing file got %q", StaticPath("missing.css"))
	}
}

func TestEscapePathSegmentsKeepsSlashes(t *testing.T) {
	if got := EscapePathSegments("fonts/a b.woff2"); got != "fonts/a%20b.woff2" {
		t.Fatalf("got %q", got)
	}
}
