# P135 · M26 — Go console server: configuration, listeners and the security baseline
- **Milestone:** M26
- **Covers:** F73-AC3, F73-AC7, F73-AC8, F73-AC10 (transport)
- **Status:** Done (2026-12-25)

## Demo
1. `kafka3o-ui` with `KAFKA3O_UI_LISTEN=:5173` and no TLS refuses to start; with `127.0.0.1:5173` it starts and every response (including 404) carries the F73-AC3 headers.
2. A Console certificate from another CA fails with nothing sent; a request to any host but the Console is refused without dialing.
3. A forced panic shows "Something went wrong (reference …)" and the log line has the reference and no request data.
4. The README's Go pipeline runs green on a clean clone with only Go 1.26.12 installed.

## Tasks
T135.1–T135.6 in [TASKS.md](../TASKS.md); their status is kept there.

## Review
- **2026-12-25:** T135.1–T135.6 implemented and pushed (see TASKS.md). Demo 1: `KAFKA3O_UI_LISTEN=:5173` exits with "plain HTTP is allowed only on a loopback address" before opening a socket; on `127.0.0.1:5173` a 404 carries every F73-AC3 header and an unknown Host gets 421. Demo 2: covered by `TestConsoleTransportTrustsOnlyTheConfiguredCA` (another CA fails, the Console counts no request) and `TestConsoleOnlyRoundTripperRefusesOtherDestinations`. Demo 3: `TestHandlerOrderCoversPanicsWithHeadersReferenceAndLog`, and the reference appears in the page and in both log lines, with no panic value or request data. Demo 4: clean-clone pipeline run in T135.6.
- Changed while implementing: middleware order is request ID → request log → recover panic → … (so a recovered panic has its reference and its log line); `NewServer` returns an error; `config.go` came in T135.1; `NewRenderErrorPage` and `NewGetStaticFile` take injected helpers; extra one-function files `request_id_from.go`, `status_recorder.go`, `record_route.go`, `hash_static_files.go`, `escape_path_segments.go`; `.gitattributes`.
