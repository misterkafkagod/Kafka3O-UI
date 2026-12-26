# Tasks — M26 · Go console server in front of the React UI

Generated from FUNC-SPEC.md (F73) and TECH-SPEC.md ("Go console" section) on 2026-12-25. Each task belongs to one phase of [ROADMAP.md](./ROADMAP.md) M26. Each phase file in [phases/](./phases/) holds its demo and review and points here for its tasks. Tasks name files, signatures and responsibilities only; the code is decided at implementation.

## Task States
| Marker | State | Meaning |
|---|---|---|
| `[ ]` | UNIMPLEMENTED | Defined, no code yet (initial state) |
| `[~]` | IN-PROGRESS | Being implemented right now |
| `[C]` | CODED | Code + tests written, validation not passed yet |
| `[!]` | INVALID | Validation failed — must be rewritten (see Rewrite notes) |
| `[x]` | IMPLEMENTED | Validated AND pushed to remote (terminal state) |
| `[B]` | BLOCKED | Waiting on a dependency or an open question (see Blocked by) |

Transitions: `[ ]`→`[~]`→`[C]`→`[x]` on success; `[C]`→`[!]`→`[~]` on failed
validation; any↔`[B]`. Mark by editing the Status line of the task.

## Scope and coverage
- **M26 covers:** F73-B1 (serving and relaying the React build, AC1's route table), F73-B3 (AC3), F73-B7 (AC7: generic error page and logging), F73-B8 (AC8), F73-B10 (AC10), and the M26 goal's Go 1.26.12 move plus module-vulnerability fixes for the Console and Gateway.
- **Later milestones:** F73-B2, B4, B5, B6 and B9 come with the first Go pages in M27; B11 comes in M32. M26 adds no Go page apart from the error page.
- **Commands:** run from the repository named in each task. `go` means Go 1.26.12 (`GOTOOLCHAIN=go1.26.12` until the local install is 1.26.12). On Windows the known Gateway failures `TestBackupsAreConsistentSnapshotsWithRetention`, `TestLoadServiceIdentityChecksKeyCertificateAndURI` and `TestServicePKIScriptProducesIdentitiesTheLoadersAccept` also fail on 1.27.4 and are not regressions.
- **Security rule for every task:** nothing reads, prints or logs a password, cookie, CSRF token, private key or Cognito code. Test secrets are generated per test and never committed.

---

## P134 · Console and Gateway on Go 1.26.12 with no called vulnerabilities (Kafka3O-Gateway)

## T134.1: Go 1.26.12 toolchain
- **Status:** [x] IMPLEMENTED (Kafka3O-Gateway b27ca11)
- **Behaviors covered:** M26 goal (Go version); supports F73-B8 (patched `net/http`)
- **Files to create:** —
- **Files to alter:** Kafka3O-Gateway `go.mod` (the `go` line), `Dockerfile` (build stage `golang:1.26.12`), `deploy/kubernetes/secured-test/deploy.sh` (refuses to build unless `go env GOVERSION` is `go1.26.12`), `README.md` (stated Go version; corrected 2026-12-25 — the deploy docs state none)
- **Methods/interfaces to define:** none (toolchain and build scripts only)
- **Patterns applied:** none (no code); Single Responsibility kept in the script (the version check is one function)
- **Depends on:** — (P133 should be done first, so that emergency mode is verified live on the current build)

### Subtasks
#### T134.1.1: Module and image on Go 1.26.12
- **What:** set the module's `go` line to `1.26.12` with no other module change, and set the Dockerfile build image to `golang:1.26.12`.
- **Unit test:** `GOTOOLCHAIN=go1.26.12 CGO_ENABLED=0 go test ./...` passes, apart from the three known Windows-only tests. `go mod tidy -diff` shows no change once line endings are ignored.
- **Other validation:** `GOTOOLCHAIN=go1.26.12 go vet ./...` and `go vet -tags integration ./...` are clean. `go version -m` on the built `console` and `gateway` binaries reports `go1.26.12`.

#### T134.1.2: Deploy script checks the toolchain
- **What:** `deploy.sh` stops with a clear message before building when the Go toolchain is not `go1.26.12`.
- **Unit test:** not unit-testable (shell). Covered by the other validation.
- **Other validation:** with the variable `GOTOOLCHAIN=go1.27.4`, `deploy.sh` exits non-zero before building and has not contacted the node; with `go1.26.12` it builds.

## T134.2: Fix the called module vulnerabilities
- **Status:** [x] IMPLEMENTED (Kafka3O-Gateway f251414)
- **Behaviors covered:** M26 goal (0 called vulnerabilities); TECH-SPEC security design item 10
- **Files to create:** —
- **Files to alter:** Kafka3O-Gateway `go.mod`, `go.sum`; `Kafka3O-UI/spec/TECH-SPEC.md` (Gateway stack CVE status lines)
- **Methods/interfaces to define:** none
- **Patterns applied:** none (dependency versions only)
- **Depends on:** T134.1

### Subtasks
#### T134.2.1: go-jose v4.1.9
- **What:** raise `github.com/go-jose/go-jose/v4` from v4.1.4 to v4.1.9. It is used by go-oidc for the Console's Cognito ID-token and JWKS checks, and the upgrade fixes GO-2026-6810, GO-2026-6812 and GO-2026-6813.
- **Unit test:** `go test ./internal/console/cognito/... ./cmd/console/...` passes, including the Cognito sign-in, discovery and emergency re-authentication tests.
- **Other validation:** `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 -test -tags integration ./...` no longer lists go-jose.

#### T134.2.2: OpenTelemetry v1.48.0
- **What:** raise `go.opentelemetry.io/otel`, `otel/trace` and `otel/metric` to v1.48.0, with the `otel/sdk` and `contrib/.../otelhttp` versions they require. This fixes GO-2026-6974. They come in through testcontainers.
- **Unit test:** `go test ./...` passes as in T134.1.1.
- **Other validation:** `CGO_ENABLED=0 go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 -test -tags integration ./...` reports **0 called vulnerabilities**. The result and its date are recorded in TECH-SPEC's Gateway stack lines. The integration build compiles: `go vet -tags integration ./...`.

## T134.3: Updated Console and Gateway live on EKS-D
- **Status:** [B] BLOCKED
- **Blocked by:** only the signed-in demo: the user signs in with the local admin and the Cognito test users in the browser; passwords are not stored or sent in chat.
- **Deployed 2026-12-26 00:24 UTC:** binaries `/var/lib/kafka3o-secured-0adff67d6b0a`, Console and Gateway report `go1.26.12` (go-jose v4.1.9); 4/4 containers ready, Cognito sign-in available. Through the port-forward: `/` 200, `/api/session` 401, unknown Host 421. The SSH host key was verified by comparing the key read through the Kubernetes API with the one offered over the network (ED25519 `SHA256:mLuHu+r8wh1bQXBsSPH2XO/8WTkEZ1E26sCjNbFTSvA`).
- **Backups on the node:** database `/var/lib/kafka3o-console/backups/pre-t134-20261226T0023*/console.sqlite` (integrity ok); previous secured Deployment and ConfigMaps in `~/kafka3o-rollback/secured-pre-t134-*` (restore with `kubectl replace -f <folder>`).
- **Found in `deploy.sh` / `rollback.sh` (not fixed; to confirm with the user):** `deploy.sh` does not back up the database, although this task says so; from a Windows checkout with CRLF it would ship a `prepare-service-pki.sh` that cannot run, and without a real `python3` it can empty the rollback file (this deploy used an LF clone and a real Python); `rollback.sh` restores shared-token mode, not the previous secured deployment.
- **Behaviors covered:** M26 goal (deployed); regression of F27, F29, F72 on the new build
- **Files to create:** —
- **Files to alter:** `Kafka3O-UI/spec/phases/134-go-1-26-and-vulnerabilities.md` (review)
- **Methods/interfaces to define:** none
- **Patterns applied:** none
- **Depends on:** T134.2

### Subtasks
#### T134.3.1: Deploy and run the regression demo
- **What:** run `deploy.sh`, which backs up the Console database first as in P133, and run the P134 demo on `http://localhost:5173`.
- **Unit test:** none beyond T134.2 (deployment step).
- **Other validation:** the binaries in the pod report `go1.26.12` (`go version -m`). Local admin and Cognito admin sign-in work, both clusters read, and on Kafka B a change is refused without emergency mode and allowed with it. The audit shows those events. Results go in the phase review.

---

## P135 · Go console server: configuration, listeners and the security baseline (Kafka3O-UI)

## T135.1: Go module and composition root
- **Status:** [x] IMPLEMENTED
- **Rewrite notes:** (resolved; listener tests passed 200 runs in a row, Ctrl+Break exit 0 in 11 ms) 2026-12-25 — found during T136.3's regression run: `TestListenReturnsFirstServerError` failed intermittently ("the healthy server was not stopped"). `Execute` returned before every server goroutine had finished, so a server still between opening its socket and seeing the shutdown could briefly accept connections. Fix: `Execute` waits for all server goroutines before returning.
- **Behaviors covered:** F73-B8 (process start)
- **Files to create:** `go.mod` (module `github.com/misterkafkagod/Kafka3O-UI`, `go 1.26.12`), `go.sum` (once a dependency exists), `cmd/kafka3o-ui/main.go`, `internal/server/new_server.go`, `internal/server/listen.go`, `internal/config/config.go` (DTOs; moved here from T135.2 on 2026-12-25 because `NewServer` takes a `config.Listener`)
- **Files to alter:** `.gitignore` (adds the `kafka3o-ui` binary)
- **Methods/interfaces to define:**
  - `server.NewServer(listener config.Listener, handler http.Handler) (*http.Server, error)` (error added 2026-12-25 so an unreadable certificate or key fails at startup, before any socket opens): sets the TECH-SPEC timeouts (ReadHeader 5 s, Read 30 s, Write 30 s, Idle 60 s, `MaxHeaderBytes` 16 KiB) and, for a TLS listener, a `tls.Config` with TLS 1.2 minimum loaded from the listener's files.
  - `server.Listen` interface `Execute(ctx context.Context, servers []*http.Server) error`: serves every listener, and stops all of them gracefully when the context ends or one fails.
  - `main`: composition root only. It wires config, transport, middleware, routes and servers, and does nothing else.
- **Patterns applied:** Composition root; Single Responsibility (building a server and running servers are separate files); Dependency Inversion (main is the only place that imports concrete packages)
- **Depends on:** —

### Subtasks
#### T135.1.1: Server construction
- **What:** `NewServer` returns a server with exactly the TECH-SPEC limits, and with TLS configured only when the listener has certificate files.
- **Unit test:** `internal/server/new_server_test.go`: `TestNewServerSetsTimeoutsAndHeaderLimit` and `TestNewServerConfiguresTLS12MinimumForTLSListener`, using a test certificate generated in the test. Run with `go test ./internal/server/`.
- **Other validation:** `go build ./cmd/kafka3o-ui` succeeds with `CGO_ENABLED=0 -trimpath`, and `go vet ./...` is clean.

#### T135.1.2: Running and stopping listeners
- **What:** `Listen` serves all servers, returns the first failure, and shuts down the others when one fails or the context is cancelled.
- **Unit test:** `internal/server/listen_test.go`: `TestListenStopsAllServersWhenContextEnds` and `TestListenReturnsFirstServerError`, using `127.0.0.1:0` listeners.
- **Other validation:** run the binary locally with a loopback listener, then send Ctrl+C: it exits 0 within 5 seconds and logs one JSON shutdown line.

## T135.2: Configuration and listen rules
- **Status:** [x] IMPLEMENTED
- **Behaviors covered:** F73-B8, F73-AC8, F73-B10 (only the Console origin can be configured)
- **Files to create:** `internal/config/load_config.go` (`config.go` comes from T135.1), `internal/config/validate_listen.go`, `internal/config/parse_public_origins.go`, `internal/config/parse_console_origin.go`, with tests next to each
- **Files to alter:** —
- **Methods/interfaces to define:**
  - `config.LoadConfig` interface `Execute(getenv func(string) string) (Config, error)`. Variables: `KAFKA3O_UI_LISTEN` (plain HTTP, default `127.0.0.1:5173`); `KAFKA3O_UI_TLS_LISTEN`, `KAFKA3O_UI_TLS_CERT_FILE` and `KAFKA3O_UI_TLS_KEY_FILE` (TLS listener, optional); `KAFKA3O_UI_CONSOLE_ORIGIN` and `KAFKA3O_UI_CONSOLE_CA_FILE` (required); `KAFKA3O_UI_PUBLIC_ORIGINS` (optional, comma-separated); `KAFKA3O_UI_REACT_DIR` (required until M32). Only file paths are accepted, never key or certificate contents.
  - `config.ValidateListen(listener Listener) error`: refuses a plain listener whose host is not a loopback IP or `localhost`, a TLS listener missing either file, and an unparsable address.
  - `config.ParsePublicOrigins(value string) (map[string]string, error)`: the rules of the front's `frontOrigins` (lowercase `https://host[:port]`, no path or `:443`), always including `localhost:5173` → `http://localhost:5173`.
  - `config.ParseConsoleOrigin(value string) (*url.URL, error)`: HTTPS origin only, with no path, query, user info or fragment.
- **Patterns applied:** Single Responsibility (one parser or validator per file); Open/Closed (new settings add parsers without editing the others)
- **Depends on:** T135.1

### Subtasks
#### T135.2.1: Listen rules
- **What:** `ValidateListen` enforces F73-B8.
- **Unit test:** `internal/config/validate_listen_test.go`, table-driven. Accepted: `127.0.0.1:5173`, `[::1]:5173` and `localhost:5173` without TLS; `:5443` and `0.0.0.0:5443` with both files. Refused: `:5173`, `0.0.0.0:5173`, `10.0.0.5:5173` and `kafka.example.org:80` without TLS, TLS with one file missing, and `bad`.
- **Other validation:** starting the binary with `KAFKA3O_UI_LISTEN=:5173` exits non-zero before opening any socket (checked with `netstat` showing no listener) and prints the reason.

#### T135.2.2: Origins
- **What:** `ParsePublicOrigins` and `ParseConsoleOrigin` accept only what TECH-SPEC allows.
- **Unit test:** `parse_public_origins_test.go` ports every case of the front's `TestFrontOriginsKeepsLocalhostAndAcceptsOnlyPlainHTTPSOrigins`. `parse_console_origin_test.go` refuses `http://…`, paths, queries, user info and empty values.
- **Other validation:** with `KAFKA3O_UI_CONSOLE_ORIGIN=http://127.0.0.1:8443` the binary refuses to start.

#### T135.2.3: Loading
- **What:** `LoadConfig` reads the variables through the injected `getenv`, applies the default, and returns every validation error at once.
- **Unit test:** `load_config_test.go`, using a fake `getenv`: defaults, a full TLS configuration, the missing required values, and a test that no variable value appears in the error text except the listen address.
- **Other validation:** the config type has no field that can hold a password, token or key material. A reviewer checks `config.go` against F73-AC8.

## T135.3: Console transport
- **Status:** [x] IMPLEMENTED
- **Rewrite notes:** (resolved) 2026-12-25 — `TestConsoleTransportTrustsOnlyTheConfiguredCA` failed (untrusted Console request succeeded): the test used a second `httptest` TLS server as the "other CA", but every `httptest` server shares one built-in certificate. Fix the test to use an independently generated CA; the transport itself was not at fault.
- **Behaviors covered:** F73-B8 (verified HTTPS to the Console), F73-B10, F73-AC8, F73-AC10
- **Files to create:** `internal/console/new_console_transport.go`, `internal/console/load_console_roots.go`, `internal/console/console_only_round_tripper.go`, with tests
- **Files to alter:** —
- **Methods/interfaces to define:**
  - `console.LoadConsoleRoots(path string) (*x509.CertPool, error)`: PEM bundle with at least one certificate; no system roots.
  - `console.NewConsoleTransport(origin *url.URL, roots *x509.CertPool) http.RoundTripper`. TLS 1.2 minimum, only `roots`, `ServerName` set to the origin's host, `Proxy: nil` so `HTTP(S)_PROXY` is never used, response-header timeout 20 s (the front's value) and 16 idle connections per host.
  - `console.consoleOnlyRoundTripper`: wraps the transport and refuses, without dialing, any request whose scheme and host are not the Console origin.
