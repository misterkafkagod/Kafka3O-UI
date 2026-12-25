// Package web holds the console's templ components and its embedded static files.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var static embed.FS

// StaticFiles returns the embedded static files, rooted at the static directory.
func StaticFiles() fs.FS {
	files, err := fs.Sub(static, "static")
	if err != nil {
		panic(err) // the embedded tree always has the static directory
	}
	return files
}
