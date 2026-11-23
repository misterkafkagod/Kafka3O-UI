# P128 · F69-B2 — Starting position only on request
- **Milestone:** M23
- **Covers:** F69-AC3
- **Discovery:** —
- **Status:** Done

## Demo
1. Open Kafka A's `kafka3o-m10-verify` Messages tab.
2. Expect only "Start from a position" (unchecked) and "Search messages" above the results, and no partition or offset fields.
3. Check "Start from a position": one row shows Partition, Start from (Offset), Offset, Read messages and Latest messages. Read partition 2 from offset 57 (its start) and expect those records in offset order.
4. Uncheck it: the row disappears and the latest messages are shown again. "Search messages" hides the checkbox.

## Tasks
- [x] **T128.1 Position row behind a checkbox** — Covers: F69-AC3
  - Files: src/components/ReadTopicMessagesForm.tsx, src/components/ReadTopicMessagesForm.module.css (new), src/components/ReadTopicMessagesForm.test.tsx, src/pages/TopicMessagesPage.tsx, src/pages/TopicMessagesPage.module.css, src/pages/TopicPage.test.tsx
  - Do: `ReadTopicMessagesForm` starts with an unchecked "Start from a position" checkbox and no form. Checked, one wrapping row: Partition, a "Start from" select (Offset, Timestamp) replacing the radio buttons, the matching number field, Read messages and Latest messages; submission is unchanged. Unchecking calls `onReadLatest`. The page drops the explanatory sentences and puts the form and the "Search messages" toggle in one toolbar row; search mode shows only the toggle.
  - Done when: `npx vitest run src/components/ReadTopicMessagesForm.test.tsx src/pages/TopicPage.test.tsx` passes, covering the hidden start, offset and timestamp reads after checking, and unchecking back to latest; then `npm test` and `npm run build` pass.

## Review
- **Demo:** passed on EKS-D (2026-11-23; same run as P127). The tab opened with "Start from a position" unchecked, no number fields and "Search messages"; checked, Partition, Start from, Offset, Read messages and Latest messages shared one line at 1440 px; partition 2 from offset 57 returned its 11 records in offset order; unchecking returned to the latest (`order-42` first); search mode hid the checkbox; no horizontal overflow at 390 px. 6/6 of the demo's P128 checks passed. The plan's "partition 0 from offset 0" was out of range (retention moved partition 0's start to 128; the Gateway correctly answered `invalid_position`), so the demo step now reads a partition from its start offset.
- **Found in the demo:** the first deploy stacked the row full width: the shell's `.shell form` / `.shell form label` rules outrank a module's `.row label`. Fixed by scoping the module rules under `.read .row` (commit 475fffe) and redeployed.
- **Vulnerability scan:** `npm audit` 0 vulnerabilities; no dependency changes.
- **Regression:** `npm test` 652 passed (5 opt-in skipped); `npm run build` passes.
- **Convention check:** one CSS module for the form; the page's old read-control styles were removed with the radio buttons.