- **Patterns applied:** Decorator (origin guard wraps the transport); Single Responsibility; Dependency Inversion (callers receive an `http.RoundTripper`)
- **Depends on:** T135.2

### Subtasks
#### T135.3.1: Verified TLS to the Console
- **What:** a request to a Console certificate that the configured CA did not sign fails, and nothing is sent.
- **Unit test:** `new_console_transport_test.go`, with `httptest.NewTLSServer`. Its own CA succeeds; another CA fails with an error that names TLS verification; and the server handler counts zero requests on failure. `load_console_roots_test.go` covers a file without certificates and a missing file.
- **Other validation:** `go test ./internal/console/` passes. The proxy test sets `HTTPS_PROXY` to a listener and shows it receives no connection.

#### T135.3.2: Console origin only
- **What:** requests to any other host or scheme are refused before dialing (F73-AC10).
- **Unit test:** `console_only_round_tripper_test.go`: `https://gateway.example:8081/api/v1/cluster`, `http://` to the Console host, and a different port are each refused, and a counting dialer shows no connection.
- **Other validation:** a code review confirms that `internal/console` is the only package that creates an outbound HTTP client, using `grep -rn "http.Client\|http.Transport" internal cmd`.

## T135.4: Error page, static assets and the template rules
- **Status:** [x] IMPLEMENTED
- **Note:** 2026-12-25 — T135.4.2's browser check (the error page loads `app.css` with no CSP violation) needs the middleware and routes; it runs in T136.3. The helpers `HashStaticFiles` and `EscapePathSegments` got their own files in `internal/route/` (one function per file).
- **Behaviors covered:** F73-B7, F73-AC7, F73-AC3 (no inline content; static caching), TECH-SPEC security design item 6
- **Files to create:** `internal/view/error_page_view.go` (view-model type), `internal/present/present_error_page.go`, `web/pages/error_page.templ` and its generated `error_page_templ.go`, `internal/handler/render_error_page.go`, `web/static/app.css`, `web/static.go` (`go:embed static`), `internal/route/static_path.go`, `internal/handler/get_static_file.go`, `web/pages/no_inline_content_test.go`, `web/banned_templ_calls_test.go`, with tests next to each code file
- **Files to alter:** `go.mod` (adds `github.com/a-h/templ` v0.3.1118, and `golang.org/x/net` for tests)
- **Methods/interfaces to define:**
  - `view.ErrorPage{Status int; Title string; Reference string}`
  - `present.PresentErrorPage(status int, requestID string) view.ErrorPage`: fixed texts per status, never error details.
  - `templ ErrorPage(page view.ErrorPage)` in `web/pages/error_page.templ`
  - `handler.ErrorPageRenderer` interface `Render(w http.ResponseWriter, r *http.Request, status int)`, implemented by `handler.NewRenderErrorPage(requestID func(context.Context) string, present, page)` (request-ID reader injected, 2026-12-25, so the handler does not import the middleware)
  - `route.StaticPath(name string) string` → `/static/<sha256-prefix>/<name>`, computed from the embedded file at startup
  - `handler.NewGetStaticFile(files fs.FS, staticPath func(string) string)` (path builder injected, 2026-12-25, so tests can use `fstest.MapFS`): serves `GET /static/{hash}/{name}` only when the hash matches the current content; adds `Cache-Control: public, max-age=31536000, immutable` and a `Content-Type` from a fixed list (`.css`, `.js`, `.woff2`, `.svg`); anything else → 404.
