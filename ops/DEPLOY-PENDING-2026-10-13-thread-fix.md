# Deploy PENDING — the thread-memory fix (24THREAD-P1), from plain main — built 2026-10-13 10:45 — INSTALLED 20:09–20:12 on the operator's sentence (see `ops/DEPLOY-WINDOW-RECORD-2026-10-13-thread-fix.md`)

Written by the operator's session hand. The appliance runs the 07:45 bundle (`f36a4f745`,
`ops/DEPLOY-WINDOW-RECORD-2026-10-13-thread.md`). Installing needs the operator's own sentence.

## What is built
- Branch `release/l37-thread-fix-1013` at `7da49d359` = **plain main**, nothing reverted, nothing switched off.
- Bundle: `/private/tmp/sc-release/dd-l37b/Build/Products/Release/superConductor.app`, Developer ID signed
  (Team 2Y3P7V649D), `codesign --verify --deep --strict` ok. sha256 (first 16) at 10:45:54: superConductor
  `90aef072f4aff07e`, scd `5f7e69eb4006a13e`, superd `6410ea6e82610257`, superConductorRecovery
  `bc6720f267bf11ad` (`/private/tmp/sc-release/built7.sha`). /private/tmp does not survive a restart.

## What it changes for the operator, against the installed build
One thing. `git diff f36a4f745 7da49d359` over product code touches only `cmd/scd/verbs.go`,
`verbs_gate.go`, `verbs_prod.go` and `services/knowledge/store.go` (+ tests): the thread-memory fix.
- **A follow-up now gets the passages the earlier answer cited, at any corpus size** (`24THREAD-P1`, fix
  `40b509465`, gate `gates/L3.7` T9, accepted with its mutant pass at `7da49d359`). On the installed build
  those passages are dropped whenever their ids sort after the first 1,000 of the corpus — on the operator's
  44,954-passage corpus that is nearly always, which is the refusal he saw at 07:52.

What it does NOT change, and he will still see:
- **Some follow-ups will still be refused.** With the passage correctly carried forward, the grounding check
  can still reject a correct claim that rewords its passage (`24GROUND-P53` family; seen on dev in pair 2 of
  `ops/24THREAD-P1-devread-evidence/`). Those land in "UNVERIFIED — check the source yourself".
- **A follow-up's citation can point at a neighbouring fragment of the same table or section** rather than
  the row that states the fact (`24CITE-P3`, open). The claim is still backed.
- The content guard is still `llama-guard3:1b`; the Granite Guardian swap (`24GUARD-P2`) is not built.
- The shell is unchanged from the installed build (no Swift source differs).

## What was verified, and how
- At `7da49d359` in the release worktree: both build tags build; `gates/L3.7` (T1–T9), `L5.7`, `L3.6`, `wire`,
  `worthalook-resolve`, `ask-liveness` green; `cmd/scd` tests green with a clean `TMPDIR` (with the shared
  `/tmp` one test fails on a directory another tree's test left there at 10:29 — `24TEST-P1`).
- **`services/knowledge` tests are RED at this commit: four census probes** (`TestP43Class…`, `TestP43_…`,
  `TestP48Controls…`, `TestP48Domain…`). The same four are red on the INSTALLED commit `f36a4f745` (measured
  today in a separate worktree). What this bundle adds: `ChunksByID`, the fix's new lookup, joins
  `DocIDsForChunks` on the list of sealed-store methods no probe has driven against a damaged store. By
  reading, its error goes through the same withholding seam as its neighbours; by the project's own rule a
  read does not clear it. Filed as `24CENSUS-P1`. Not a measured leak; an unproven corner on a damaged store.
- On a development instance over a 1,243-passage store, with first-turn citations whose ids sort after the
  first 1,000 (`ops/24THREAD-P1-devread-evidence/`, read at `11dba72cc`; no product code differs between that
  commit and this one): the installed source REFUSED "Which regiments does it equip?" after a Challenger 2
  question; this source answered it MEASURED. Trace: nine candidates, the ninth the carried-forward passage.
- The bundle's own `scd` binary contains the fix (`ChunksByID` present; absent from the installed binary).
- NOT read on the operator's corpus or on the installed app, and the app has not been launched from the build
  directory. The bundle's signed `scd` cannot be run over the plain development store (it requires
  Secure-Enclave custody and refused, correctly); the session hand tried once at 10:47 — it exited without
  opening anything, and its boot sweep DECLINED to touch the live appliance's scratch volume, which was
  checked afterwards: appliance still running, volume still mounted. That attempt is not to be repeated; a
  bundle's daemon is read through a same-commit development build.
- Store compatibility by reading: the diff adds a read-only lookup (`ChunksByID`); no schema change, no
  change to `services/seal`, `services/inference`, `cmd/superd` or the shell.

## The read to do on the glass after installing
Ask a question that gets a cited answer, then a follow-up that only makes sense in its light (the 07:52
pair). Expected: the follow-up is answered from the first answer's passage, or — if grounding refuses the
wording — the statements appear under "UNVERIFIED" with that passage shown. "The system drafted no claim
for this question." should no longer be the routine result of a follow-up.

## To install — send this in chat
"Stop superConductor, back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l37b/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."
