package pages

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/misterkafkagod/Kafka3O-UI/internal/route"
	"github.com/misterkafkagod/Kafka3O-UI/internal/view"
)

func TestErrorPageShowsTheReferenceAndTheStylesheet(t *testing.T) {
	var out bytes.Buffer
	if err := ErrorPage(view.ErrorPage{Status: 500, Title: "Something went wrong", Message: "Something went wrong", Reference: "ref-42"}).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Something went wrong (reference <code>ref-42</code>)") {
		t.Fatalf("page = %s", out.String())
	}
	document, err := html.Parse(strings.NewReader(out.String()))
	if err != nil {
		t.Fatal(err)
	}
	if !hasStylesheet(document, route.StaticPath("app.css")) {
		t.Fatalf("the page does not link %s", route.StaticPath("app.css"))
	}
}

func hasStylesheet(node *html.Node, href string) bool {
	if node.Type == html.ElementNode && node.Data == "link" {
		rel, link := "", ""
		for _, attribute := range node.Attr {
			switch attribute.Key {
			case "rel":
				rel = attribute.Val
			case "href":
				link = attribute.Val
			}
		}
		if rel == "stylesheet" && link == href {
			return true
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if hasStylesheet(child, href) {
			return true
		}
	}
	return false
}