- **Patterns applied:** Presenter (view model; the component holds no logic); Single Responsibility (presenter, renderer, component and static handler are separate); Dependency Inversion (middleware sees only `ErrorPageRenderer`)
- **Depends on:** T135.1

### Subtasks
#### T135.4.1: Generic error page
- **What:** the 500, 404 and 502 pages use the page layout without the session shell. They show the reference and link to `/`.
- **Unit test:** `present_error_page_test.go` (texts per status, reference copied). The `error_page` component test renders it, parses it with `golang.org/x/net/html`, and finds the reference text and the stylesheet link from `route.StaticPath("app.css")`.
- **Other validation:** `go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate && git diff --exit-code` is clean, and so is `templ fmt -fail .`.

#### T135.4.2: Static files
- **What:** embedded static files have content-hashed paths and immutable caching; stale hashes and unknown names return 404.
- **Unit test:** `static_path_test.go` (the hash changes with the content) and `get_static_file_test.go` (matching hash → 200 with the cache header and `text/css`; old hash → 404; `../` and encoded traversal → 404).
- **Other validation:** in a browser, the error page loads `app.css` with no CSP violation in the console.

#### T135.4.3: Template rules enforced by tests
- **What:** the build fails on inline content or banned templ calls.
- **Unit test:** `web/pages/no_inline_content_test.go` renders every page component with fixture view models and fails on `<script>` without `src`, any `on*` attribute, any `style` attribute or `<style>` element, and `javascript:` URLs. `web/banned_templ_calls_test.go` scans `web/**/*.templ` for `templ.Raw`, `templ.SafeURL`, `templ.SafeCSS` and `templ.SafeScript` with a non-constant argument.
- **Other validation:** temporarily adding an `onclick` to the error page makes `go test ./web/...` fail, and the change is reverted. Record this in the phase review.

