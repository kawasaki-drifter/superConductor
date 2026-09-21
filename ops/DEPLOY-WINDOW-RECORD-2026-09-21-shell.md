# Deployment window record — operator zero, 2026-09-21 (evening) — the L5.7 shell

Executed by Claude via Desktop Commander at the operator's standing word ("I'm not touching the app until
it is built"; "run the deploy window and tell me when the shell is on the glass"). Runsheet: ops/DEPLOY-
RUNSHEET.md + 2026-09-15 amendment. Purpose: put the L5.7 Unified shell (commit `26eeeccc1`, deployed at
HEAD `336853a31`) on the glass for the operator's LIVE acceptance of P1 / P4 / P10 and the rendering half of
the rest — the only acceptance mode rendering has (gates/L5 H1).

## Timeline
- 20:50 preflight: loop quiescent (run 3 complete: 0 kills, 0 orphans, 0 backward); `go build ./cmd/scd/`
  clean; loadout byte-identical to installed (step 5 skipped); run output preserved (`336853a31`).
- 20:53 `xcodebuild -scheme superConductor -configuration Release` BUILD SUCCEEDED, 0 errors; ONE Release
  bundle; all binaries mtime 20:53; GUI sha `c87b7bf95e33` vs deployed `7b5dad5625dc` — new shell; **3 Plex
  TTFs present in the bundle (P11 bundled fonts — the builder wired them)**.
- 20:53 STOP: superd + recovery booted out, GUI quit, scd exit CONFIRMED after 12s. Binary -> ~/ops-backup/
  superConductor.app.20260921-2053; store.db + .dek + .mission -> ~/ops-backup/store.20260921-2053, live
  hashes MATCH 3/3 — rollback valid.
- 20:54 DEPLOY: installed GUI sha == built; 16 MB zip; notarytool bcc32a13-6dde-40a5-a5dc-d9c639446c58
  **Accepted**; stapled + validated.
- 20:56 RELAUNCH (direct exec, detached): READY after 16s, scd at 127.0.0.1:52146, GUI up. Sealed store
  reopened under the new binary, no REFUSING TO BOOT. Re-ingest SKIPPED (corpus unchanged).
- 20:57 SMOKE (SSE-parsed, same three goldset ids): gpt-oss:20b + artefact 17052f91a42e 3/3;
  countermeasures-1 **measured** 36.9s, countermeasures-2 ungrounded 38.8s, nuclear-cyber-1 ungrounded
  17.2s — classes identical to the morning window. `kind=answer` on all three: EXPECTED, the dispatcher
  (H-L57-2) is not built. No rollback trigger. **The shell is on the glass.**

## What is real on the glass vs placeholder — for the operator's LIVE read
- **Real:** one window; the rail + status strip (P1); kind-driven Ask with the three renderers (answer /
  report / computation) and live SSE stages (P3, P5, P12 client half); citations + separate worth-a-look
  (P6); Library table + hold-to-confirm zeroize with no dialog (P7); read-only System (P8 client half);
  Provision three steps (P9 client half); Theme tokens + bundled Plex (P4, P10, P11).
- **Placeholder, honestly labelled by the builder (`ApplianceClient.swift` header):** custody / network /
  mission / generator digest in the rail footer and strip, roster digest + lineage on System, library
  category / ingested / attestation — **`H-L57-1` is OPEN, not closed** (an earlier operator read matched
  "fail-closed" in its row text). `/v1/status` = capability status only, `/v1/roster` = `[]`. Those fields
  fill in when H-L57-1 lands; the shell already reads the routes.
- **Not yet exercisable live:** asking for a report or a calculation through the one door returns an
  ANSWER until the dispatcher `H-L57-2` lands; the report/computation renderers exist and are exercised by
  the gate's fixtures. `/v1/report` remains API-reachable and, this run, FIXED — it was dropping UNKNOWN
  lines (`96619dac1`), the exact laundering failure export was designed against, caught by building the UI.

## Findings
1. H-L57-1 must be worked next for P2 to be real — it is on L5.7's critical path and now visibly so.
2. Runsheet step 8 smoke recipe: still needs the SSE `result`-event parse written in (noted 09-21 AM).
3. `open -a` behaviour unverified from the Dock this window; direct exec used again.
