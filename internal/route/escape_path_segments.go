package route

import (
	"net/url"
	"strings"
)

// EscapePathSegments path-escapes each slash-separated segment of name, keeping the slashes.
func EscapePathSegments(name string) string {
	segments := strings.Split(name, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}
