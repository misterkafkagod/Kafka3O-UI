package server

import "net/http"

// NewRoutes maps the console's URLs: /api to the Console relay, hashed static files of the Go pages, and every
// other path to the React build until its page is ported. No route takes a Gateway URL or token (F73-B10).
func NewRoutes(relay, react, static http.Handler) *http.ServeMux {
	routes := http.NewServeMux()
	routes.Handle("/api", relay)
	routes.Handle("/api/", relay)
	routes.Handle("GET /static/{hash}/{name...}", static)
	routes.Handle("/", react)
	return routes
}
