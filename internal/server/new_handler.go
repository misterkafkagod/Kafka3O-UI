package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/misterkafkagod/Kafka3O-UI/internal/handler"
	"github.com/misterkafkagod/Kafka3O-UI/internal/middleware"
)

// requestTimeout is above the browser→Console budget of 8 s (TECH-SPEC trust flow).
const requestTimeout = 10 * time.Second

// HandlerDeps are what the middleware chain needs.
type HandlerDeps struct {
	Log       *slog.Logger
	ErrorPage handler.ErrorPageRenderer
	// Origins maps each accepted Host to its one allowed browser Origin.
	Origins map[string]string
}

// NewHandler wraps routes in the fixed order of TECH-SPEC "Decorator (middleware)", outermost first. The request ID
// comes first so every log line and error page can show it, and panics are recovered inside the request log so a
// panicked request is still logged with its 500.
func NewHandler(routes http.Handler, deps HandlerDeps) http.Handler {
	chain := []func(http.Handler) http.Handler{
		middleware.NewRequestID(),
		middleware.NewRequestLog(deps.Log),
		middleware.NewRecoverPanic(deps.ErrorPage, deps.Log),
		middleware.NewSecurityHeaders(),
		middleware.NewRequireKnownHost(deps.Origins),
		middleware.NewCrossOrigin(),
		middleware.NewRequestTimeout(requestTimeout),
		middleware.NewRecordRoute(),
	}
	wrapped := routes
	for i := len(chain) - 1; i >= 0; i-- {
		wrapped = chain[i](wrapped)
	}
	return wrapped
}
