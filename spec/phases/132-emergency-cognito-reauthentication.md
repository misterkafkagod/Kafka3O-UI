# P132 · F72-B3 — Confirm a Cognito ADMIN again with Cognito
- **Milestone:** M25
- **Covers:** F72-AC3
- **Status:** Planned

## Demo
1. As the Cognito test admin, "Enable emergency mode" on Kafka B → reason → "Continue to Cognito" → Cognito asks for the password although its session is still active.
2. After signing in, the browser returns to Kafka B in emergency mode; the audit shows `console.emergency.enable` with method `cognito`.
3. Signing in at Cognito as a different user, or canceling, returns to Kafka B with "Identity could not be confirmed again; emergency mode is off." and the Console session unchanged.

## Tasks
- [ ] **T132.1 Emergency Cognito attempt** — start with `prompt=login`, mark the attempt with the session, cluster, reason and start time.
- [ ] **T132.2 Callback** — same user and fresh `auth_time` checks, enable with method `cognito`, never replace the session's tokens or groups.
- [ ] **T132.3 UI** — "Continue to Cognito", return to the cluster, and the failure message.

## Review
