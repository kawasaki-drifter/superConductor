# Deploy window — 2026-09-22 16:35 — L5.7 shell, R3 (persistence + worth-a-look + dispatcher)

At HEAD `7fd62c84d` (shell work `b5dba5d0a`..`8587ee9b1`). Notarytool **Accepted**, stapled, store reused,
READY 16s @ 127.0.0.1:54610. Deployed scd sha `d83bffb4` == built — running binary IS the new code.

## For the operator's LIVE read
- **R3-2 persistence (BUILT):** `Shell` holds `@StateObject askModel = AskModel()` above the swapped
  content. Switch to Library and back — question / answer / scroll should survive. **This is
  session-persistence only; the CONVERSATION (multi-turn "what calibre does IT fire") is L3.7, still
  queued — NOT in this build.**
- **R3-1 worth-a-look opens the DOCUMENT (BUILT):** `/v1/worthalook` rows now carry `doc_id`
  (`resolveWorthALookDocID`, `omitempty` — a row about an ungrounded answer / computation legitimately has
  none and is not served with a guessed one); AskView navigates to that document. Citations too.
- **H-L57-2 dispatcher (gated CLOSED; LIVE BEHAVIOUR UNCONFIRMED):** a document-shaped smoke ("Draft a
  brief on the countermeasures programme…") returned `kind=answer`, not `report`, in 194s; the
  question-shaped control returned `answer` in 14s. Either the conservative default (spec: default to
  answer when unsure) is too eager, or the classifier does not trip on "draft a brief". **Operator to
  test in the UI: ask for a report and see if it renders as one. If it always answers, file R3-3
  (dispatcher too conservative / not routing live) — a gate-green-but-not-live gap.** The 194s latency on
  the document-shaped ask is also unexplained and worth watching.

## Rollback
Binary + store -> ~/ops-backup/*.20260922-1635, sums valid.
