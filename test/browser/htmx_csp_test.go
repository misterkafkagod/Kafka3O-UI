//go:build browser

// Package browser holds the opt-in real-browser checks (TECH-SPEC "Go console", testing). Run them with
// go test -tags browser ./test/browser/... on a machine with Chrome or Edge; they are not part of the pipeline.
package browser

import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestHtmxWorksUnderTheStrictCSP is discovery htmx-strict-csp step 2: polling, hx-get swaps, hx-post with the
// hidden CSRF field and the TECH-SPEC htmx-config all work under the F73-AC3 CSP with no violation.
func TestHtmxWorksUnderTheStrictCSP(t *testing.T) {
	probe := newProbeServer(t, strictHtmxConfig)
	tab := newBrowserTab(t)
	tab.do(t, chromedp.Navigate(probe.URL+"/probe"))
	tab.waitFor(t, `typeof htmx === "object" && htmx.version === "2.0.11"`, 5*time.Second)
	loaded := time.Now()

	tab.do(t, chromedp.Click(chromedp.ID("get")))
	tab.waitFor(t, `document.querySelector("#get-result").textContent === "got it"`, 5*time.Second)
	if probe.htmxGets.Load() != 1 {
		t.Errorf("hx-get requests with HX-Request = %d, want 1", probe.htmxGets.Load())
	}

	tab.do(t, chromedp.Click(chromedp.ID("post-submit")))
	tab.waitFor(t, `document.querySelector("#post-result").textContent === "posted"`, 5*time.Second)
	if probe.goodPosts.Load() != 1 || probe.badPosts.Load() != 0 {
		t.Errorf("hx-post: %d accepted, %d refused; want 1 and 0", probe.goodPosts.Load(), probe.badPosts.Load())
	}
	if got := eval[string](t, tab, "location.pathname"); got != "/probe" {
		t.Errorf("hx-post navigated to %s; want the page to stay", got)
	}

	tab.do(t, chromedp.Click(chromedp.ID("script")))
	tab.waitFor(t, `document.querySelector("#script-result").textContent.includes("fragment with script")`,
		5*time.Second)

	tab.do(t, chromedp.Click(chromedp.ID("on")), chromedp.Click(chromedp.ID("cross")), chromedp.Sleep(time.Second))
	if probe.crossHits.Load() != 0 {
		t.Errorf("selfRequestsOnly: the other origin got %d requests, want 0", probe.crossHits.Load())
	}

	tab.do(t, chromedp.Click(chromedp.ID("push")))
	tab.waitFor(t, `location.search === "?pushed=1" && document.querySelector("#push-result").textContent === "got it"`,
		5*time.Second)

	tab.waitFor(t, `document.querySelector("#poll").textContent === "poll 1"`, 15*time.Second+5*time.Second)
	if waited := time.Since(loaded); waited < 14*time.Second {
		t.Errorf(`hx-trigger="every 15s" fired after %s`, waited)
	}

	checks := map[string]string{
		"script in a swapped fragment ran (allowScriptTags)": `document.body.dataset.ran === "yes"`,
		"hx-on handler ran (allowEval)":                      `document.body.dataset.evaluated === "yes"`,
		"cross-origin content was swapped in":                `document.querySelector("#cross-result").textContent !== ""`,
		"indicator style element was inserted":               `document.querySelectorAll("style").length > 0`,
		"page HTML was cached in sessionStorage":             `sessionStorage.getItem("htmx-history-cache") !== null`,
	}
	for name, expression := range checks {
		if eval[bool](t, tab, expression) {
			t.Errorf("%s", name)
		}
	}
	if found := tab.violations(t); len(found) != 0 {
		t.Errorf("CSP violations under the strict htmx-config:\n%s", strings.Join(found, "\n"))
	}
}

// TestDefaultHtmxConfigIsRefusedByTheStrictCSP is the negative control: htmx on its defaults inserts an indicator
// <style> and re-creates fragment scripts, and the CSP must report and block both. It proves the check above can
// see a violation.
func TestDefaultHtmxConfigIsRefusedByTheStrictCSP(t *testing.T) {
	probe := newProbeServer(t, "")
	tab := newBrowserTab(t)
	tab.do(t, chromedp.Navigate(probe.URL+"/probe"))
	tab.waitFor(t, `typeof htmx === "object"`, 5*time.Second)
	tab.do(t, chromedp.Click(chromedp.ID("script")))
	tab.waitFor(t, `document.querySelector("#script-result").textContent.includes("fragment with script")`,
		5*time.Second)
	tab.do(t, chromedp.Sleep(500*time.Millisecond))

	found := tab.violations(t)
	t.Logf("violations with the default config:\n%s", strings.Join(found, "\n"))
	for _, directive := range []string{"style-src", "script-src"} {
		if !strings.Contains(strings.Join(found, "\n"), directive) {
			t.Errorf("no %s violation with the default htmx config", directive)
		}
	}
	if eval[bool](t, tab, `document.body.dataset.ran === "yes"`) {
		t.Error("the CSP let a fragment script run")
	}
}
