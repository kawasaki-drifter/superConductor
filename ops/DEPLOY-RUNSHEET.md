# Deploy-to-operator-zero runsheet

Ordered window checklist for STEP 5 (hardening arc DIRECTIVE). Built from `PREFLIGHT-5A.md`'s own
findings; nothing in this document has been executed — this is the plan, produced during STEP 5a's
read-only pass, for the operator-scheduled deployment window.

**Preconditions confirmed by the preflight, not re-stated below**: champion binary built at HEAD
`49126994e` and content-verified (`PREFLIGHT-5A.md` §2); champion loadout merged and saved
(`ops/loadout-champion-merged.json`, §1); re-ingest source confirmed readable, 69 docs / 261MB (§6);
disk headroom trivial (§7); stop procedure confirmed current (§4).

## 0. Before the window opens

- Confirm nobody is actively depending on the live box for the duration (it will be down during the
  restart and unavailable during the ~80-minute re-ingest).
- Re-run `PREFLIGHT-5A.md`'s item 2/3 checks (binary hash, live-instance mtimes) immediately before
  starting, in case time has passed since the preflight — a stale preflight is the exact failure mode
  this arc's own standing rule (`TASKS.md`, "the stale-baseline lesson") warns about.

## 1. Stop

```
launchctl bootout gui/$(id -u)/com.superconductor.superd 2>/dev/null
launchctl bootout gui/$(id -u)/com.superconductor.recovery 2>/dev/null
while pgrep -f 'scd\.app/Contents/MacOS/scd' > /dev/null; do sleep 1; done
```
CONFIRMED exit, not a fixed sleep — this repo's own standing rule (`CLAUDE.md`), independently
re-verified current against the real installed path in `PREFLIGHT-5A.md` §4.

**Rollback trigger**: none needed at this stage — nothing has been changed yet. If `bootout` fails
outright, stop and diagnose before proceeding; do not force past it.

## 2. Binary backup (the gap PREFLIGHT-5A §5 found — do this BEFORE the rm -rf)

```
cp -R /Applications/superConductor.app "/Users/dave/ops-backup/superConductor.app.$(date +%Y%m%d-%H%M)"
```
**Rollback trigger**: if this copy fails or reports a short read, STOP — do not proceed to step 3
without a verified binary rollback path.

## 3. Store backup

