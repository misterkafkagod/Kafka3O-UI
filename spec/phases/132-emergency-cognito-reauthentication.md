# P132 · F72-B3 — Confirm a Cognito ADMIN again with Cognito
- **Milestone:** M25
- **Covers:** F72-AC3
- **Status:** Done

## Demo
1. As the Cognito test admin, "Enable emergency mode" on Kafka B → reason → "Continue to Cognito" → Cognito asks for the password although its session is still active.
2. After signing in, the browser returns to Kafka B in emergency mode; the audit shows `console.emergency.enable` with method `cognito`.
3. Signing in at Cognito as a different user, or canceling, returns to Kafka B with "Identity could not be confirmed again; emergency mode is off." and the Console session unchanged.

## Tasks
- [x] **T132.1 Emergency Cognito attempt** — start with `prompt=login`, mark the attempt with the session, cluster, reason and start time.
- [x] **T132.2 Callback** — same user and fresh `auth_time` checks, enable with method `cognito`, never replace the session's tokens or groups.
- [x] **T132.3 UI** — "Continue to Cognito", return to the cluster, and the failure message.

## Review
- **Built (2026-12-03):** `POST /api/clusters/{id}/emergency/cognito/start` (CSRF, body `reason`) runs the password route's checks, then starts a bound Cognito attempt and returns its address with `prompt=login`. The started re-authentication (attempt, session, cluster, reason, start time) is kept in Console memory for the attempt's 5-minute lifetime and can be taken once; a Console restart forgets it, and the user simply starts again. The UI notes the cluster page in the tab's session storage before leaving, so the return to `/auth/cognito/callback` goes back to that page and posts the query to `POST /api/clusters/{id}/emergency/cognito/callback` instead of signing in. The callback requires the attempt to belong to this session and cluster, the verified ID token's issuer and subject to equal the session's Cognito identity, and `auth_time` ≥ start − 5 s; it then rechecks Production, ADMIN and no active mode, and enables the mode with method `cognito` (`201`, same body as the password route). The session's cookies, tokens and groups are never replaced. Every refusal is `403 reauthentication_failed`, audited, with the session left signed in.
- **Tests:** `cmd/console/emergency_cognito_test.go` covers the success path (`prompt=login`, one code exchange, session unchanged, audit `cognito/<id>`, single use) and the refusals: another user, an earlier sign-in, canceling at Cognito, another cluster, an unknown state, a viewer, a local session, a missing CSRF header. Turning off the subject, `auth_time` or cluster check makes a test fail. Unit tests cover `auth_time` parsing, the pending store, the UI client, the return note, and the banner's Cognito dialog and outcome. Go: all Console packages pass except the known Windows-only backup permission test; UI: 183 files, 671 tests pass; type-check passes.
- **Verified live on EKS-D 2026-12-03** (Console `bin/console-3aa504f0aca2`, UI bundle `d51a81759051`, headless Edge, real Cognito managed login). As `kafka3o-test-admin@example.com`: "Continue to Cognito" opened Cognito with `prompt=login`, which asked for the password although its session was active; after signing in the browser returned to `/clusters/kafka-b/topics` showing "Production · Emergency mode · 29:45 left · Reason: P132 live check" with Create topic enabled; "End emergency mode" locked it again. Signing in at Cognito as `kafka3o-test-viewer@example.com` instead returned to Kafka B with "Identity could not be confirmed again; emergency mode is off." and the admin's session still signed in. Audit: `console.emergency.enable allowed cognito/…`, `console.emergency.end allowed cognito/…`, and `console.emergency.enable denied:reauthentication_failed` with reason "P132 wrong user".
