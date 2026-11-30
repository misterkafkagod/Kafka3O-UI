# P131 · F72-B1, F72-B2, F72-B4 — Emergency mode in the UI
- **Milestone:** M25
- **Covers:** F72-AC1, F72-AC2, F72-AC4
- **Status:** Done

## Demo
1. Open Kafka B (Production): every page of the cluster shows the "Production" label and "Enable emergency mode"; produce, create and delete topic, configuration, partitions, reassignment, offset reset, connector and backup actions are disabled with "Production is read-only. Enable emergency mode to make changes."
2. "Enable emergency mode" → a dialog asks for the reason and the password; Cancel sends nothing; a wrong password shows "The password is incorrect."
3. With the right password the label reads "Production · Emergency mode · 29:59 left" with "End emergency mode", and creating a topic works without any reason prompt.
4. "End emergency mode" locks the controls again; so does reaching zero, without a reload.
5. As the Cognito viewer, Kafka B shows the label and a disabled "Enable emergency mode" with "Only an ADMIN of this cluster can enable emergency mode."

## Tasks
- [x] **T131.1 Cluster emergency state** — read `emergency` from `GET /api/clusters`, keep it per cluster with a countdown, enable and end it through the Console, and drop the per-change reason prompt.
- [x] **T131.2 Label and dialog** — the label on the cluster pages and card, the enable dialog (reason, password) and the end button.
- [x] **T131.3 Lock the change controls** — every control listed in F72-AC1 is disabled on Production without emergency mode, with the explanation.

## Review
- **Verified live on EKS-D 2026-11-29** (Console `bin/console-83093522831f`, UI bundle `93ab8af3b6dd`, headless Edge at `http://localhost:5173`). As the local admin on Kafka B: "Production" label and read-only notice; Create topic disabled; a wrong password shows "The password is incorrect."; the right one gives "Production · Emergency mode · 29:54 left · Reason: M25 live check"; a topic was created and deleted (the delete confirmation still appears); "End emergency mode" locks Create topic again. As the Cognito viewer: the button is disabled with "Only an ADMIN of this cluster can enable emergency mode.", and a direct `POST /api/clusters/kafka-b/emergency` returns 403 `production_admin_required`.
- Found live: disabled buttons looked enabled (no `:disabled` style anywhere); `styles.css` now dims every disabled control.
- User request 2026-11-30: the banner sits right below the app header and is as wide and as tall. The app shell provides an `EnvironmentBannerSlot` after the header and `ClusterChangeAccess` renders into it through a portal, so the change lock still wraps the page. Emergency mode's heavier edge is an inset shadow, not a thicker border, so the height does not change. Verified live (UI bundle `b2234bad4a10`): header and banner both 1216×71 at 1440 px and 846×71 at 900 px, locked and in emergency mode.
- Unit tests: `ClusterChangeAccess.test.tsx` covers the lock, the dialog's validation, a wrong password, the countdown locking at zero, ending, and ADMIN-only. Full suite: 181 files, 659 tests pass; type-check passes.
- Follow-up: `ProductionChangeCanceled` and the "change-canceled" error kind can no longer occur (the per-change prompt is gone); remove them in a cleanup. A Cognito ADMIN sees "Signing in again with Cognito is not available yet." until P132.
