# P138 · M26 — Go server live on EKS-D in place of the front, and the Cognito discovery
- **Milestone:** M26
- **Covers:** F73-AC1, AC3, AC7, AC8, AC10 live; prepares F27-B2, F72-B3
- **Status:** Planned

## Demo
1. `http://localhost:5173` (port-forward) and `https://<node>:30573` (TLS, Secret `kafka3o-ui-tls`) serve the React UI through `kafka3o-ui`; plain HTTP is no longer reachable from outside the pod.
2. Local admin, Cognito admin and Cognito viewer sign in; both clusters, message links and Kafka B emergency mode work; no CSP violations; logs carry no query strings or cookies.
3. The image scan shows 0 critical/high; the old front's source is gone from Kafka3O-Gateway.
4. The `go-console-cognito-flow` discovery gives a fail-closed server-side recipe (or the user decides before M27).

## Tasks
T138.1–T138.4 in [TASKS.md](../TASKS.md); their status is kept there.

## Review
