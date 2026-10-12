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
