package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/misterkafkagod/Kafka3O-UI/internal/handler"
)

// NewRecoverPanic turns a handler panic into the generic 500 page with the request's reference, and logs the
// reference with the stack only: never the panic value or request data, which may hold user content (F73-B7).
func NewRecoverPanic(render handler.ErrorPageRenderer, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}
				if err, ok := recovered.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(recovered)
				}
				log.Error("handler panic", "request_id", RequestIDFrom(r.Context()), "stack", string(debug.Stack()))
				render.Render(w, r, http.StatusInternalServerError)
			}()
			next.ServeHTTP(w, r)
		})
	}
}
