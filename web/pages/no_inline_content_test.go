package pages

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"golang.org/x/net/html"

	"github.com/misterkafkagod/Kafka3O-UI/internal/view"
)

// pageFixtures renders every page component with a fixture view model. A new page must be added here, so the
// strict CSP (F73-AC3) is checked for it too.
func pageFixtures() map[string]templ.Component {
	return map[string]templ.Component{
		"error page": ErrorPage(view.ErrorPage{Status: 500, Title: "Something went wrong", Message: "Something went wrong", Reference: "ref"}),
	}
}

func TestPagesHaveNoInlineScriptStyleOrHandler(t *testing.T) {
	for name, component := range pageFixtures() {
		var out bytes.Buffer
		if err := component.Render(context.Background(), &out); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		document, err := html.Parse(&out)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if problem := findInlineContent(document); problem != "" {
			t.Fatalf("%s: %s", name, problem)
		}
	}
}

// findInlineContent returns the first construct the F73-AC3 policy would block or that runs inline code.
func findInlineContent(node *html.Node) string {
	if node.Type == html.ElementNode {
		if node.Data == "style" {
			return "a <style> element"
		}
		hasSource := false
		for _, attribute := range node.Attr {
			key, value := strings.ToLower(attribute.Key), strings.ToLower(strings.TrimSpace(attribute.Val))
			switch {
			case strings.HasPrefix(key, "on"):
				return "an inline event handler " + key + " on <" + node.Data + ">"
			case key == "style":
				return "a style attribute on <" + node.Data + ">"
			case strings.HasPrefix(value, "javascript:"):
				return "a javascript: URL in " + key
			case key == "src":
				hasSource = true
			}
		}
		if node.Data == "script" && !hasSource {
			return "an inline <script>"
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if problem := findInlineContent(child); problem != "" {
			return problem
		}
	}
	return ""
}
