package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func staticRequest(hash, name string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/static/"+hash+"/"+name, nil)
	request.SetPathValue("hash", hash)
	request.SetPathValue("name", name)
	return request
}

func TestGetStaticFileServesOnlyTheCurrentHash(t *testing.T) {
	files := fstest.MapFS{"app.css": {Data: []byte("body{}")}, "notes.txt": {Data: []byte("x")}}
	handler := NewGetStaticFile(files, func(name string) string { return "/static/abc123/" + name })

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, staticRequest("abc123", "app.css"))
	if recorder.Code != 200 || recorder.Body.String() != "body{}" || recorder.Header().Get("Content-Type") != "text/css; charset=utf-8" ||
		recorder.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("current hash = %d %q %v", recorder.Code, recorder.Body.String(), recorder.Header())
	}

	for _, request := range []*http.Request{
		staticRequest("old999", "app.css"),        // stale hash
		staticRequest("abc123", "missing.css"),    // unknown file
		staticRequest("abc123", "notes.txt"),      // type not in the fixed list
		staticRequest("abc123", "../app.css"),     // traversal
		staticRequest("abc123", "/etc/app.css"),   // absolute
		staticRequest("abc123", "a/%2e%2e/b.css"), // encoded traversal is still not a valid file
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("%s = %d", request.URL.Path, recorder.Code)
		}
	}
}
