package handler

import (
	"io/fs"
	"net/http"
	"path"

	"github.com/misterkafkagod/Kafka3O-UI/internal/route"
)

// staticContentTypes is the fixed list of static file types the console serves; anything else is not served.
var staticContentTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".woff2": "font/woff2",
	".svg":   "image/svg+xml",
}

type getStaticFile struct {
	files      fs.FS
	staticPath func(string) string
}

// NewGetStaticFile serves GET /static/{hash}/{name...} only when hash is the file's current content hash, so every
// served file can be cached forever.
func NewGetStaticFile(files fs.FS, staticPath func(string) string) http.Handler {
	return getStaticFile{files: files, staticPath: staticPath}
}

func (h getStaticFile) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name, hash := r.PathValue("name"), r.PathValue("hash")
	contentType, known := staticContentTypes[path.Ext(name)]
	if !fs.ValidPath(name) || !known || h.staticPath(name) != "/static/"+hash+"/"+route.EscapePathSegments(name) {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(h.files, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(data)
}
