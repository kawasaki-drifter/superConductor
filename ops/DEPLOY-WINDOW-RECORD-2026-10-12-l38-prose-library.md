# Deploy window record — 2026-10-12 07:47 — natural-language answers + scoped library reads

Run by the operator's session hand on the operator's own word in chat at 07:47 BST: "Stop superConductor,
back it up, replace /Applications/superConductor.app with the build at
/private/tmp/sc-release/dd-l38b/Build/Products/Release/superConductor.app, notarize it with notarytool,
staple it and relaunch it."

## What was installed
- Source: branch `release/l38-prose-lib-0612` at `e14137ed8` = main at `7c2773fa8` with the `24GROUND-P41`
  guard hoist (`5a80379bd`) reverted on that branch only. Why it is left out: `24GROUND-P43`
  (`ops/24GROUND-P41-LIVE-evidence/`). Main keeps the fix.
- sha256 (first 16), built == installed (`diff -rq` identical before notarization): superConductor
  `3efeada77a99142c`, scd `e78696ff64b6866b`, superd `92284e62a9c4eb25`, superConductorRecovery
  `3affa08fd81db420`.
- Replaces `88e6cd582` (installed 2026-10-11 19:48).

## The window
| Step | Time | Result |
|---|---|---|
| bootout superd, recovery; quit GUI | 07:47:34 | rc 0 / 0 / 0 |
| scd exit | 07:47:35 | CONFIRMED after 1 s (no pkill) |
| backup binary + store | 07:47:36 | `~/ops-backup/superConductor.app.20261012-0747`, `store.20261012-0747` (store.db, .dek, .mission; live hashes match; binary backup identical) |
| move old bundle aside, copy new | 07:48 | old at `~/ops-backup/superConductor.app.replaced-20261012-0747`; installed identical to built; `codesign --verify --deep --strict` ok |
| notarize | 07:48:37–07:49:01 | notarytool id `3a2080de-f082-44e6-a5a7-1f582f70fe86`, Accepted |
| staple, validate, spctl | 07:49:02 | all ok; "Notarized Developer ID", Team 2Y3P7V649D |
| relaunch (`open`) | 07:49 | GUI, scd, superd and recovery agents up; run dir address + token rewritten 07:49 |

Scripts as run: `/private/tmp/sc-release/stop-backup.sh`, `/private/tmp/sc-release/install-l38b.sh`
(logs `stop-backup-0748.log`, `install-l38b.log` beside them).

## Rollback
`~/ops-backup/superConductor.app.20261012-0747` (the `88e6cd582` bundle) + `store.20261012-0747`.

## Read on the installed appliance
- Server, read-only GETs: `/v1/library?view=documents` → 81 documents, 45,331 passages across the mission
  and appliance stores (the bare route still returns its 1,377-row sample); `?doc_id=` on the largest
  document (11,214 passages) → first page of 1,000, all from that document. `/v1/posture` → 404 (not built
  yet; the shell shows nothing for it, as designed).
- Glass: status strip "connected"; Library reads "81 documents · 45,331 passages", "Showing 81 of 81".
- Glass, one question ("Tell me about the SA80", first question after the relaunch): answered in 129.7 s,
  "grounded in 3 passages". SUMMARY (two footnoted sentences), EXPLANATION (connected prose, footnotes
  [1]–[3]), UNVERIFIED block (four statements), numbered SOURCES. The progress line moved through
  "searching the corpus…" to "writing up the answer…". Clicking source [1] opened the document reader at
  the cited table row, marked CITED ("218 passages").
- Seen and not fixed in this window: the badge reads NOT GROUNDED above an answer that is mostly grounded
  (known); the summary leads with inventory counts rather than what the rifle is; one composed sentence
  reads "The SA80 is known as the SA80 and is fitted with SUSAT sights" where the source says "primarily
  fitted with either SUSAT, ACOG, …" — it passed the veto, it is clumsy, and it drops "primarily"
  (the `24GROUND-P41` class this bundle knowingly leaves open).
- Not read in this window: Report, System, Provision, Recovery (unchanged source since the 19:48 window);
  a long legal-style question.
