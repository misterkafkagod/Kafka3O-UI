# P130 · F72-B4, F72-B5, F72-B6 — Emergency mode on the server for local accounts
- **Milestone:** M25
- **Covers:** F72-AC2 (server), F72-AC4 (server), F72-AC5, F72-AC6
- **Status:** Done

## Demo
1. As the local admin, `POST /api/clusters/kafka-b/emergency` with a reason and the password → `201` with `expiresAt` 30 minutes later; `GET /api/clusters` shows it on Kafka B only.
2. Create a topic on Kafka B through the Console → `201`; the audit shows `console.emergency.enable` with the reason and the topic create with the same reason.
3. `DELETE /api/clusters/kafka-b/emergency` → `204`; a topic create on Kafka B → `403` "Not permitted: emergency_mode_required", with no Kafka call.
4. A wrong password → `403 authentication_failed`, the session stays signed in, and the audit shows the failure.
5. On Kafka A (Non-production), enabling → `409 not_production`; changes there work as before.

## Tasks
- [x] **T130.1 Policy denial** — Covers: F72-AC5
  - Files: Kafka3O-Gateway `internal/authorization/policy.go`, `evaluate_policy.go`, `evaluate_policy_test.go`
  - Do: `DenialEmergencyRequired = "emergency_mode_required"` replaces `DenialReasonRequired` for a Production ADMIN mutation without a reason.
  - Done when: `go test ./internal/authorization/` passes.
- [x] **T130.2 Store** — Covers: F72-AC4, F72-AC6
  - Files: Kafka3O-Gateway `internal/console/emergency/` (new: types, lifetime, errors), `internal/console/storage/migrate_database.go` (schema 14), `enable_emergency_mode.go`, `end_emergency_mode.go`, `active_emergency_mode.go`, `active_emergency_modes.go` (new) and tests
  - Do: enable inserts the mode and its audit event in one transaction, refusing an ended session and an already-active mode; end sets `ended_at_ns` and audits; lookups return only active modes of valid sessions.
  - Done when: storage tests cover enable, double enable, end, expiry at exactly 30 minutes, another session and another cluster.
- [x] **T130.3 Decision uses the mode** — Covers: F72-AC5, F72-AC6
  - Files: Kafka3O-Gateway `internal/console/delegation/delegation.go`, `consume_delegation.go` and tests, `cmd/console/new_policy_handler.go`
  - Do: the consume step reads the active mode for the delegation's session and cluster at decision time and passes its reason to the policy; the decision's audit reason is the emergency reason.
  - Done when: tests show a Production create allowed with an active mode, denied `emergency_mode_required` without one, after its end and after expiry, and denied for another session.
- [x] **T130.4 API** — Covers: F72-AC2 (server), F72-AC4, F72-AC5
  - Files: Kafka3O-Gateway `internal/console/httpapi/enable_emergency_mode.go` (new; routes), `start_emergency_mode.go`, `stop_emergency_mode.go` (new handlers), `list_authorized_clusters.go`, `forward_gateway_request.go`, tests, `cmd/console/new_session_handler.go`
  - Do: the routes and checks in TECH-SPEC M25; `GET /api/clusters` carries `emergency`; the forwarder rejects `X-Kafka3O-Change-Reason`.
  - Done when: handler tests cover every response code in TECH-SPEC M25 and `go test ./...` passes (apart from the known Windows-only permission tests).

## Review
- **Verified 2026-11-29 (tests, not yet live):** `TestSecuredForwardingEndToEnd` drives the real Console API, forwarder and policy listener against secured Gateway handlers. A Production ADMIN change is refused with `emergency_mode_required` and no Kafka call. The per-change reason header is refused with 400. A wrong password (403 `authentication_failed`), an OPERATOR (403 `production_admin_required`), Non-production (409), an unknown cluster (404) and an invalid reason (400) are each refused. Enabling returns 201, a second enable returns 409, and `GET /api/clusters` shows the mode on prod and `null` on dev. In emergency mode the ADMIN's change reaches Kafka and the OPERATOR's does not. Ending returns 204, a second end returns 404, and the next change is refused again. The audit holds exactly one enable, one end and both denials, and the allowed change carries the emergency reason.
- Storage tests: an active mode applies only to its session and cluster; a change one second before the 30 minutes is allowed and at 30 minutes is refused; a revoked session has no modes and cannot enable one; a mode longer than 30 minutes is rejected.
- `go test ./...` passes apart from the known Windows-only permission tests (`TestBackupsAreConsistentSnapshotsWithRetention`, `TestLoadServiceIdentityChecksKeyCertificateAndURI`, `TestServicePKIScriptProducesIdentitiesTheLoadersAccept`), which fail without these changes too.
- Not yet covered: a Cognito session gets `400 cognito_reauthentication_required` (no handler test; P132 replaces it), and the throttled password path (429) is shared with change-password and not retested here.
