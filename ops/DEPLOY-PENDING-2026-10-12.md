# Deploy PENDING — natural-language answers (L3.8 with the composer) — built 2026-10-11 23:28, NOT installed

Written by the operator's session hand while the operator slept. The session's permission layer refused
the install at 23:27 (as it did earlier in the day whenever the operator had not named the exact action in
chat); per his word of 21:44 it was not worked around. **The appliance still runs `88e6cd582`.**

## What is built
- Commit: `a97895ed9` (main == `release/l38-prose-2326` in the release worktree).
- Bundle: `/private/tmp/sc-release/dd-l38/Build/Products/Release/superConductor.app` — Developer ID signed,
  `codesign --verify --deep --strict` ok. /private/tmp does not survive a restart; rebuild with
  `xcodebuild -scheme superConductor -configuration Release -derivedDataPath /private/tmp/sc-release/dd-l38 build`
  in `/Users/dave/code/ai-root/superConductor-release`.
- sha256 (first 16) at 23:28:35: superConductor `da0e5c672c80f0a1`, scd `b1f0045d4003ee8f`, superd
  `1df662047cafc2cc`, superConductorRecovery `a5eb98aaf1ec5217` (`/private/tmp/sc-release/built3.sha`;
  the Go binaries' hashes change on every rebuild).

## What it changes on the glass
- Ask: a short summary, a footnoted explanation in connected prose, an "unverified" block, a count of
  withheld points, a numbered source list. Composed sentences are written by the generator from grounded
  claims only and each passes the existing source veto or the plain claims are shown (`24L38-P2`, `-P3`).
- A citation opens the document at the cited passage; Library rows open a reader. Until the server's
  scoped reads land these use the bare route's sample and say so.
- Library "loading…", citation titles without raw Markdown, progress line wording, status-strip model name.

## What was verified, and how
- On a DEVELOPMENT instance (clone of main, real generator `gpt-oss:20b`, real NLI entailer via
  `ops/loadout-champion-merged.json`, a 3-document corpus) — never the installed appliance:
  "Tell me about the SA80" (93.7 s): six composed sentences + a two-sentence summary served as measured,
  two `unverified`; "What countermeasures can a state take in response to a cyber operation under
  international law?" (532.8 s on a loaded machine): five composed sentences, each read against its cited
  passage by hand — faithful; an unanswerable question: no summary, no prose, one `unverified` line.
- The shell's rendering of those three real results, offscreen. NOT read on the installed app.
- NOT accepted by the reviewer: X10 a/f/j are red in the gate harness for the reason in `D-29` (the
  harness runs the lexical veto, not the entailer); the `24L38-P3` fix is ungated. Installing this is
  installing ahead of acceptance — the operator's call, which is why it is written down here.

## To install — send this in chat, or run the runsheet by hand
**Recommended since 06:15 — the newer bundle (prose + the true Library; see the 06:15 section at the end):**
"Stop superConductor, back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l38b/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."

Fallback — the 23:28 bundle described above (prose, Library still on the bare sample):
"Stop superConductor, back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l38/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."

Rollback is the 19:48 backup: `~/ops-backup/superConductor.app.20261011-1948` + `store.20261011-1948`
(a fresh backup is taken by the stop step).

## Known on this build
- **`24GROUND-P41` (filed by the reviewer at 00:4x, HIGH, open): with the real entailer active — the
  appliance's normal mode — the frame / fronted-adjunct / scope-adjunct guards do not run, so a statement
  with a qualifier stripped ("according to X…", "in exercises…") can certify on the entailer's word alone.**
  This is true of the build installed NOW as well; it is not introduced by this bundle. But composed prose
  rewords, and rewording is where a qualifier gets dropped, so this bundle leans on that gap harder than
  the flat claim list does. The loop is working it. Installing before it closes is the operator's call.
- `24PERF-P1`: where the minutes go on a long question (136 entailer questions, one at a time).
- A long, legal-style question spends minutes in the entailer before anything is written
  (231 s on the installed build earlier today, before any of this). The composer adds about 12 s.
- The header badge still reads NOT GROUNDED whenever one drafted claim failed, however much grounded.
- Every explanation still carries one fixed closing sentence on the wire; the shell does not draw it.

## 05:45 — the `24GROUND-P41` fix landed on main; this bundle was deliberately NOT rebuilt on it
- The builder's fix is `5a80379bd` (committed on its behalf after two of its sessions ended with the work
  finished and unstaged). It is not yet accepted (mutant pass owed; `24GROUND-P42` residual open).
