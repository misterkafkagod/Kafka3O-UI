//go:build browser

package browser

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// cspListener runs before any page script and is not subject to the page's CSP (it is added through DevTools), so
// it records every violation, including those during load.
const cspListener = `window.__cspViolations = [];
document.addEventListener("securitypolicyviolation", function (e) {
  window.__cspViolations.push(e.violatedDirective + " blocked " + (e.blockedURI || "inline"));
});`

// browserTab is one headless Chrome (or, on Windows without Chrome, Edge) tab that records CSP violations two
// ways: the page's securitypolicyviolation events and the browser log's Content Security Policy entries.
type browserTab struct {
	ctx     context.Context
	mu      sync.Mutex
	console []string
}

func newBrowserTab(t *testing.T) *browserTab {
	t.Helper()
	// The default pipe transport: the browser opens no debugging port another local process could reach.
	allocator, stopAllocator := chromedp.NewExecAllocator(context.Background(),
		append(chromedp.DefaultExecAllocatorOptions[:], chromedp.Flag("headless", "new"))...)
	t.Cleanup(stopAllocator)
	ctx, stopTab := chromedp.NewContext(allocator)
	t.Cleanup(stopTab)
	ctx, stopTimeout := context.WithTimeout(ctx, 90*time.Second)
	t.Cleanup(stopTimeout)

	tab := &browserTab{ctx: ctx}
	if _, err := chromedp.Call(ctx, page.AddScriptToEvaluateOnNewDocument,
		page.AddScriptToEvaluateOnNewDocumentParams{Source: cspListener}); err != nil {
		t.Fatalf("start the browser: %v", err)
	}
	messages := chromedp.Console(ctx)
	go func() {
		for m, err := range messages {
			if err != nil {
				return
			}
			if strings.Contains(m.Text, "Content Security Policy") {
				tab.mu.Lock()
				tab.console = append(tab.console, m.Text)
				tab.mu.Unlock()
			}
		}
	}()
	return tab
}

// do runs the steps and fails the test on the first error.
func (b *browserTab) do(t *testing.T, steps ...chromedp.Action[chromedp.Void]) {
	t.Helper()
	if err := chromedp.Do(b.ctx, steps...); err != nil {
		t.Fatalf("browser: %v", err)
	}
}

// eval returns the value of a JavaScript expression in the page.
func eval[T any](t *testing.T, b *browserTab, expression string) T {
	t.Helper()
	value, err := chromedp.Run(b.ctx, chromedp.Evaluate[T](expression))
	if err != nil {
		t.Fatalf("evaluate %s: %v", expression, err)
	}
	return value
}

// waitFor polls a JavaScript condition until it is true, or fails the test after timeout.
func (b *browserTab) waitFor(t *testing.T, condition string, timeout time.Duration) {
	t.Helper()
	if _, err := chromedp.Run(b.ctx, chromedp.Poll[bool](condition, chromedp.WithPollingTimeout(timeout))); err != nil {
		t.Fatalf("waiting for %s: %v", condition, err)
	}
}

// violations returns every CSP violation the page reported and every CSP entry in the browser log.
func (b *browserTab) violations(t *testing.T) []string {
	t.Helper()
	found := eval[[]string](t, b, "window.__cspViolations")
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, text := range b.console {
		found = append(found, "log: "+text)
	}
	return found
}