```
BK="/Users/dave/ops-backup/store.$(date +%Y%m%d-%H%M)"
mkdir -p "$BK"
cp "/Users/dave/Library/Application Support/superConductor/run/store.db" "$BK/"
cp "/Users/dave/Library/Application Support/superConductor/run/store.db.dek" "$BK/"
cp "/Users/dave/Library/Application Support/superConductor/run/store.db.mission" "$BK/"
shasum -a 256 "$BK"/* > "$BK/SHA256SUMS"
```
**Copy this BEFORE step 7's re-ingest, not just before step 4's binary swap** — see the SE-custody
note below (item 9's own answer): a re-ingest under the same mission id risks touching the same DEK
blob path the rollback depends on. Doing it here, before anything else changes, is deliberate.

**Rollback trigger**: if any of the three files is missing or the copy's `shasum` doesn't match a
fresh `shasum` of the live originals, STOP — the rollback plan is void until this succeeds.

## 4. Deploy the binary

```
rm -rf /Applications/superConductor.app
cp -R "$(find ~/Library/Developer/Xcode/DerivedData -name superConductor.app -path '*/Release/*' | head -1)" /Applications/
ditto -c -k --keepParent /Applications/superConductor.app /tmp/sc.zip
xcrun notarytool submit /tmp/sc.zip --team-id 2Y3P7V649D --keychain-profile superconductor --wait
xcrun stapler staple /Applications/superConductor.app
```
Per `CLAUDE.md`'s own recipe, unchanged — `PREFLIGHT-5A.md` §4 confirmed no update needed here.

**Rollback trigger**: notarization failure or staple failure → restore from step 2's backup
(`rm -rf /Applications/superConductor.app && cp -R <backup> /Applications/`) and stop; do not relaunch
an unstapled build.

## 5. Loadout MERGE

```
cp /Users/dave/.superconductor/loadout.json "/Users/dave/ops-backup/loadout.json.$(date +%Y%m%d-%H%M).bak"
cp ops/loadout-champion-merged.json /Users/dave/.superconductor/loadout.json
```
The merged file is pre-built and hash-verified (`PREFLIGHT-5A.md` §1) — this step installs it, it does
not construct it fresh. Back up the outgoing loadout first (one line, cheap, matches the same discipline
as steps 2/3).

**Rollback trigger**: if the merged file's own `shasum` doesn't match the value reported at the bottom
of this runsheet's own commit, STOP — do not install an unverified loadout.

## 6. Relaunch

Launch `/Applications/superConductor.app` normally (the operator's ordinary path — Dock/Login Items,
not a special invocation). `Anchors.swift`'s `register()` runs, injects `SC_LOADOUT` pointing at the
just-merged file, probes the store lock (STEP 2 — will be free, since step 1 confirmed clean exit), and
kickstarts `superd`.

**Verify before proceeding**: `run/address` and `run/token` both present and non-empty (the same
readiness signal `scripts/run.sh` polls for) — poll, don't guess a sleep.

**Rollback trigger**: if `scd` does not reach ready within a generous window (60s — well past the
lock's own 20s ceiling), check its log for `REFUSING TO BOOT` (STEP 1 firing against a stray process —
diagnose, don't just retry) or any other fatal line; if unresolved quickly, fall back to the **file-
level restore** below.

## 7. Re-ingest (~80 minutes, scheduled)

```
curl -s -X POST http://127.0.0.1:<port>/v1/provision/ingest \
  -d '{"corpus_dir":"/Users/dave/code/ai-root/corpus"}'
```
(Port from `run/address`.) This is the 69-document, 261MB corpus `PREFLIGHT-5A.md` §6 confirmed
readable. **This is the step the SE-custody note below is about — read it before running this.**

**Ingest semantics against the already-populated "default" store, confirmed from the code (STEP 5a
residual pass, read-only): this is a whole-store REPLACE, not append or per-document upsert — the
window does not need a separate wipe step.** Every ingest builds an entirely fresh corpus database at a
unique path (`s.newStagePath()`, `cmd/scd/provision_ingest.go:467-469`) from `corpus_dir` alone —
`ingestion/ingest.py`'s own `main` takes exactly `<corpus_dir> <store_path>` (`ingestion/ingest.py:2-3,
632-637`), no third "existing store" argument, and `ingestion/corpus.py`'s `write()` (`:145`, plain
`INSERT INTO corpus_chunk`/`corpus_fts`/`corpus_embedding`/`corpus_chunk_source`, no `ON CONFLICT`/
upsert clause, `:166-192`) only ever runs against that brand-new file — the currently-served store is
never read, referenced, or written to during the ingest itself. On success the served store is swapped
to the new file via one atomic pointer store (`s.reopenStore(stagePath)` /
`s.store.Store(newStore)`, `:360,372`), and the SUPERSEDED prior corpus is explicitly destroyed, not
kept or merged (`s.prevStagePath.Swap` then `knowledge.ShredCorpusFile(*prev)`, `:397-408`). Because BM25
(`corpus_fts`) and the dense embeddings (`corpus_embedding`) are both written into the SAME fresh file
by the SAME `write()` call before that one atomic swap, there is no window in which one index reflects
the new corpus and the other still reflects the old — index coherence is structural, not merely
observed.

**Rollback trigger**: an ingest failure partway through is exactly STEP 3's own named exposure (no
checkpoint exists yet) — a failed/interrupted ingest here means starting step 7 over from empty, not a
partial-recovery option. If it fails repeatedly, stop and fall back to the **re-ingest fallback**
restore below (i.e., accept the rollback rather than retrying indefinitely against a possibly-bad
input).

## 8. Smoke test — 3 questions, `/v1/ask`, checked fields named explicitly

For each of 3 real questions (pick from `eval/goldset/questions.json`, not invented on the spot — this
keeps the smoke test comparable to the arc's own measured baseline):

```
curl -s -X POST http://127.0.0.1:<port>/v1/ask -d '{"question": "<q>"}' | \
  python3 -c "import json,sys; d=json.load(sys.stdin); print(d['Envelope']['Producer'], d['Envelope']['Class'])"
```

Confirm for all 3: `producer.model` names `gpt-oss:20b` (NOT `olmo3-instruct:7b` — this is the exact
check that would have caught item 3's finding live); the served class/citations are sane (a `measured`
answer where the gold set expects one, matching this arc's own — very recent — 73.9%/5.1% canonical
baseline order of magnitude, not a wildly different number). Also confirm the loadout echoes correctly
— whatever status/diagnostic surface reports the active loadout version/digest should show the
champion's `17052f91a4...` digest, not the old `15efdc4a0a...` one.

**Rollback trigger**: `producer.model` names the wrong generator, or all 3 answers are nonsensical/
erroring → STOP, do not open dogfood, fall back to the **file-level restore** below (the re-ingest
already completed is not wasted — the backup restore is to `/Applications` + old store, which is
independent of whatever the new store now contains; a fixed forward-roll to a corrected binary can
reuse the just-built store if the fault was config, not corpus).

## 9. STEP 2 relaunch-during-seal drill (the live-app exercise deferred from STEP 2's own commit)

With the champion now live and serving, deliberately exercise STEP 2's own wait logic for real:
initiate an ordinary quit/relaunch of the app while `scd` is mid-shutdown (a real `bootout` timed to
land, then relaunch before the `pgrep` wait in step 1 would have cleared) and confirm via `Anchors.swift`'s
own log line (`store lock still held after ...` or `store lock confirmed free after N check(s)`) that
the wait fired correctly rather than a blind `kickstart -k`. This is the drill STEP 2's own commit
message deferred to here, now that it can be run against the real app without the risk of doing it
first on a machine with no real deployment to protect.

**Rollback trigger**: if this drill produces a second `scd` spawn or a killed-mid-seal process, STOP —
this is exactly the corruption shape the whole arc exists to close; do not open dogfood until diagnosed,
regardless of how items 1-8 went.

## 10. Dogfood opens

Per the DIRECTIVE's own STEP 5c: no formal protocol beyond one habit — a running note of any real
question that refused-but-shouldn't-have, or felt wrong. Those become `24GROUND-P32`'s calibration
priorities and the latency budget's evidence. The eval harness stays the adjudicator; the notes become
its intake, not a private verdict of their own.

---

## Restore recipe A — file-level (fast path, use first)

```
launchctl bootout gui/$(id -u)/com.superconductor.superd 2>/dev/null
launchctl bootout gui/$(id -u)/com.superconductor.recovery 2>/dev/null
while pgrep -f 'scd\.app/Contents/MacOS/scd' > /dev/null; do sleep 1; done
rm -rf /Applications/superConductor.app
cp -R /Users/dave/ops-backup/superConductor.app.<TIMESTAMP> /Applications/superConductor.app
cp /Users/dave/ops-backup/store.<TIMESTAMP>/store.db "/Users/dave/Library/Application Support/superConductor/run/store.db"
cp /Users/dave/ops-backup/store.<TIMESTAMP>/store.db.dek "/Users/dave/Library/Application Support/superConductor/run/store.db.dek"
cp /Users/dave/ops-backup/store.<TIMESTAMP>/store.db.mission "/Users/dave/Library/Application Support/superConductor/run/store.db.mission"
cp /Users/dave/ops-backup/loadout.json.<TIMESTAMP>.bak /Users/dave/.superconductor/loadout.json
# relaunch normally
```
Works because the old binary is signed under the same identity and mission id "default" is unchanged —
`LoadOrCreatePersistentKey` (`services/seal/seal_darwin.go:290`) resolves to the same persistent
keychain item either way (see the SE-custody paragraph below). Verify restored file hashes against
`$BK/SHA256SUMS` from step 3 before relaunching.

## Restore recipe B — re-ingest fallback (if the backed-up store is itself suspect, or corruption is
suspected in the backup path)

Boot the OLD (rolled-back) binary against an EMPTY store under a FRESH mission id (never reuse
"default" for this — see the SE-custody note: reusing the id when the old DEK's status is uncertain is
exactly the risk to avoid), and re-ingest the same 261MB corpus from scratch. Slower (another ~80
minutes) but does not depend on the file-level backup being intact.

---

## Item 9 — SE-custody: key scoping, and whether deploy+re-ingest clobbers the old store

SE-custody key material is scoped by **(fixed tag `com.superconductor.seal-dek` + mission ID)** within
a keychain access group scoped to the **signing identity**, not to any binary build — `seCustodyKeyID`
and `seCustodyGroup` (`cmd/scd/provision.go:31-39`): `seCustodyKeyID(missionID) = seCustodyTag + ":" +
missionID`; `seCustodyGroup()` defaults to `"com.superconductor.app"` (overridable only by
`SC_SE_ACCESS_GROUP`, unset on this box). Both feed `LoadOrCreatePersistentKey(tag, accessGroup)`
(`services/seal/seal_darwin.go:290`), whose own doc comment states the property directly: *"the SAME
key is returned across processes/reboot, so a mission reopens under it."* **Deploying a new,
correctly-signed binary does NOT by itself clobber the old store's ability to unseal** — the new build
carries the same team/access-group entitlement (same product, same signing identity), and as long as
the SAME mission id ("default") is used, `LoadOrCreatePersistentKey` resolves to the identical keychain
item the old binary used, so a preserved `store.db`/`store.db.dek` pair stays unsealable by it. **The
real risk is the RE-INGEST step (runsheet step 7), not the binary swap**: `provisionDEKWithSE`
(`cmd/scd/provision.go:41+`) selects "first provision" vs "reopen" by whether a DEK blob already exists
at the mission's `wrappedPath` — the same path the backed-up `store.db.dek` corresponds to — so
re-ingesting under mission id "default" BEFORE that sidecar is safely copied out risks the new
provisioning pass reusing or invalidating the very key the rollback plan depends on. This is why step 3
backs up `store.db.dek` before step 7 runs, not merely before step 4's binary swap.

> AMENDMENT (2026-09-15, reviewer): STEP 1 stop MUST also quit the GUI app (osascript quit or kill of the superConductor process) after the bootouts — bootout unloads services only; a resident GUI instance survives, absorbs later `open -a` relaunches, and serves stale code (observed Sep 10 drill + Sep 15 window).
