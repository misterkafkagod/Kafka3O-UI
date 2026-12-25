package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/misterkafkagod/Kafka3O-UI/internal/view"
)

func TestRenderErrorPageWritesStatusAndPresentedPage(t *testing.T) {
	var presented view.ErrorPage
	renderer := NewRenderErrorPage(
		func(context.Context) string { return "ref-9" },
		func(status int, reference string) view.ErrorPage {
			return view.ErrorPage{Status: status, Title: "T", Reference: reference}
		},
		func(page view.ErrorPage) templ.Component {
			presented = page
			return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
				_, err := io.WriteString(w, "page "+page.Reference)
				return err
			})
		},
	)
	recorder := httptest.NewRecorder()
	renderer.Render(recorder, httptest.NewRequest(http.MethodGet, "/x", nil), http.StatusInternalServerError)
	if recorder.Code != 500 || recorder.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
		!strings.Contains(recorder.Body.String(), "page ref-9") || presented.Status != 500 {
		t.Fatalf("response = %d %q %q, presented %+v", recorder.Code, recorder.Header(), recorder.Body.String(), presented)
	}
}
