package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLogWritesOneLineWithoutRequestData(t *testing.T) {
	var logs bytes.Buffer
	mux := http.NewServeMux()
	mux.HandleFunc("GET /clusters/{id}/topics", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	handler := NewRequestID()(NewRequestLog(slog.New(slog.NewJSONHandler(&logs, nil)))(NewRecordRoute()(mux)))

	request := httptest.NewRequest(http.MethodGet, "/clusters/kafka-a/topics?search=query-secret", strings.NewReader("body-secret"))
	request.Header.Set("Cookie", "__Host-kafka3o_session=cookie-secret")
	request.Header.Set("Authorization", "Bearer header-secret")
	handler.ServeHTTP(httptest.NewRecorder(), request)

	line := logs.String()
	if strings.Count(line, "\n") != 1 || !strings.Contains(line, `"route":"GET /clusters/{id}/topics"`) ||
		!strings.Contains(line, `"status":418`) || !strings.Contains(line, `"method":"GET"`) || !strings.Contains(line, `"request_id":"`) {
		t.Fatalf("log = %s", line)
	}
	for _, secret := range []string{"query-secret", "body-secret", "cookie-secret", "header-secret", "kafka-a"} {
		if strings.Contains(line, secret) {
			t.Fatalf("log contains %q: %s", secret, line)
		}
	}
}