- Live read on the development instance, same pairs replayed either side of the fix with the real
  entailer: 14 of 56 previously-`measured` live claims flip to refused; one of those is the overstated
  claim the fix exists to stop, thirteen are true claims refused because of headings / footnote markers
  glued into the source sentence, noun uses of `target` / `future` / `states`, or an omitted
  non-restrictive phrase. Filed as `24GROUND-P41-LIVE`; evidence in `ops/24GROUND-P41-LIVE-evidence/`.
- The session hand's call, his to overrule: the bundle above stays on `a97895ed9`. It answers more fully
  and can still certify a statement whose qualifier was dropped (the known issue above, also true of what
  is installed now). A bundle on `5a80379bd` would close that and lose roughly a quarter of the grounded
  content on this corpus, most of it wrongly. Rebuild when the precision half is gated and fixed.

## 06:15 — a second bundle: prose + the server's scoped library reads, WITHOUT the `24GROUND-P41` hoist
- The loop gated and built `24LIB-P1` overnight (`73b8d7fb8` gate, `e7634add7` + `7c2773fa8` build): the
  Library's true document list and a document's passages in reading order. Not yet accepted (mutant pass
  owed).
- Branch `release/l38-prose-lib-0612` in the release worktree = main at `7c2773fa8` with `5a80379bd`
  reverted (`e14137ed8`). The revert exists on that branch only; main keeps the fix. Go product delta
  against the 23:28 bundle: `cmd/scd/main.go` (the two library query forms),
  `services/knowledge/library_scoped_reads.go`, a one-number change to the scripted composer canary.
  The shell is byte-for-byte the 23:28 shell's source.
- Bundle: `/private/tmp/sc-release/dd-l38b/Build/Products/Release/superConductor.app`, Developer ID signed,
  `codesign --verify --deep --strict` ok. sha256 (first 16) at 06:09: superConductor `3efeada77a99142c`,
  scd `e78696ff64b6866b`, superd `92284e62a9c4eb25`, superConductorRecovery `3affa08fd81db420`
  (`/private/tmp/sc-release/built4.sha`).
- Verified on the development instance running this exact source: `?view=documents` equals the store's own
  per-document counts (197 / 719 / 327); `?doc_id=` returns every passage of each document, once, in
  `loc_start` order, none from another document; a bad cursor is a 400. The shell against that server,
  offscreen: Library reads "3 documents · 1,243 passages" with no partial-index note, and a citation opens
  the reader at the cited passage, marked CITED. "Tell me about the SA80": twelve measured statements in
  composed prose, six unverified, 148.8 s with a build running alongside.
- Small and unfiled: an empty `doc_id=` and an unknown `view=` fall through to the bare sample instead of
  a 400.
- The reviewer filed the over-refusal read as `24GROUND-P43` (`73b8d7fb8`); "`24GROUND-P41-LIVE`" above is
  the same finding under the session hand's working name.

## 07:30 — status since the 06:15 section
- `24LIB-P1` (the scoped library reads in the recommended bundle) was ACCEPTED by the reviewer at 06:49
  (`e959f96f1`, mutant pass certified). That part of the bundle is no longer ahead of acceptance.
- `24GROUND-P41`'s gate was accepted at 07:15 as a narrow unit (`ad08cfaa7`: the fix is backend-
  independent); the finding itself stays open on `24GROUND-P42` and `24GROUND-P43`, both ungated. Nothing
  here changes the call to leave the hoist out of the bundle.
- Both bundles and their shas are unchanged.

## 07:49 — INSTALLED
The operator sent the recommended sentence at 07:47; the `dd-l38b` bundle is on the appliance, notarized
and stapled. Nothing in this file is pending any more. Record:
`ops/DEPLOY-WINDOW-RECORD-2026-10-12-l38-prose-library.md`.
