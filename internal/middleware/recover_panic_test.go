package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeErrorPage struct{ reference string }

func (f *fakeErrorPage) Render(w http.ResponseWriter, r *http.Request, status int) {
	f.reference = RequestIDFrom(r.Context())
	w.WriteHeader(status)
	_, _ = w.Write([]byte("Something went wrong (reference " + f.reference + ")"))
}

func TestRecoverPanicShowsTheReferenceAndLogsNoRequestData(t *testing.T) {
	var logs bytes.Buffer
	page := &fakeErrorPage{}
	handler := NewRequestID()(NewRecoverPanic(page, slog.New(slog.NewJSONHandler(&logs, nil)))(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("value-secret") })))
	request := httptest.NewRequest(http.MethodPost, "/x?q=query-secret", strings.NewReader("body-secret"))
	request.Header.Set("Cookie", "s=cookie-secret")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != 500 || page.reference == "" || !strings.Contains(recorder.Body.String(), "reference "+page.reference) {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(logs.String(), page.reference) {
		t.Fatalf("log has no reference: %s", logs.String())
	}
	for _, secret := range []string{"value-secret", "query-secret", "body-secret", "cookie-secret"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatalf("log contains %q", secret)
		}
	}
}

func TestRecoverPanicLetsAbortHandlerThrough(t *testing.T) {
	handler := NewRecoverPanic(&fakeErrorPage{}, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)))(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Fatal("ErrAbortHandler was swallowed")
		}
	}()
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}
