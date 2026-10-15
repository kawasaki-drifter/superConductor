# Deploy PENDING — the dogfood bundle (absence cap + scope, roster at boot, thread retrieval fusion, verdict sharing, posture, nested-corpus refusal), from plain main — built 2026-10-14 10:1x — INSTALLED 2026-10-15 09:33–09:36 on the operator's sentence (see `ops/DEPLOY-WINDOW-RECORD-2026-10-15-dogfood.md`)

Written by the operator's session hand. The appliance runs the 2026-10-13 20:09 bundle (`7da49d359`,
`ops/DEPLOY-WINDOW-RECORD-2026-10-13-thread-fix.md`). Installing needs the operator's own sentence.

## What is built
- Branch `release/l38-dogfood-1014` at `efee5c603` = **plain main** as of 09:09 BST, nothing reverted, nothing
  switched off. (The release worktree's `origin` is a stale GitHub remote; the branch was reset to main's sha.)
- Bundle: `/private/tmp/sc-release/dd-l38e/Build/Products/Release/superConductor.app`, Developer ID signed
  (Team 2Y3P7V649D), `codesign --verify --deep --strict` ok. sha256 (first 16): superConductor
  `207f2130d298c005`, scd `8ae1576e79367069`, superd `261319feb32399a7`, superConductorRecovery
  `6f5b3957619c6d3a` (`/private/tmp/sc-release/built8.sha`). /private/tmp does not survive a restart.
- The first build attempt at 09:09 failed in `build-self-knowledge` because the host's Ollama was wedged
  (`24SERVE-P1/P2`); the 09:41 rebuild is the one above.

## What it changes for the operator, against the installed build
`git diff 7da49d359 efee5c603` over product code: 20 files, no Swift source, no schema change, nothing in
`services/seal`, `services/inference` or `cmd/superd`.

- **"Is there a plan to replace it?" after an SA80 question now names Project Grayburn** (`24THREAD-P2`, fix
  `cac52377a`, gate `gates/L3.7` T10, accepted `268f12d95`, owed mutant pass `3aad4c21a`). The follow-up's
  retrieval now fuses the thread's prior question text, so the passage the follow-up needs is retrieved rather
  than ranked out. Dev read of the operator's own 20:56 pair: `ops/24THREAD-P2-devread-evidence/` — answered
  `measured`, cites `bc465ac4`; the Challenger regiments pair still answers.
- **A claim that the corpus is silent can no longer be served as `measured`** (`24GROUND-P58` absence cap
  `25212b39e`; `24GROUND-P59` widening of the self-reference axis `1e02fefc6`, after the auditor showed "…in these
  materials / this corpus / the supplied documents" slipped the literal list). Such a sentence is capped to
  `ungrounded` (`ungrounded-absence-capped`). Its `downgrade_reason` presence reframe (D-40, `citation_withheld`)
  is a staged docs/07 diff, not in this bundle.
- **The served roster is populated at cold boot from `SC_LOADOUT`** (`24ROSTER-P1`, `25f5ea721`, accepted
  `271d01c6e`) — the roster view was empty until a provision/refresh. `24ROSTER-P2` (MED, prover 218) is open on
  this fix.
- **Stage-2 citation veto reuses the stage-1 attribution verdict** instead of re-entailing (`24PERF-P1`,
  `51e3244de`, accepted `951409ca1`): fewer entailer calls per answer; replays unchanged.
- **`GET /v1/posture`** — custody / network / mission-id, honestly attested (H-L57-1, `dce4346bb`, accepted
  `e060582f7`). `24POST-P1` (MED) open: the dark-acknowledged flag is process-lifetime, not restart-persistent.
- **Ingest refuses nested-subdirectory corpus content** (`24INGEST-P7`, `17ef4ccae`, accepted `268f12d95`).
- **Guard adapter dispatch** (`24GUARD-P2`, `9687a9d47`, accepted a/b/c/d incl. a LIVE pass through the real
  `granite3-guardian:8b`): `SC_GUARD_MODEL=granite3-guardian:8b` now works. **The default is unchanged:
  `llama-guard3:1b`.** An unregistered tag degrades the guardrail visibly instead of running the wrong parser.

What it does NOT change, and he will still see:
- **Over-refusal of correct rewordings** (`24GROUND-P53`): record set still 8 of 46 supported admitted; the first
  mechanism group (frame-clause boundary, FCB-5/6) was gated by r301 at `42966b0d7` and is building — not here.
- **Model-server starvation** (`24SERVE-P1/P2`, filed on the operator's 09:16 word): a foreign job on the host's
  shared Ollama still wedges the appliance with no word why and no lifeboat lever. r302 gated P2
  (`gates/model-server-isolation`) at `3aad4c21a`; not in this bundle.
- `24CITE-P3` (neighbouring-fragment citations), `24CENSUS-P1` (four `services/knowledge` census probes red at
  HEAD and on the installed commit), `24TEST-P1` (shared `/tmp` false red) — as on the installed build.

## What was verified, and how
- Replays after every grounding-veto change in the range, all unchanged (`ops/24GROUND-P41-LIVE-evidence/
  P48-record-after-GFCB.md`, addenda of 00:12, 05:20, 08:20): original set 11 of 13 and 3 of 3; record 8 of 46,
  8 of 8 unsupported refused; candidate set 0 of 38, 0 of 14 controls. `gates/L3.8` X10d/X10i red as before.
- Every unit above carries an accepted mutant pass; prover passes 218 and 219 tried to falsify guard-adapter,
  roster, posture, perf-entail-sharing and L3.7 T9/T10 — findings `24ROSTER-P2` (MED), `24POST-P1` (MED), none
  blocking.
- Dev read at `40f8e4fc1` over the 1,243-passage dev store (no product code differs from `efee5c603` on the
  ask path): the operator's SA80 pair and the Challenger pair, both answered (`ops/24THREAD-P2-devread-evidence/`).
- NOT read on the operator's corpus or on the installed app; the app has not been launched from the build
  directory; the bundle's `scd` was not run by hand (the 2026-10-13 10:47 rule).

## The read to do on the glass after installing
Ask "Tell me about the SA80 rifle." then "Is there a plan to replace it?" Expected: Project Grayburn, 2026,
out-of-service 2030, cited. Then any question whose true answer is "the corpus doesn't say": expected UNVERIFIED,
never a confident "No … is mentioned in the corpus" under the measured badge. The roster view should be populated
straight after launch.

## To install — send this in chat
"Stop superConductor, back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l38e/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."
