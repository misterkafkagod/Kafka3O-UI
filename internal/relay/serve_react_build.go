package relay

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

type serveReactBuild struct {
	build fs.FS
}

// NewServeReactBuild serves the React build for pages not yet ported, as the front did: GET and HEAD only, hashed
// /assets/ files cached forever, other files and index.html revalidated, and index.html for every client route so
// direct links and message links work. Only regular files inside build are ever served; directories are not listed.
func NewServeReactBuild(build fs.FS) http.Handler {
	return serveReactBuild{build: build}
}

func (h serveReactBuild) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if h.isRegularFile(name) {
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeFileFS(w, r, h.build, name)
		return
	}
	if strings.HasPrefix(name, "assets/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, h.build, "index.html")
}
