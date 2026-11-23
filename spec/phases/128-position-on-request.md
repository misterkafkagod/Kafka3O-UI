# P128 · F69-B2 — Starting position only on request
- **Milestone:** M23
- **Covers:** F69-AC3
- **Discovery:** —
- **Status:** Planned

## Demo
1. Open Kafka A's `kafka3o-m10-verify` Messages tab.
2. Expect only "Start from a position" (unchecked) and "Search messages" above the results, and no partition or offset fields.
3. Check "Start from a position": one row shows Partition, Start from (Offset), Offset, Read messages and Latest messages. Read partition 0 from offset 0 and expect those records in offset order.
4. Uncheck it: the row disappears and the latest messages are shown again. "Search messages" hides the checkbox.

## Tasks
- [ ] **T128.1 Position row behind a checkbox** — Covers: F69-AC3
  - Files: src/components/ReadTopicMessagesForm.tsx, src/components/ReadTopicMessagesForm.module.css (new), src/components/ReadTopicMessagesForm.test.tsx, src/pages/TopicMessagesPage.tsx, src/pages/TopicMessagesPage.module.css, src/pages/TopicPage.test.tsx
  - Do: `ReadTopicMessagesForm` starts with an unchecked "Start from a position" checkbox and no form. Checked, one wrapping row: Partition, a "Start from" select (Offset, Timestamp) replacing the radio buttons, the matching number field, Read messages and Latest messages; submission is unchanged. Unchecking calls `onReadLatest`. The page drops the explanatory sentences and puts the form and the "Search messages" toggle in one toolbar row; search mode shows only the toggle.
  - Done when: `npx vitest run src/components/ReadTopicMessagesForm.test.tsx src/pages/TopicPage.test.tsx` passes, covering the hidden start, offset and timestamp reads after checking, and unchecking back to latest; then `npm test` and `npm run build` pass.

## Review
