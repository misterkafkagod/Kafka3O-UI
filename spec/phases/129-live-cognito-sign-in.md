# P129 · F27-B2 — Live Cognito sign-in through the forwarded front
- **Milestone:** M24
- **Covers:** live F27-AC2, F27-AC3, F28-AC3 (group refresh)
- **Discovery:** [Cognito fixture](../discovery/cognito-user-pool-fixture.md)
- **Status:** Done

## Demo
1. Open `http://localhost:5173`: the sign-in card offers local sign-in and "Sign in with Cognito".
2. Sign in with Cognito as a pool user in `kafka3o-viewers`: the managed login returns to `/auth/cognito/callback` and the console shows the user signed in, with no access until a mapping exists.
3. As the local admin, map `kafka3o-viewers` to global VIEWER: the Cognito user now reads clusters and cannot produce.
4. Remove the user from `kafka3o-viewers` in Cognito: within five minutes the user loses access (verified refresh), without disabling local sign-in.
5. Sign out: the Console session ends, the browser visits the Cognito logout and returns to `http://localhost:5173/`; the audit shows each step.

## Tasks
- [x] **T129.1 Browser-facing return origin** — Covers: F27-AC2
  - Files: Kafka3O-Gateway `cmd/console/cognito_return_origin.go` (new), `cmd/console/cognito_return_origin_test.go` (new), `cmd/console/load_cognito_config.go`, `deploy/kubernetes/secured-test/deployment.yaml`, `deploy/kubernetes/secured-test/README.md`
  - Do: `KAFKA3O_CONSOLE_PUBLIC_ORIGIN` (default the Console origin) sets the Cognito callback and sign-out return; HTTPS, or HTTP only on localhost/loopback; no path, query, fragment or user info. The EKS-D deployment sets it to `http://localhost:5173` and reads the Cognito settings from the optional Secret `kafka3o-console-cognito`.
  - Done when: `go test ./cmd/console/` passes, including the public-origin tests.
- [x] **T129.2 Configure the pool and the Secret**
  - Do: the user registers `http://localhost:5173/auth/cognito/callback` and `http://localhost:5173/` on the app client; the Secret holds the issuer, client, endpoints and secret, plus two independent random 32-byte keys generated in the cluster and never printed.
  - Done when: the Console logs "Cognito sign-in available" and `GET /api/session/cognito` reports it available.
  - Done 2026-11-28: callback and sign-out URLs added to the app client with every other setting carried over; the Secret was filled from the AWS CLI without displaying the client secret. The first deploy found that the Cognito package accepted only HTTPS callbacks (`invalid Cognito authorization attempt configuration`); `validCallbackURL` now also accepts HTTP on localhost/loopback, with a test that builds the services. `kafka3o-viewers` → VIEWER and `kafka3o-admins` → ADMIN on all clusters; "Sign in with Cognito" reaches the managed login with the `localhost:5173` callback, `openid` and PKCE S256.
- [x] **T129.3 Live demo** — the Demo above passes on EKS-D in a real browser; the review records what was and was not verified (refresh-token rotation, MFA).
  - Done 2026-11-28 with headless Edge through `localhost:5173`, two pool users (`kafka3o-test-admin@` in `kafka3o-admins`, `kafka3o-test-viewer@` in `kafka3o-viewers`); the mappings were made by the local admin before the demo, so step 2's "no access until a mapping exists" was not re-run.

## Review
- **Verified live (2026-11-28):**
  - Viewer: both clusters listed with `effectiveRole` VIEWER; topic list 200; topic create 403, audited `denied:insufficient_role`.
  - Admin: ADMIN on both clusters; a topic on Kafka A created (201) and deleted (202), each audited attempted → confirmed.
  - Group removal: the viewer, still signed in, kept access until the refresh at +301 s (`console.cognito.refresh` succeeded), then `/api/clusters` returned no clusters and Gateway calls were denied. Local sign-in kept working.
  - Sign-out: the browser went through the Cognito `/logout` and back to `http://localhost:5173/`; `/api/session` then returned 401, and signing in again asked Cognito for the password.
  - Audit: every authorize, callback, exchange, session, refresh, denial and logout is in the trail.
- **Not verified:** MFA (off in the pool); refresh-token rotation (the refresh succeeded, but whether the token was rotated was not inspected); a Production write by a Cognito ADMIN, which needs a change reason.
- **Findings:**
  - Every Cognito user is shown as "cognito-user"; the email address is not used as the display name.
  - Cognito ADMIN sees the audit log but not account and access administration, which stays with local global ADMIN only, as designed.
  - A Cognito user without access sees "No gateways configured. Add your gateways to /config.json", which is wrong for that case.
