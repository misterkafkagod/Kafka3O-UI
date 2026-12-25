# Discovery: htmx-strict-csp
- **Goal:** Confirm that the vendored htmx release is the published one and has no known advisory, and that every htmx feature the Go console will use works under the F73-AC3 CSP (`script-src 'self'; style-src 'self'; connect-src 'self'`, no `unsafe-inline`, no `unsafe-eval`) with the TECH-SPEC `htmx-config`.
- **Done when:** the file's SHA-256 is pinned and matches the npm tarball; polling, `hx-get` swaps, `hx-post` with the hidden CSRF field and the configuration settings each work in a real browser with zero CSP violations; anything that needs `unsafe-inline` or `unsafe-eval` is recorded as not used.
- **Phase:** P137 (T137.1)
- **Status:** Done
- **Driven by:** Claude under the user's approval of P134 onward (2026-12-25). Local servers and headless browsers only; no external service other than the npm registry, OSV and the GitHub Advisory Database (package name and version only).
- **Secrets used:** none. The probe's CSRF value is a fixed test string.

## Log
### 1. Vendored file and checksum — 2026-12-25
- **Tried:** whether `web/static/htmx.min.js` is exactly `dist/htmx.min.js` of the published htmx.org 2.0.11 tarball.
- **Command:** registry metadata `GET https://registry.npmjs.org/htmx.org/2.0.11` and dist-tags; tarball `https://registry.npmjs.org/htmx.org/-/htmx.org-2.0.11.tgz` downloaded into an empty folder; `openssl dgst -sha512 -binary | base64` and `sha1sum` on the tarball; `sha256sum` on the extracted file; `go test -run Htmx ./web`, then the same with one byte appended to the file.
- **Result:**
  ```text
  dist-tags: {"latest":"2.0.11","next":"4.0.2"}
  registry integrity: sha512-Thx/WtpeOQqSrqBCw/A1cwGJGg4UrVa3+sW0GmrM3p4gJgO89ecH4qtbnyzDDWFvBTqjnIMCgELTNt636dtamA==
  computed integrity: sha512-Thx/WtpeOQqSrqBCw/A1cwGJGg4UrVa3+sW0GmrM3p4gJgO89ecH4qtbnyzDDWFvBTqjnIMCgELTNt636dtamA==
  registry shasum = computed sha1 = a85363c4c5af94cd634df04c4b83d06dd0e91aa7
  registry signatures: 2, provenance attestation: none
  dist/htmx.min.js: 52182 bytes, no CR bytes, no trailing newline, version:"2.0.11"
  SHA-256: d6fdc75f204e6bdefa99b69bf1e6d4ac69b8a364f77929f45c13476b4000f717
  TestEmbeddedHtmxIsThePinnedRelease: ok; with one byte appended: FAIL
  ```
- **Learned:** the vendored file is the published release; the test pins it, so changing htmx needs a reviewed change to `web/htmx_checksum_test.go`. The file has no CR bytes, so the `.gitattributes` rule `web/static/*.js text eol=lf` cannot change its hash on checkout. htmx 2.0.11 is published without a provenance attestation, so the npm integrity value and this pin are the supply-chain controls.

### 2. Known advisories — 2026-12-25
- **Tried:** known vulnerabilities for htmx.org 2.0.11.
- **Command:** OSV `POST https://api.osv.dev/v1/query` with `{"package":{"name":"htmx.org","ecosystem":"npm"},"version":"2.0.11"}` and without the version; GitHub Advisory Database `GET https://api.github.com/advisories?ecosystem=npm&affects=htmx.org@2.0.11` and `affects=htmx.org`.
- **Result:**
  ```text
  OSV htmx.org 2.0.11: {} (no vulnerabilities); OSV htmx.org, any version: none
  GitHub advisories affecting htmx.org@2.0.11: 0; affecting htmx.org, any version: 0
  ```
- **Learned:** no known advisory on 2026-12-25. Re-check before each production deployment, together with `govulncheck` and Trivy, because no Go tool scans a vendored JavaScript file.

### 3. Behavior under the strict CSP, Chromium — 2026-12-25
- **Tried:** a test-only probe page served through the real `server.NewHandler` chain (so the CSP and the other F73-AC3 headers are the production ones) and the real hashed static route, with one element per feature: `hx-trigger="every 15s"` polling, an `hx-get` swap, an `hx-post` form with the hidden `csrf` field checked in constant time against the `__Host-kafka3o_csrf` cookie, a fragment that contains a `<script>`, an `hx-on:click` handler, an `hx-get` to another origin, and `hx-push-url`. Violations are collected two ways: a `securitypolicyviolation` listener added through DevTools before any page script, and the browser log's Content Security Policy entries.
- **Command:** `go test -tags browser -v ./test/browser/...` (chromedp v0.25.0, Microsoft Edge 159 headless, found by chromedp because Chrome is not installed on this machine). Mutation: `historyCacheSize` set to 10 in the probe's config.
- **Result:**
  ```text
  --- PASS: TestHtmxWorksUnderTheStrictCSP (16.55s)
      hx-get swap: ok, 1 request with HX-Request: true
      hx-post: 1 accepted, 0 refused; the page stayed on /probe
      fragment <script>: swapped in, not run; hx-on: not run; other origin: 0 requests
      hx-push-url: ?pushed=1; no <style> element; no htmx-history-cache in sessionStorage
      every 15s: first poll after 15 s
      CSP violations: 0
  --- PASS: TestDefaultHtmxConfigIsRefusedByTheStrictCSP (2.14s)
      style-src-elem blocked inline   (htmx's indicator <style>)
      script-src-elem blocked inline  (htmx re-creating the fragment's <script>)
  mutation historyCacheSize 10: FAIL "page HTML was cached in sessionStorage"
  ```
