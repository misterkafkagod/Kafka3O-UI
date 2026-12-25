package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/misterkafkagod/Kafka3O-UI/internal/handler"
	"github.com/misterkafkagod/Kafka3O-UI/internal/middleware"
	"github.com/misterkafkagod/Kafka3O-UI/internal/present"
	"github.com/misterkafkagod/Kafka3O-UI/web/pages"
)

func chainForTest(routes http.Handler) (http.Handler, *bytes.Buffer) {
	var logs bytes.Buffer
	return NewHandler(routes, HandlerDeps{
		Log:       slog.New(slog.NewJSONHandler(&logs, nil)),
		ErrorPage: handler.NewRenderErrorPage(middleware.RequestIDFrom, present.PresentErrorPage, pages.ErrorPage),
		Origins:   map[string]string{"localhost:5173": "http://localhost:5173"},
	}), &logs
}

// The order is proved by behavior: a panic deep inside still gets the security headers, a request ID on the page
// and in the log, and one request log line with its 500.
func TestHandlerOrderCoversPanicsWithHeadersReferenceAndLog(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) { panic("boom") })
	chain, logs := chainForTest(mux)
	request := httptest.NewRequest(http.MethodGet, "http://localhost:5173/boom", nil)
	recorder := httptest.NewRecorder()
	chain.ServeHTTP(recorder, request)

	body := recorder.Body.String()
	start := strings.Index(body, "(reference <code>")
	if recorder.Code != 500 || start < 0 || recorder.Header().Get("Content-Security-Policy") == "" || recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("panic response = %d %v %s", recorder.Code, recorder.Header(), body)
	}
	reference := body[start+len("(reference <code>") : start+len("(reference <code>")+32]
	if strings.Count(logs.String(), reference) != 2 || !strings.Contains(logs.String(), `"status":500`) || !strings.Contains(logs.String(), `"route":"GET /boom"`) {
		t.Fatalf("logs = %s (reference %s)", logs.String(), reference)
	}
}

func TestHandlerOrderAppliesHeadersBeforeHostAndOriginRefusals(t *testing.T) {
	chain, logs := chainForTest(http.NotFoundHandler())
	unknownHost := httptest.NewRequest(http.MethodGet, "http://evil.example/", nil)
	recorder := httptest.NewRecorder()
	chain.ServeHTTP(recorder, unknownHost)
	if recorder.Code != http.StatusMisdirectedRequest || recorder.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("unknown host = %d %v", recorder.Code, recorder.Header())
	}
	crossSite := httptest.NewRequest(http.MethodPost, "http://localhost:5173/api/session/logout", nil)
	crossSite.Header.Set("Sec-Fetch-Site", "cross-site")
	recorder = httptest.NewRecorder()
	chain.ServeHTTP(recorder, crossSite)
	if recorder.Code != http.StatusForbidden || recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("cross-site POST = %d %v", recorder.Code, recorder.Header())
	}
	if strings.Count(logs.String(), `"msg":"request"`) != 2 {
		t.Fatalf("refused requests were not logged: %s", logs.String())
	}
}
