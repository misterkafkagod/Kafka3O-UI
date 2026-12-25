// Package handler holds the HTTP handlers: each reads its request and calls one use case or renderer.
package handler

import (
	"context"
	"net/http"

	"github.com/a-h/templ"

	"github.com/misterkafkagod/Kafka3O-UI/internal/view"
)

// ErrorPageRenderer writes the generic error page for a status.
type ErrorPageRenderer interface {
	Render(w http.ResponseWriter, r *http.Request, status int)
}

type renderErrorPage struct {
	requestID func(context.Context) string
	present   func(status int, requestID string) view.ErrorPage
	page      func(view.ErrorPage) templ.Component
}

// NewRenderErrorPage returns a renderer that presents status with the request's reference and renders page.
func NewRenderErrorPage(requestID func(context.Context) string, present func(int, string) view.ErrorPage,
	page func(view.ErrorPage) templ.Component) ErrorPageRenderer {
	return renderErrorPage{requestID: requestID, present: present, page: page}
}

// Render writes the status and the page; a failure while writing can only be dropped, the status is already sent.
func (h renderErrorPage) Render(w http.ResponseWriter, r *http.Request, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = h.page(h.present(status, h.requestID(r.Context()))).Render(r.Context(), w)
}