- **Learned:** every feature the console plans to use works under the strict CSP with the TECH-SPEC configuration, and the negative control proves the check sees violations. The `__Host-` CSRF cookie with `Secure` is accepted and sent on `http://localhost`, as the port-forward needs.

### 4. What each setting prevents, Chromium — 2026-12-25
- **Tried:** the strict configuration with one setting loosened at a time (throwaway test, not committed), clicking `hx-on`, the script fragment, the other origin and `hx-push-url`.
- **Command:** a temporary `TestScratch*` in `test/browser/`, removed afterwards.
- **Result:**
  ```text
  allowEval true:              script-src blocked eval (EvalError: 'unsafe-eval' is not an allowed source)
  allowScriptTags true:        script-src-elem blocked inline
  selfRequestsOnly false:      connect-src blocked http://127.0.0.1:<port>/x  (the CSP is then the only guard)
  historyCacheSize 10:         sessionStorage keys htmx-current-path-for-history, htmx-history-cache (1037 chars of page HTML)
  historyCacheSize 0:          sessionStorage key htmx-current-path-for-history only
  ```
- **Learned:** each setting is needed. htmx 2.0.11 keeps its history cache in **sessionStorage**, not localStorage (`htmx.js` lines 3193–3250); with `historyCacheSize: 0` it stores only the current path, which is already in the browser history. On Back, a cache miss makes htmx fetch the page again with `HX-History-Restore-Request: true`, so M27 must answer such a request with the full page.

### 5. Firefox — 2026-12-25
- **Tried:** the same steps and the default-config control in Firefox, against the same probe servers.
- **Command:** Playwright 1.64.1's Firefox build (`npx playwright install firefox`, the project's existing dev tooling), driven by a throwaway script in the scratchpad against a temporary Go test that kept both probes running.
- **Result:**
  ```text
  firefox 157.0
  strict: ran=false evaluated=false crossSwapped=false styles=0 historyCache=false violations=[] afterPost=/probe pollAfterSeconds=15
          server: htmxGets=2 goodPosts=1 badPosts=0 crossHits=0 polls=1
  default config: ran=false violations=["style-src-elem blocked inline","script-src-elem blocked inline"]
  ```
- **Learned:** Firefox behaves like Chromium: zero violations with the TECH-SPEC configuration, the same two violations without it.

### 6. Running the browser tests — 2026-12-25
- **Tried:** chromedp's default exec allocator on Windows.
- **Result:** from a sandboxed tool shell Edge exits at once with no output (`chrome failed to start:`); from a normal PowerShell it starts over the default `--remote-debugging-pipe` transport. v0.25.0 finds Edge when Chrome is absent.
- **Learned:** keep the pipe transport (no debugging port that another local process could reach); run the browser tests from a normal terminal.

## Recipe
- Vendor htmx as `web/static/htmx.min.js` from the npm tarball only, verify the tarball against the registry `integrity`, and pin the file's SHA-256 in `web/htmx_checksum_test.go`.
- Every page that loads htmx has, before the script, `<meta name="htmx-config" content='{"allowEval":false,"allowScriptTags":false,"includeIndicatorStyles":false,"selfRequestsOnly":true,"historyCacheSize":0}'>`, and loads htmx with `<script src="{route.StaticPath("htmx.min.js")}">`. No inline script, style or handler.
- Not used, because they need `unsafe-eval` and htmx refuses them with `htmx:evalDisallowedError` when `allowEval` is false: `hx-on*`, trigger filters (`hx-trigger="click[...]"`), `js:` or `javascript:` values in `hx-vals` and `hx-headers`, `hx-vars`, and `htmx._`. Not used, because they need `unsafe-inline`: scripts inside swapped fragments, and htmx's indicator styles (indicators are styled in `app.css` instead).
- Used: `hx-get`, `hx-post` with the hidden `csrf` field, `hx-target`, `hx-trigger` events and `every <n>s`, `hx-push-url`. A server route that htmx can reach answers `HX-History-Restore-Request` with the full page.
- Browser tests: `go test -tags browser ./test/browser/...` from a normal terminal, with Chrome or Edge installed; Firefox is checked by hand with the project's Playwright Firefox build.
