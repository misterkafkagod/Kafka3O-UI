package relay

import "io/fs"

// isRegularFile reports whether name is a regular file inside the build, other than index.html (which is served
// only as the client-route fallback).
func (h serveReactBuild) isRegularFile(name string) bool {
	if name == "" || name == "index.html" || !fs.ValidPath(name) {
		return false
	}
	info, err := fs.Stat(h.build, name)
	return err == nil && info.Mode().IsRegular()
}
