# P127 · F69-B1 — Records lead with key, value and headers
- **Milestone:** M23
- **Covers:** F69-AC1, F69-AC2
- **Discovery:** —
- **Status:** Done

## Demo
1. Produce to Kafka A's `kafka3o-m10-verify` a record with key `order-42`, value `{"id":42,"status":"PAID"}` and header `source=checkout`, then open its Messages tab.
2. Expect the result row to read `order-42`, then `{"id":42,"status":"PAID"}`, then a muted `p<partition> · <offset> · <time>` line.
3. Expect the inspector to show Key `order-42`, Value as text, Headers (1) with `source` / `checkout`, and one line with Partition, Offset and Timestamp beside the message link.
4. Choose JSON: the value is formatted. Choose Base64: key, value and header value show the raw base64.

## Tasks
- [x] **T127.1 Decoded key, value and header text** — Covers: F69-AC1, F69-AC2
  - Files: src/messages/displayMessageBytes.ts (new), src/messages/displayMessageBytes.test.ts (new), src/messages/previewMessageBytes.ts (new), src/messages/previewMessageBytes.test.ts (new)
  - Do: `displayMessageBytes(base64 | null, "text" | "base64")` returns "(null)", "(empty)", the UTF-8 text or the base64 unchanged (reusing `formatMessageValue`). `previewMessageBytes(base64 | null)` is the text form with whitespace runs collapsed to one space and cut to 160 characters plus "…".
  - Done when: `npx vitest run src/messages` passes, covering null, empty, UTF-8, base64, whitespace and the 160-character cut.
- [x] **T127.2 Result rows and inspector layout** — Covers: F69-AC1, F69-AC2
  - Files: src/components/MessageResultList.tsx, src/components/MessageInspector.tsx, src/components/MessageWorkspace.module.css, src/components/MessageResultList.test.tsx, src/components/MessageInspector.test.tsx, src/components/MessageWorkspace.test.tsx, src/components/SearchTopicMessages.test.tsx, src/pages/TopicPage.test.tsx
  - Do: A result button shows the key preview (strong), the value preview (one line, ellipsis) and a muted `p<partition> · <offset or "offset unavailable"> · <time>` line; its accessible name is unchanged. The inspector heading row holds the "Format" select (Text, JSON, Base64); then Key, Value (with the invalid-JSON status), Headers (N) as a name/value list or "(none)"; then a footer with the position as an inline Partition / Offset / Timestamp list and the message link. Text and JSON decode key and header values; Base64 shows them raw.
  - Done when: `npx vitest run src/components src/pages` passes, covering the row content, Text/JSON/Base64 for key, value and headers, null/empty values, unavailable offsets and the unchanged link behavior.

## Review
- **Demo:** passed on EKS-D (2026-11-23; run by Claude through the forwarded `http://localhost:5173` with headless Microsoft Edge via Playwright 1.64.1, after the user asked for the full flow and deploy). A record with key `order-42`, value `{"id":42,"status":"PAID"}` and headers `source=checkout`, `trace=9f3a2c` was produced to Kafka A's `kafka3o-m10-verify` (partition 0, offset 128). Its row read `order-42 | {"id":42,"status":"PAID"} | p0 · 128 · <time>`; the inspector showed Key `order-42`, the value, Headers (2) with `source` → `checkout`, and Partition 0 · Offset 128 · Timestamp on one line beside the message link; JSON formatted the value; Base64 showed `b3JkZXItNDI=` and `Y2hlY2tvdXQ=`. 14/14 of the demo's P127 checks passed.
- **Vulnerability scan:** `npm audit` 0 vulnerabilities; no dependency changes.
- **Regression:** `npm test` 652 passed (5 opt-in skipped); `npm run build` and `tsc --noEmit` pass. Tests that found a value's text anywhere on the page now look inside the inspector, because the row preview repeats it.
- **Convention check:** two named transforms in their own files (`displayMessageBytes`, `previewMessageBytes`); no new actions or dependencies.
