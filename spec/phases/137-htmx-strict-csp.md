# P137 · M26 — Discovery: htmx under the strict CSP
- **Milestone:** M26
- **Covers:** prepares F73-B2, F73-AC3
- **Status:** Done (2026-12-25)

## Demo
1. htmx 2.0.11, vendored with a pinned SHA-256, polls, swaps and posts under the F73-AC3 CSP in Chrome and Firefox with zero violations; the discovery records the settings and any htmx feature that is not used.

## Tasks
T137.1 in [TASKS.md](../TASKS.md); their status is kept there.

## Review
- **2026-12-25:** Demo 1 — htmx 2.0.11 (tarball integrity verified, SHA-256 pinned, 0 advisories) polls every 15 s, swaps and posts with the hidden CSRF field under the F73-AC3 CSP with 0 violations in Edge 159 (chromedp; Chrome is not installed here, so Edge stands in as the Chromium browser) and Firefox 157 (Playwright build, by hand). Negative control: htmx's defaults cause 2 violations. Each of the five `htmx-config` settings is needed, and the features that need eval or inline code are listed as not used in the [discovery recipe](../discovery/htmx-strict-csp.md#recipe).
- Found: htmx 2 keeps its history cache in `sessionStorage` (TECH-SPEC said `localStorage`; corrected). A cache miss on Back sends `HX-History-Restore-Request`, which M27 routes must answer with the full page.
