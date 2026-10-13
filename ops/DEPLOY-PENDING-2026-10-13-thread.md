# Deploy PENDING — thread memory and the thread view, from plain main — built 2026-10-13 07:27, NOT installed

Written by the operator's session hand. The appliance runs the 2026-10-12 08:28 bundle (`0f08af69e`,
`ops/DEPLOY-WINDOW-RECORD-2026-10-12-inventory.md`). Installing needs the operator's own sentence.

## What is built
- Branch `release/l37-thread-1013` at `f36a4f745` = **plain main**, nothing reverted and nothing switched off.
  (An interim build with the `24GROUND-P41` hoist switched off was refused by the session's safety check as
  weakening a safeguard, and was not built.)
- Bundle: `/private/tmp/sc-release/dd-l37a/Build/Products/Release/superConductor.app`, Developer ID signed,
  `codesign --verify --deep --strict` ok. sha256 (first 16) at 07:28:02: superConductor `fc76e70fff75d9b5`,
  scd `229c4495c0469155`, superd `a58a0a2252d731ce`, superConductorRecovery `5cd383f405fb06cd`
  (`/private/tmp/sc-release/built6.sha`). /private/tmp does not survive a restart.

## What it changes for the operator, against the installed build
Gained:
- **Thread memory** (`L3.7`, accepted `7afb3d3bb`): a follow-up is answered in the light of the thread's
  earlier questions and the passages they cited, re-grounded in the corpus; an earlier answer is never a source.
- **The Ask screen is a scrolling thread** (`a639a307c`, ungated): earlier turns above, input below, "New thread".
- **The 8 wrong claims the installed build marks MEASURED on the operator's own record are refused**
  (e.g. "UKIC reported 55 errors in 2021."): this build carries the `24GROUND-P41` hoist and its fixes.
- Worth-a-look: an accurate caption, one card per document (`f233c353a`); rows resolve at corpus scale
  (`24WALR-P3`, `ed1dfb9dd`, gate green, mutant pass not yet run).
- A liveness heartbeat on a silent ask stream (`R3-5(a)`, `f36a4f745`, gate green, mutant pass not yet run).
- Classification and export code from the merged export tree. No route and no screen: nothing visible.

Lost, until `24GROUND-P53` closes:
- **More true claims land in "UNVERIFIED — check the source yourself" instead of the answer.** Measured on
  the operator's record (343 cited claim/passage pairs, real entailer): the installed source admits 265,
  main admits 202. Of the 70 the installed build admits and main does not, 46 read as plainly supported,
  16 as debatable, 8 as unsupported (`ops/24GROUND-P41-LIVE-evidence/P48-record-replay.md` and addenda).
  The statements stay on screen with their passage; they are not hidden.

Unchanged:
- The appliance's own `scd-entail`/`scd-rerank` binaries and models (the loadout pins them; this bundle does
  not touch `/opt/homebrew/var/sc-entail` or `sc-rerank`, which stay read-only). So the `24GROUND-P44`
  entailer fix, which lives in a rebuilt `scd-entail`, is NOT part of this install.
- `gates/ask-dispatch` and `gates/verbs-substance` are red on this source as on the installed one (`24CONF-P40`).

## What was verified, and how
- At `f36a4f745` in the release worktree: both build tags; `gates/L3.7`, `L5.7`, `L3.6`, `wire`,
  `grounding-support`, `grounding-backend-parity`, `grounding-frame-precision`, `worthalook-resolve`,
  `ask-liveness`, `artefact-binding` green; `cmd/scd`, `services/inference`, `services/export` tests green.
- On a development instance running this exact source over its existing store (no re-ingest; the store has
  no `classification` column and opens — the column is optional by design): `/v1/inventory` 200, 401 without
  the token, 405 on POST; the library index read (3 documents, 1,243 passages on that instance).
- The shell built from this source, offscreen, against that instance: "What is the SA80?" then "What is
  replacing it?" — the second came back MEASURED, "Project Grayburn is the replacement project for the
  SA80." with its passage; two turns on screen, "2 questions in this thread"
  (`ops/L57-P13-thread-view-evidence/bundle-l37a-thread-dev.png`).
- Store compatibility was checked by reading, not by opening the operator's sealed store:
  `git diff 0f08af69e f36a4f745` touches no schema requirement, `services/seal`, `services/inference`,
  `cmd/superd` or `Anchors.swift`. NOT read on the installed app. The app has not been launched from the
  build directory.

## To install — send this in chat
"Stop superConductor, back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l37a/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."

Rollback is yesterday's 08:26 backup plus the fresh one the stop step takes. The `docs/07` row for the
thread field is still a prepared diff (`ops/conductor/prepared-diffs/L3.7-docs07-thread-field.md`); it
lands on the operator's word ("apply the thread diff") and is independent of installing.

## 07:45 — INSTALLED
The operator sent the sentence at 07:43; this bundle is on the appliance. Record:
`ops/DEPLOY-WINDOW-RECORD-2026-10-13-thread.md`.
