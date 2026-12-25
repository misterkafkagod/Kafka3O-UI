# P133 · F72 — Emergency mode live on EKS-D
- **Milestone:** M25
- **Covers:** F72-AC1–AC6 live
- **Status:** Planned

## Demo
1. The P130–P132 demos pass at `http://localhost:5173` with the local admin and the Cognito test admin.
2. The Cognito viewer sees the label and a disabled button; a direct API change on Kafka B is refused.

## Tasks
- [ ] **T133.1 Deploy** — the Console binary and UI bundle on eksd-01 (schema 14 migration on the data volume, with a backup of the database first).
- [ ] **T133.2 Live demo** — run the demos in a real browser and record the results here.

## Review
- **2026-12-25:** T133.1 is in effect done: the pod running since 2026-12-07 has a Console binary (2026-12-06) with emergency mode, and the database has been on schema 14 since M25 (P131 and P132 were verified live on it). T133.2 is still open: the demos have not been re-run on the current build. They will run together with T134.3's demo on the Go 1.26.12 build, which is blocked on the node's SSH host key and the demo credentials (see TASKS.md T134.3).