## T135.5: Middleware (Decorator) and its fixed order
- **Status:** [x] IMPLEMENTED
- **Changes (2026-12-25):** adds `request_id_from.go`, `status_recorder.go` and `record_route.go` (the router sets `r.Pattern` on the request it receives, which the outer log middleware does not hold; `NewRecordRoute`, innermost, reports it back); `NewCrossOrigin()` trusts no extra origins, because every console origin is same-origin by its Host (stricter than "configured origins trusted"); T135.5.4 checks the order by behavior through the real chain instead of recording fakes.
- **Behaviors covered:** F73-B3, F73-AC3, F73-B7, F73-AC7, F73-B1 (Host/Origin rules carried over from the front)
- **Files to create:** `internal/middleware/recover_panic.go`, `request_id.go`, `request_log.go`, `security_headers.go`, `require_known_host.go`, `cross_origin.go`, `request_timeout.go`, with tests next to each; `internal/server/new_handler.go` and its test
- **Files to alter:** —
- **Methods/interfaces to define (each `func(next http.Handler) http.Handler` built by a constructor):**
  - `middleware.NewRecoverPanic(render ErrorPageRenderer, log *slog.Logger)`: a panic becomes the generic 500 page with the request ID; the log line has the ID and no request data.
  - `middleware.NewRequestID()`: 128-bit random ID per request, set in the context, readable with `middleware.RequestIDFrom(ctx) string`; never taken from a client header.
  - `middleware.NewRequestLog(log *slog.Logger)`: one JSON line with request ID, method, route pattern (`r.Pattern`), status, duration. No query, headers, cookies or body.
  - `middleware.NewSecurityHeaders()`: the F73-AC3 headers on every response, HSTS only when `r.TLS != nil`, and `Cache-Control: no-store` unless a later handler sets an allowed cache policy.
  - `middleware.NewRequireKnownHost(origins map[string]string)`: Host not configured → 421; a present `Origin` other than the one paired with the Host → 403 (the front's rule).
  - `middleware.NewCrossOrigin(origins map[string]string)`: Go's `http.CrossOriginProtection` with the configured origins trusted; an unsafe cross-site method → 403.
  - `middleware.NewRequestTimeout(d time.Duration)`: 10 s, above the 8 s Console budget; the context is cancelled when it ends.
  - `server.NewHandler(routes http.Handler, deps HandlerDeps) http.Handler`: applies the fixed order of TECH-SPEC: request ID → request log → recover panic → security headers → known host → cross-origin → request timeout → record route → routes (request ID and log moved ahead of panic recovery on 2026-12-25 so a recovered panic shows and logs its reference). The CSRF-token and session middleware join in M27.
- **Patterns applied:** Decorator; Single Responsibility (one concern per file); Open/Closed (M27 adds middleware by inserting it in `NewHandler` only); Dependency Inversion (`ErrorPageRenderer` interface from T135.4)
- **Depends on:** T135.2, T135.4

### Subtasks
#### T135.5.1: Security headers
- **What:** every response has the exact F73-AC3 header values, including 404s, redirects and panics.
- **Unit test:** `security_headers_test.go` checks each header value exactly, HSTS present on a TLS request and absent on plain HTTP, and `no-store` as the default.
- **Other validation:** `curl -sI http://127.0.0.1:5173/` and `curl -sI http://127.0.0.1:5173/does-not-exist` against the running binary show the headers.

#### T135.5.2: Host and origin rules
- **What:** port of the front's Host/Origin behavior plus `CrossOriginProtection`.
- **Unit test:** `require_known_host_test.go` (unknown Host → 421; wrong Origin → 403; no Origin → passes) and `cross_origin_test.go` (`POST` with `Sec-Fetch-Site: cross-site` → 403 and the next handler is not called; `same-origin` → passes; `GET` cross-site → passes).
- **Other validation:** the cases of the front's `TestFrontRelaysOnlyTheForwardedOriginAndServesTheUI` pass against `server.NewHandler` in T136.3.

#### T135.5.3: Request ID, logging, timeout and panic recovery
- **What:** F73-B7 logging and the error page.
- **Unit test:** `request_log_test.go` sends a request with a query, a cookie, an `Authorization` header and a body, and the captured slog output contains none of their values. `recover_panic_test.go`: a panicking handler → 500, the body has "Something went wrong (reference <id>)", and the log has the same ID. `request_id_test.go`: IDs are unique, and a client `X-Request-ID` is ignored. `request_timeout_test.go`: the context is cancelled after the duration.
- **Other validation:** none beyond the unit tests until routes exist (T136.3 repeats them end to end).

#### T135.5.4: Fixed order
- **What:** `NewHandler` wraps in the TECH-SPEC order.
- **Unit test:** `internal/server/new_handler_test.go` uses recording fakes for each middleware constructor and asserts the call order. A second test checks that a panic in routes still gets the security headers and a request ID.
- **Other validation:** a review against TECH-SPEC "Decorator (middleware)".

## T135.6: Go-only pipeline definition
- **Status:** [x] IMPLEMENTED
- **Validated 2026-12-25:** a clean clone on Windows with only Go 1.26.12 and Git on `PATH` (no Node) passed every README command in order: gofmt, vet, templ fmt, templ generate with no diff, `go test ./...` (9 packages), govulncheck (no vulnerabilities), build. The README lists `gofmt -l cmd internal web` and `templ fmt -fail web` rather than `.`, so the separate probe modules under `spec/discovery/` are not part of the console's pipeline.
- **Behaviors covered:** M26 goal (a Go-only pipeline builds the server); prepares F73-B11
- **Files to create:** `.gitattributes` (added 2026-12-25: Go, templ and console static files stay LF in every checkout, so `gofmt -l` and the static-file hashes agree on Windows)
- **Files to alter:** `README.md` (section "Go pipeline": the exact TECH-SPEC commands in order)
- **Methods/interfaces to define:** none
- **Patterns applied:** none
- **Depends on:** T135.1–T135.5

### Subtasks
#### T135.6.1: Pipeline commands
- **What:** the README lists the pipeline: `gofmt -l .` (empty), `go vet ./...`, templ `fmt -fail` and `generate` with `git diff --exit-code`, `go test ./...`, `govulncheck ./...`, and `CGO_ENABLED=0 go build -trimpath ./cmd/kafka3o-ui`. It says the React build is not part of the pipeline until M32.
- **Unit test:** not applicable (documentation); the commands themselves are the validation.
- **Other validation:** a clean clone runs each command in order with only Go 1.26.12 installed (no Node in `PATH`), and all of them pass. `govulncheck` reports 0 called vulnerabilities, recorded in TECH-SPEC's Go console stack lines.

---

## P136 · React build and Console API relay behind the Go server (Kafka3O-UI)

## T136.1: Console API relay
- **Status:** [x] IMPLEMENTED
- **Note:** 2026-12-25 — the relay also drops `Authorization`, which the front passed on, so no Gateway token can travel (T136.3.2). The live check (React sign-in, sign-out and a Kafka write through the relay) runs in T138.3.
- **Behaviors covered:** F73-B1 (React pages keep calling `/api`), F73-B8, F73-B10, TECH-SPEC security design item 4
- **Files to create:** `internal/relay/relay_console_api.go` and its test
- **Files to alter:** —
- **Methods/interfaces to define:**
  - `relay.NewConsoleAPIRelay(origin *url.URL, transport http.RoundTripper) http.Handler`. It behaves exactly like the front's `newConsoleRelay`: it sends the request to the Console origin, rewrites a present `Origin` to the Console's, and removes `Forwarded`, `X-Forwarded-*` and `X-Real-Ip`. A Console redirect is refused, and a failure returns 502 problem JSON `console_unavailable`. `Set-Cookie` is relayed unchanged.
- **Patterns applied:** Adapter (HTTP relay over the Console transport); Single Responsibility; Dependency Inversion (receives the `RoundTripper` from T135.3)
- **Depends on:** T135.3

### Subtasks
#### T136.1.1: Relay behavior
- **What:** parity with the front, plus the Console-only transport.
- **Unit test:** `relay_console_api_test.go`, against an `httptest.NewTLSServer` fake Console. It checks the Origin rewrite, removal of the forwarding headers, `Set-Cookie` attributes unchanged, a 302 from the Console → 502 `console_unavailable`, the Console down → 502, and a body and query passed through byte for byte.
- **Other validation:** in T138, React sign-in, sign-out and a Kafka write go through the relay on EKS-D.

## T136.2: Serving the React build
- **Status:** [x] IMPLEMENTED
- **Validated 2026-12-25:** the secured React build (`VITE_KAFKA3O_CONSOLE_SECURED=true npm run build`, outside the pipeline) served by `kafka3o-ui` against a local fake Console (TLS, every `/api` call 401) and loaded in headless Edge 159 through the DevTools protocol: all 17 routes (the 16 router paths and `/auth/cognito/callback`) rendered the React "Sign in" page with **0 CSP violations** under the F73-AC3 policy; the only log entries were the expected 401s. Negative control: a probe page with an inline style and an inline script produced 2 CSP violations and was then removed, so the check detects violations. The isRegularFile helper has its own file.
- **Behaviors covered:** F73-B1, F73-AC1 (unported routes), F73-AC3 (headers on React pages)
- **Files to create:** `internal/relay/serve_react_build.go` and its test
- **Files to alter:** —
- **Methods/interfaces to define:**
  - `relay.NewServeReactBuild(build fs.FS) http.Handler` (from `os.DirFS(KAFKA3O_UI_REACT_DIR)`). It accepts `GET` and `HEAD` only (otherwise 405). `/assets/*` is served with immutable caching; an existing regular file gets `no-cache`; any other path returns `index.html` with `no-cache`, so client routes and message links work. Path traversal and directory listings are refused.
- **Patterns applied:** Single Responsibility; Dependency Inversion (`fs.FS`, so tests use `fstest.MapFS`)
- **Depends on:** T135.5

### Subtasks
#### T136.2.1: React files and client routes
- **What:** parity with the front's file serving.
- **Unit test:** `serve_react_build_test.go` with `fstest.MapFS`. It covers `/assets/x.js` (immutable), `/favicon.svg` (`no-cache`), `/clusters/kafka-a/topics/t/messages?partition=0&offset=5` (`index.html`), `/../etc/passwd` and `%2e%2e` (no file outside the build), `POST /` → 405, and a directory → `index.html`, not a listing.
- **Other validation:** run locally against a real `npm run build` output (built outside the pipeline). Every route in `src/App.tsx` loads in a browser under the F73-AC3 CSP with no CSP violation in the console, and the routes checked are recorded. If the build needs a looser CSP, stop and ask the user; don't loosen it.

## T136.3: Route table
- **Status:** [x] IMPLEMENTED
- **Validated 2026-12-25:** the front's relay and UI cases pass end to end through `NewHandler(NewRoutes(...))` (`TestRoutesKeepTheFrontsRelayAndUIBehavior`); every React route (read from `src/App.tsx`, plus `/auth/cognito/callback`) is served with the security headers; a Gateway path reaches only the Console with `Authorization` removed. `grep -rni "gateway.*token\|config.json" internal cmd` finds only the two comments that state the rule. The composition root now wires the real routes. Shared test fixture in `internal/server/routes_fixture_test.go`.
- **Behaviors covered:** F73-B1, F73-AC1, F73-B10, F73-AC10
- **Files to create:** `internal/server/new_routes.go`, `internal/server/new_routes_test.go`, `internal/server/react_routes_test.go`
- **Files to alter:** `cmd/kafka3o-ui/main.go` (wiring)
- **Methods/interfaces to define:**
  - `server.NewRoutes(relay, react, static http.Handler) *http.ServeMux`: `/api/` → relay, `GET /static/{hash}/{name}` → static, `/` → React build. No route accepts a Gateway URL or token.
- **Patterns applied:** Composition root support (routing only); Single Responsibility
- **Depends on:** T136.1, T136.2, T135.4

### Subtasks
#### T136.3.1: Every React route answered
- **What:** each route that the React router defines is answered with the React build until it is ported.
- **Unit test:** `react_routes_test.go` lists every route path from `src/App.tsx` (parsed from the source file, so a new React route makes the test fail until it is listed). It asserts that each is served by the React handler with the F73-AC3 headers. When pages are ported in M27+, entries move to "Go".
- **Other validation:** `new_routes_test.go` runs the front's `TestFrontRelaysOnlyTheForwardedOriginAndServesTheUI` cases end to end through `server.NewHandler(server.NewRoutes(...))`.

#### T136.3.2: No Gateway access
- **What:** F73-AC10 at the route level.
- **Unit test:** `new_routes_test.go`: a `/api/clusters/kafka-a/gateway/...` request reaches only the Console relay, with the Console as host. No route reads a `token`, `gatewayUrl` or `Authorization` value. A request with `Authorization: Bearer x` is relayed without it.
- **Other validation:** review: `grep -rni "gateway.*token\|config.json" internal cmd` finds nothing.

---

## P137 · Discovery: htmx under the strict CSP (Kafka3O-UI)

## T137.1: Discovery `htmx-strict-csp`
- **Status:** [x] IMPLEMENTED
- **Validated 2026-12-25:** T137.1.1 — tarball integrity equals the registry's, file SHA-256 `d6fdc75f…f717` pinned, the test fails with one byte appended; OSV and GitHub Advisory Database list 0 advisories. T137.1.2 — `go test -tags browser ./test/browser/...` passes in Edge 159 (Chrome is not installed; chromedp v0.25.0 falls back to Edge): all features work with 0 violations; the default-config control reports `style-src-elem` and `script-src-elem`; a `historyCacheSize` mutation fails the test. Firefox 157 (Playwright build), by hand: same results. Pipeline green; `go version -m` shows no chromedp in the binary. Findings in [the discovery](./discovery/htmx-strict-csp.md); TECH-SPEC corrected: the history cache is in `sessionStorage`, not `localStorage`.
- **Files beyond the list:** `test/browser/probe_server_test.go` and `test/browser/browser_tab_test.go` (the probe and browser fixtures, one responsibility each), and `go.mod`/`go.sum` (chromedp v0.25.0, cdproto v0.162.7, test-only).
- **Behaviors covered:** prepares F73-B2 and F73-AC3 for M27
- **Files to create:** `spec/discovery/htmx-strict-csp.md`, `web/static/htmx.min.js` (htmx 2.0.11, from the npm registry tarball, with its SHA-256 recorded), `web/htmx_checksum_test.go` (outside `static/`, so it is not embedded), `test/browser/htmx_csp_test.go` (build tag `browser`)
- **Files to alter:** `spec/TECH-SPEC.md` (htmx CVE status and configuration, per the findings)
- **Methods/interfaces to define:** none in production code; a test-only probe page is rendered inside the browser test
- **Patterns applied:** —
- **Depends on:** T135.4

### Subtasks
#### T137.1.1: Vendored htmx with a pinned checksum
- **What:** the file matches the published 2.0.11 tarball, and the test pins its SHA-256.
- **Unit test:** `htmx_checksum_test.go` fails if the file changes.
- **Other validation:** the discovery records the tarball's npm `integrity` value and the computed SHA-256, and they agree. It also records a known-advisory check for htmx 2.0.11 with its date and source.

#### T137.1.2: Behavior under the strict CSP
- **What:** htmx polling (`hx-trigger="every 15s"`), `hx-get` swaps, `hx-post` with a hidden CSRF field, and the `<meta name="htmx-config">` settings from TECH-SPEC all work under the F73-AC3 CSP, with no violation report.
- **Unit test:** not applicable (discovery). The browser test is the check.
- **Other validation:** `go test -tags browser ./test/browser/...` in Chrome, plus a manual check in Firefox, shows each case working and zero CSP violations, recorded in the discovery's Log. If any htmx feature needs `unsafe-inline` or `unsafe-eval`, the discovery records that the feature is not used.

---

## P138 · Go server live on EKS-D in place of the front, and the Cognito discovery (Kafka3O-Gateway deploy + Kafka3O-UI)

## T138.1: TLS certificate for the pod listener
- **Status:** [x] IMPLEMENTED (Kafka3O-Gateway ee90be9)
- **Validated live 2026-12-26 on eksd-01:** the first run created `kafka3o-ui-tls`, the second changed nothing (same `resourceVersion`); SANs are the four Service names and `kafka3o.duckdns.org`; `serverAuth` only, `CA:FALSE`, 365 days (until 2027-12-26); the CA key is only in `~/kafka3o-ui-ca` (0700/0600) on the node.
- **Done so far (2026-12-25):** `prepare-ui-tls.sh` and the README / NEW-ENVIRONMENT changes, pushed in Kafka3O-Gateway `ee90be9`. Checked against a stand-in kubectl that stores Secrets as files: the first run creates `kafka3o-ui-tls` (`kubernetes.io/tls`; `tls.crt`, `tls.key`, `ca.crt`), and the second prints "already exists; nothing changed" with the same resourceVersion and certificate. `openssl x509 -text`: ECDSA P-256, `TLS Web Server Authentication` only, `CA:FALSE`, 365 days, SANs = the four `kafka3o-ui` Service names plus each `kafka3o-front-public` host, lowercased. The CA key is not in the Secret. A non-`https://host[:port]` origin, or a CA folder holding only part of a CA, stops the script with nothing created. `kafka3o-ui` served the issued pair: `openssl s_client -verify_hostname` gives 0 (ok) for the public name and the Service name, and a hostname mismatch for any other name; HSTS is sent over TLS. Left for the live run: the Other validation on the real Secret (two runs, same `resourceVersion`).
- **Behaviors covered:** F73-B8 (TLS on the pod IP; user decision 2026-12-25)
- **Files to create:** Kafka3O-Gateway `deploy/kubernetes/secured-test/prepare-ui-tls.sh`
- **Files to alter:** Kafka3O-Gateway `deploy/kubernetes/secured-test/README.md`, `NEW-ENVIRONMENT.md` (reverse proxy must connect with HTTPS and verify the UI CA)
- **Methods/interfaces to define:** none (script)
- **Patterns applied:** Single Responsibility (the script only creates the Secret and prints the CA path)
- **Depends on:** —

### Subtasks
#### T138.1.1: Secret `kafka3o-ui-tls`
- **What:** the script creates a dedicated CA, which never leaves the node, and an ECDSA P-256 server certificate for the Service DNS names and the public host names in `kafka3o-front-public`. It stores them as Secret `kafka3o-ui-tls` only if absent; an existing Secret is never overwritten. It prints where the CA certificate (not the key) is, for the reverse proxy.
- **Unit test:** not unit-testable (shell). Covered by the other validation.
- **Other validation:** running it twice leaves the first Secret unchanged (same `resourceVersion`). `openssl x509 -noout -text` on the issued certificate shows the expected SANs, `serverAuth` only, and a lifetime of at most 397 days. The CA key is not in the Secret.

## T138.2: Deployment uses `kafka3o-ui`
- **Status:** [B] BLOCKED
- **Blocked by:** T134.3 (signed-in demo), and the user changing the nginx reverse proxy to verified HTTPS at the same time, because the NodePort stops accepting plain HTTP.
- **Behaviors covered:** F73-B1, F73-B3, F73-B8, F73-B10 live
- **Files to create:** Kafka3O-UI `deploy/Dockerfile` (`golang:1.26.12` build, `gcr.io/distroless/static-debian12:nonroot` runtime, read-only root filesystem, non-root)
- **Files to alter:** Kafka3O-Gateway `deploy/kubernetes/secured-test/deployment.yaml`, `service.yaml`, `deploy.sh`, `README.md`, `NEW-ENVIRONMENT.md`:
  - `deployment.yaml`: the `front` container becomes `ui`, running `kafka3o-ui` with `KAFKA3O_UI_LISTEN=127.0.0.1:5173`, `KAFKA3O_UI_TLS_LISTEN=:5443` with the Secret's files, `KAFKA3O_UI_CONSOLE_ORIGIN=https://127.0.0.1:8443`, `KAFKA3O_UI_CONSOLE_CA_FILE=/run/pki-ca/ca.crt`, `KAFKA3O_UI_PUBLIC_ORIGINS` from `kafka3o-front-public`, and `KAFKA3O_UI_REACT_DIR=/srv/kafka3o-ui`. It runs with `readOnlyRootFilesystem`, `runAsNonRoot` and all capabilities dropped.
  - `service.yaml`: targets port 5443 (TLS); plain HTTP is no longer reachable from outside the pod.
  - `deploy.sh`: builds `kafka3o-ui` from the UI repo with Go 1.26.12 and stops building `front`. The React build step stays until M32.
- **Methods/interfaces to define:** none
- **Patterns applied:** none (deployment)
- **Depends on:** T136.3, T138.1, T134.3
- **Found in T138.1 (2026-12-25):** `http.Server` writes its own errors (for example `http: TLS handshake error from <ip:port>: EOF`) as plain text to stderr, outside the JSON log. Set `ErrorLog` in `internal/server/new_server.go` to the slog logger before this goes live (a file not listed here; to confirm with the user).

### Subtasks
#### T138.2.1: Deploy
- **What:** deploy with `deploy.sh`. `rollback.sh` still restores the saved deployment, whose front binary stays on the node.
- **Unit test:** not applicable (deployment). The server's behavior is covered by P135–P136.
- **Other validation:** `kubectl rollout status` succeeds. Over the port-forward, `curl -sI http://localhost:5173/` shows the F73-AC3 headers without HSTS. From the node, `curl --cacert <ui-ca> -sI https://<node>:30573/` shows them with HSTS, and plain `http://<node>:30573/` fails. An unknown Host returns 421.

#### T138.2.2: Image and scan
- **What:** build the image on EKS-D with Kaniko, as for the Gateway, and scan it.
- **Unit test:** not applicable.
- **Other validation:** Trivy shows 0 critical or high findings, recorded with its version and date in TECH-SPEC. `go version -m` on the binary shows `go1.26.12` and the module list matches `go.mod`.

## T138.3: Live demo and removal of the old front
- **Status:** [B] BLOCKED
- **Blocked by:** T138.2.
- **Behaviors covered:** F73-AC1 (React pages unchanged behind Go), F73-AC3, F73-AC7, F73-AC8, F73-AC10 live
- **Files to create:** —
- **Files to alter:** Kafka3O-Gateway: delete `deploy/kubernetes/secured-test/front/` (its tests were ported in T135.2 and T136). Kafka3O-UI `spec/phases/138-go-server-live.md` (review), `spec/ROADMAP.md` (M26 status)
- **Methods/interfaces to define:** none
- **Patterns applied:** none
- **Depends on:** T138.2, T137.1

### Subtasks
#### T138.3.1: React UI behind the Go server
- **What:** the P138 demo, run in a real browser.
- **Unit test:** none (live demo).
- **Other validation:**
  - Local admin, Cognito admin and Cognito viewer can each sign in and out.
  - Both clusters' pages load, and a message link opens its record.
  - On Kafka B, emergency mode can be enabled and ended, and a change works only while it is on.
  - The browser console shows no CSP violations.
  - The `ui` container's log has one line per request, with no query strings or cookies.
  - The results go in the phase review.

#### T138.3.2: Old front removed
- **What:** delete the front's source from the Gateway repository once T138.3.1 passes.
- **Unit test:** `go test ./...` in Kafka3O-Gateway passes without the front package (apart from the known Windows tests).
- **Other validation:** `grep -rn "kafka3o-secured-front" Kafka3O-Gateway` finds only the rollback notes.

## T138.4: Discovery `go-console-cognito-flow`
- **Status:** [B] BLOCKED
- **Blocked by:** T138.2 (the Go server live on EKS-D); it also needs a Cognito test user signed in by the user in the browser.
- **Behaviors covered:** prepares F27-B2, F72-B3 and TECH-SPEC security design item 5 for M27/M30
- **Files to create:** `spec/discovery/go-console-cognito-flow.md`
- **Files to alter:** `spec/TECH-SPEC.md` (the Cognito recipe for server-side navigation, per the findings)
- **Methods/interfaces to define:** none (probes only)
- **Patterns applied:** —
- **Depends on:** T138.2 (needs the Go server live on EKS-D); must be done before any Cognito page is ported in M27

### Subtasks
#### T138.4.1: Server-side Cognito sequence
- **What:** with the real test User Pool, establish how a top-level navigation can call the Console's marker, start and callback routes (`POST /api/session/browser`, `/api/session/cognito/start`, `/api/session/cognito/callback`, and the emergency equivalents) from the server with the browser's cookies. Probe these cases: a first visit with no marker; two tabs starting at once; cancelling at Cognito; replaying a callback; a different Cognito user on emergency re-authentication.
- **Unit test:** not applicable (discovery).
- **Other validation:** the discovery's Log records each probe and its outcome, with codes, cookies and tokens redacted. The Recipe gives a fail-closed sequence, or the discovery records that it can't be done safely, and the user decides before M27.
