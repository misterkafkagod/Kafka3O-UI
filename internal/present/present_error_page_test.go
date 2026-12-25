package present

import (
	"net/http"
	"testing"
)

func TestPresentErrorPageUsesFixedTextsAndTheReference(t *testing.T) {
	cases := map[int]string{
		http.StatusInternalServerError: "Something went wrong",
		http.StatusNotFound:            "Page not found",
		http.StatusBadGateway:          "The Console is unavailable",
		http.StatusTeapot:              "Something went wrong",
	}
	for status, title := range cases {
		page := PresentErrorPage(status, "ref-123")
		if page.Status != status || page.Title != title || page.Reference != "ref-123" || page.Message == "" {
			t.Fatalf("%d = %+v", status, page)
		}
	}
}
