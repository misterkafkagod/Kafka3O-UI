# P135 · M26 — Go console server: configuration, listeners and the security baseline
- **Milestone:** M26
- **Covers:** F73-AC3, F73-AC7, F73-AC8, F73-AC10 (transport)
- **Status:** Planned

## Demo
1. `kafka3o-ui` with `KAFKA3O_UI_LISTEN=:5173` and no TLS refuses to start; with `127.0.0.1:5173` it starts and every response (including 404) carries the F73-AC3 headers.
2. A Console certificate from another CA fails with nothing sent; a request to any host but the Console is refused without dialing.
3. A forced panic shows "Something went wrong (reference …)" and the log line has the reference and no request data.
4. The README's Go pipeline runs green on a clean clone with only Go 1.26.12 installed.

## Tasks
T135.1–T135.6 in [TASKS.md](../TASKS.md); their status is kept there.

## Review
