# P134 · M26 — Console and Gateway on Go 1.26.12 with no called vulnerabilities
- **Milestone:** M26
- **Covers:** M26 goal (Go version, module fixes); regression of F27, F29, F72
- **Status:** Planned

## Demo
1. `govulncheck -test -tags integration ./...` on the Gateway reports 0 called vulnerabilities on Go 1.26.12.
2. On EKS-D the `console` and `gateway` binaries report `go1.26.12`; local admin and Cognito admin sign in, both clusters read, and a Kafka B change is refused without emergency mode and allowed with it.

## Tasks
T134.1–T134.3 in [TASKS.md](../TASKS.md); their status is kept there.

## Review
- **2026-12-26:** Deployed to eksd-01 on Go 1.26.12; pod healthy, unauthenticated checks pass (details in TASKS.md T134.3). The signed-in demo is not run yet.
