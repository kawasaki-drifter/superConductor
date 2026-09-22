# Deployment window record — operator zero, 2026-09-22 — the L5.7 shell, ROUND 2 (canvas fidelity)

Executed by Claude via Desktop Commander at the operator's standing word (round-2 rebuild after his LIVE
read "the demo surfaces were more featured, stuff like Worth a Look"). Runsheet: ops/DEPLOY-RUNSHEET.md +
amendment. Deployed the round-2 shell (builder `3b411ff01`, at HEAD `d712e70b2`).

## Timeline
- 07:32 preflight: loop quiescent; go build ./cmd/scd/ clean; run output preserved (`d712e70b2`).
- 07:34 xcodebuild Release BUILD SUCCEEDED, 0 errors; GUI sha `6c525dd6a35e` vs deployed `c87b7bf95e33` —
  new; 3 Plex TTFs in bundle.
- 07:34 STOP: booted out, GUI quit, scd exit confirmed 12s. Binary + store backed up (20260922-0734),
  rollback valid.
- 07:35 DEPLOY: installed; notarytool **Accepted**; stapled + validated.
- 07:36 RELAUNCH: READY 16s, scd at 127.0.0.1:63811, GUI up, sealed store reopened clean, no re-ingest.

## Round 2 — what the builder delivered (`3b411ff01`, 766 insertions / 9 SwiftUI files), for the LIVE read
- **P6 Worth-a-look** now rendered (was fetched-but-not-drawn): AskView (24 refs).
- **P5 stage strip** now drawn from the `.stage` events (12).
- "Grounded in N passages · N s" result header + envelope id (9); **citation excerpts** resolved from
  library `text` (7); **three-class legend** (9); provenance note.
- **Library**: totals row, filter, provenance column (LibraryIndex/Navigation added, 36+23 lines).
- **System**: four cards + **Loadout table** frame + integrity panel (roster 38; `/v1/roster` still `[]` →
  honest placeholder row per H-L57-1).
- **Provision**: three step cards + go-dark band (246-line rewrite).
- Round-1 structure kept; hold-to-confirm zeroize unchanged.

## Still owed (unchanged by round 2; visible to the operator)
- **H-L57-1** OPEN: custody / network / mission / generator-digest values; roster digest+lineage; library
  attestation verdicts — labelled placeholders, frames now exist.
- **H-L57-2** OPEN: report/compute through the one door still returns `answer`; renderers exist,
  fixture-exercised only.
- The interrupted scan-destination mutant sweep that BLOCKED every commit for most of this run was
  repaired by the operator earlier (3 files restored to HEAD, orphaned marker cleared) — the run's UI work
  had already committed at `3b411ff01` BEFORE the block, so nothing was lost; later arcs showed `none
  [dirty:N]` because the block held from that point.

## Findings
1. **The exam-residue block silently cost this run its back half** — arcs after the interrupted sweep
   committed nothing (`none [dirty:9→13]`). The hardened driver flags orphans and backward-HEAD but does
   NOT surface "guard-commit has been refusing every commit for N arcs". Worth a driver signal: if K
   consecutive sessions commit nothing AND the tree is dirty-and-growing, halt and report rather than burn
   the run. Filed as a driver finding.
2. Runsheet SSE smoke recipe still owed (noted twice prior).
