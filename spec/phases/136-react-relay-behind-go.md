# P136 · M26 — React build and Console API relay behind the Go server
- **Milestone:** M26
- **Covers:** F73-AC1 (route table), F73-AC3 (React pages), F73-AC10
- **Status:** Done (2026-12-25)

## Demo
1. Locally, against a fake Console, every React route loads from the Go server under the F73-AC3 CSP with no violations, and `/api/*` reaches only the Console with `Origin` rewritten.
2. The front's existing test cases pass against the Go server.

## Tasks
T136.1–T136.3 in [TASKS.md](../TASKS.md); their status is kept there.

## Review
- **2026-12-25:** Demo 1 — locally against a fake TLS Console, every React route loaded from `kafka3o-ui` in headless Edge under the F73-AC3 CSP with 0 violations (negative control: 2), and `/api/*` reached only the Console with `Origin` rewritten and `Authorization` removed. Demo 2 — the front's test cases pass against the Go server. Live behind the real Console comes in P138.
- Found while doing this: T135.1's `Listen` could return before every server goroutine finished; fixed and re-validated (TASKS.md T135.1 rewrite notes).
