# P136 · M26 — React build and Console API relay behind the Go server
- **Milestone:** M26
- **Covers:** F73-AC1 (route table), F73-AC3 (React pages), F73-AC10
- **Status:** Planned

## Demo
1. Locally, against a fake Console, every React route loads from the Go server under the F73-AC3 CSP with no violations, and `/api/*` reaches only the Console with `Origin` rewritten.
2. The front's existing test cases pass against the Go server.

## Tasks
T136.1–T136.3 in [TASKS.md](../TASKS.md); their status is kept there.

## Review
