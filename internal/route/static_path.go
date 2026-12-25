// Package route builds every link the console renders, from validated values only.
package route

import (
	"sync"

	"github.com/misterkafkagod/Kafka3O-UI/web"
)

var (
	staticHashes     map[string]string
	staticHashesOnce sync.Once
)

// StaticPath returns /static/<hash>/<name> for an embedded static file; the hash is the start of the file's SHA-256,
// so a changed file gets a new path and the old one can be cached forever. An unknown name gets a path that 404s.
func StaticPath(name string) string {
	staticHashesOnce.Do(func() { staticHashes = HashStaticFiles(web.StaticFiles()) })
	hash, ok := staticHashes[name]
	if !ok {
		hash = "unknown"
	}
	return "/static/" + hash + "/" + EscapePathSegments(name)
}
