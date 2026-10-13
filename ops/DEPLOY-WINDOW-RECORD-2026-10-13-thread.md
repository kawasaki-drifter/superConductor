# Deploy window record — 2026-10-13 07:43 — thread memory and the thread view, from plain main

Run by the operator's session hand on the operator's own word in chat at 07:43 BST: "Stop superConductor,
back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l37a/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."

## What was installed
- Source: branch `release/l37-thread-1013` at `f36a4f745` = plain main, nothing reverted or switched off.
  For the first time since 2026-10-11 the installed build carries the `24GROUND-P41` hoist and its fixes.
  What that gains and costs is in `ops/DEPLOY-PENDING-2026-10-13-thread.md`.
- sha256 (first 16), built == installed (`diff -rq` identical before notarization): superConductor
  `fc76e70fff75d9b5`, scd `229c4495c0469155`, superd `a58a0a2252d731ce`, superConductorRecovery
  `5cd383f405fb06cd`.

## The window
| Step | Time | Result |
|---|---|---|
| bootout superd, recovery; quit GUI | 07:44:00 | rc 0 / 0 / 0 |
| scd exit | 07:44:01 | CONFIRMED after 1 s (no pkill) |
| backup binary + store | 07:44:03 | `~/ops-backup/superConductor.app.20261013-0744`, `store.20261013-0744`; live hashes match; binary backup identical |
| move old bundle aside, copy new | 07:44 | old at `~/ops-backup/superConductor.app.replaced-20261013-0744`; installed identical to built; codesign ok |
| notarize | 07:44:48–07:45:12 | notarytool id `8b48b37c-ebfb-4df2-9093-eb0f79811a04`, Accepted |
| staple, validate, spctl | 07:45:13 | all ok; "Notarized Developer ID", Team 2Y3P7V649D |
| relaunch (`open`) | 07:45:44 | GUI, scd, superd and recovery agents up |

The appliance was down for 1 minute 44 seconds.

## Read after the relaunch (read-only; no question was asked)
- The sealed store opened under the new build. `/v1/status` 200; `/v1/wire` 8 routes; `/v1/inventory`
  loadout `loaded`, `gpt-oss:20b` verified, entail and rerank `active`; the record reads (1000 entries, the
  route's cap; newest is 2026-10-12 14:35, the operator's own last ask).
- Library, API and glass agree: **81 documents · 45,332 passages**. Yesterday's glass read 45,331. The store
  file is the one backed up (hashes matched); the extra passage is in the appliance's OWN documentation
  store, which ships inside the bundle: `07-APP-API.md` grew by 21 lines at rev 3. The mission corpus is 71
  documents and 44,954 passages; yesterday's split was not recorded, so that explanation is by reading.
- Glass: the Ask surface draws the new layout (hint at the top, input at the bottom), strip "connected ·
  gpt-oss:20b"; Library lists the 81 documents.
- `/opt/homebrew/var/sc-entail` and `sc-rerank`: still read-only, hashes unchanged (`9a778efd9aea…`,
  `47f029fdda89…`). The loadout was not touched.

## Not done in this window
- **Thread memory has not been exercised on the installed appliance.** That is the operator's LIVE read:
  ask a question, then a follow-up that only makes sense in its light.
- The `docs/07` row for the thread field is still a prepared diff.
- Two fixes on board have green gates and no mutant pass yet (`24WALR-P3`, `R3-5(a)`).

## Rollback
`~/ops-backup/superConductor.app.20261013-0744` (yesterday's inventory build) with `store.20261013-0744`.

## 07:52 — LIVE read by the operator: thread memory FAILED on this corpus
"What is the SA80?" answered; the follow-up "What is replacing it?" (asked twice) returned a deliberate
refusal. The wire half works (one thread id across the three record entries). The passages half does not:
the thread's cited chunks are looked up in a 1,000-chunk snapshot of a 44,954-passage corpus and silently
dropped. Filed as `24THREAD-P1` (HIGH). The development read before the install was on a 1,243-passage
corpus, which hid it. Nothing was rolled back: a bare follow-up behaves as it did before thread memory
existed; the rest of the build is as described above.
