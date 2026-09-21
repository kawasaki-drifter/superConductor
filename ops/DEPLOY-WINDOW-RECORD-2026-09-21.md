# Deployment window record — operator zero, 2026-09-21

Executed by Claude via Desktop Commander at the operator's word ("I want the latest build"), operator
present. Runsheet: ops/DEPLOY-RUNSHEET.md incl. the 2026-09-15 amendment (quit the GUI after bootout).
Purpose: put HEAD `1b6cbdc97` (the recent grounding work — SUP-2 / 24GROUND-P37, G-SBL, G-SBLF) in the
operator's hands for dogfood, replacing the 2026-09-16 build.

## Timeline
- 12:13 preflight: conductor loop quiescent; `go build ./cmd/scd/` clean at HEAD; loadout
  `ops/loadout-champion-merged.json` byte-identical to the installed one (step 5 skipped);
  `xcodebuild -scheme superConductor -configuration Release` BUILD SUCCEEDED, 0 errors.
- 12:13 freshness check (the 2026-08-27 stale-DerivedData lesson): exactly one Release bundle; all four
  binaries mtime 12:13 today; scd sha `0a25d22b…` vs deployed `7eed88d8…` — genuinely new code; signed
  TeamIdentifier 2Y3P7V649D.
- 12:13 STOP: superd + recovery booted out, GUI quit (amendment), scd exit CONFIRMED after 1s (sealed
  shutdown). Binary -> ~/ops-backup/superConductor.app.20260921-1213; store.db + .dek + .mission ->
  ~/ops-backup/store.20260921-1213 with SHA256SUMS, live hashes MATCH 3/3 — rollback path valid.
- 12:14 DEPLOY: /Applications replaced; installed scd sha == built sha; zipped 16 MB; notarytool
  submission 0f67a039-87bf-4087-a50b-eaede9baab5b — **Accepted**; stapled and validated.
- 12:15 RELAUNCH (direct exec of the GUI binary, detached — `open -a` was silently exiting while the
  backend was resident, see Findings 2): READY after 16s, scd serving at 127.0.0.1:58742; sealed store
  reopened under the new binary with no REFUSING TO BOOT, as the SE-custody note predicts for a
  binary-only swap. Step 7 re-ingest SKIPPED: corpus unchanged, store intact.
- 12:16 SMOKE vs the same three goldset ids as 2026-09-10: producer.model=gpt-oss:20b and artefact
  17052f91a42e echoed 3/3. countermeasures-1: **measured**, gold $25M, 28.0s (Sep 10: measured, 39.6s).
  countermeasures-2: ungrounded (Sep 10: ungrounded, known P32 FalseRefused class), 41.5s.
  nuclear-cyber-1: ungrounded, 21.9s (Sep 10: measured — the documented flapper; within its known flap).
  No rollback trigger. Dogfood open on the latest build.

## Findings
1. **`/v1/ask` now streams server-sent events** (stages retrieved -> drafted -> attributed ->
   adjudication -> guard -> result). The runsheet's step-8 smoke (`json.load` of the body) breaks on
   this; the smoke here parsed the `result` event. The runsheet's recipe should be updated to the SSE
   shape before the next window. This is a real API change since 2026-09-10, not a fault.
2. **`open -a superConductor` / `open <bundle>` silently exits when the launchd-managed backend is
   already resident** (observed 4x on 2026-09-21 before this window; no crash report, no log). Direct
   exec of `Contents/MacOS/superConductor` launches and stays up. Not yet reproduced from the Dock;
   filed as dogfood docket friction #2 — if Dock launch also fails for the operator it is a real L5.1
   chrome finding.
3. Smoke latency improved on the measured case (39.6s -> 28.0s); single-run, not a claim.
