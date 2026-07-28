# REPORT-24REC-P3 — genesis anchor + record_keyed marker (builder)

Fixes reviewer-gated `24REC-P3` (`gates/L2.2/g_l22i_keyed_anchor_delete_test.go`, RED at HEAD `2b74158`).
Root cause of OPEN `24PROV-P2` (same `!present` branch). Commit `fea244b` on `main`.

## What I built

`VerifyRecord`'s `!present && count==0` branch returned nil (cold) without ever consulting keyed state, so on a
KEYED (production sealed) store `DROP TABLE record; DROP TABLE record_anchor` → reopen → both recreated empty →
reads byte-cold though N authenticated rows were destroyed. The MAC authenticates a **present** anchor (defeats
FORGE); absence is adjudicated before the MAC is read (defeats nothing).

The reviewer's prescribed shape — "a genesis anchor persisted at keying so `present==false` while keyed is
tamper, not cold" — needs a second mechanism to be *sufficient*, and I built both:

1. **`record_keyed` marker** (`store.go` schema): a single MAC'd row (id=0) in a table SEPARATE from
   `record`/`record_anchor`, so the drop-both that destroys the trail **leaves it**. Its survival is what tells
   `VerifyRecord` "the anchor's absence here is a WIPE of a keyed store, not a genuinely-cold appliance."
2. **Genesis anchor** (`record_chain.go` `ensureKeyedGenesis`, called from `InstallAnchorKey`): on the FIRST
   keying, persist marker + a genesis anchor row (`count=0`, `tail=genesis`, MAC'd), so a **cold keyed** store
   reads `present=true` and verifies clean. Idempotent by the marker: once the marker exists, `InstallAnchorKey`
   NEVER re-mints the genesis — so a wiped anchor **stays absent** and is detectable (this is the crux; a naive
   "write genesis if anchor absent" would re-hide the wipe on reopen).
3. **`VerifyRecord`** `!present && count==0`: consult the marker — keyed ⇒ tamper, never-keyed ⇒ cold.

Supporting: `InstallAnchorKey` now returns `error` (was `void`; not a frozen CONTRACT signature — every call
site used it as a statement, all still compile). `SealedStore.InstallAnchorKey` propagates; re-armed inside
`ReopenCorpus` (then `carryRecord` overwrites the genesis with the real carried anchor) and error-checked at
`provision.go`. Corrected the FORGE-vs-DELETE overstatements at `record_chain.go` (HONEST LIMIT + `anchorMACKey`
notes), `store.go` schema, and `sealed_open.go` `anchorKey` field, plus an appended CONTRACT change-log row.

### Why this is the ONE reconciliation of teeth + both controls
- **teeth** (drop-both, keyed) RED→GREEN: marker survives, anchor absent ⇒ tamper.
- **cold control** stays GREEN: genesis anchor persisted ⇒ `present=true` ⇒ clean (a blanket "keyed && !present ⇒
  refuse" would brick a fresh cold box — foreclosed).
- **drop-record-only control** stays GREEN: anchor survives ⇒ `present=true` ⇒ existing N-vs-0 count mismatch
  fires; marker is not consulted, so the fix cannot green the teeth by weakening the surviving-anchor cross-check.

## Gate state / commands run

```
go build ./...                                                              # OK
go vet ./services/knowledge/ ./cmd/scd/                                     # OK
go test -tags gate -count=1 -p 1 -run 'TestG_L22[hi]' ./gates/L2.2/         # ok (i teeth + controls green, h green)
go test -tags gate -count=1 -p 1 ./gates/L2.2/ ./gates/provision-reopen/    # ok  (full L2.2 + record-carry reopen)
go test -count=1 -p 1 ./services/...                                        # ok
```

**Non-vacuity (my rule — proved the teeth bites before trusting green):** `git stash` of the four product files
(gate + fixture unchanged) → `TestG_L22i_KeyedDropBothDetected` **FAILS** ("verified CLEAN … 3 authenticated rows
destroyed"); `stash pop` → GREEN. The fix is load-bearing, not a fixture-injected pass.

## HOLES

- **The `record_keyed` marker is itself a table a DDL attacker can `DROP`.** An attacker who drops all three
  (`record`, `record_anchor`, `record_keyed`) returns the store to cold-shaped. This is the same recursion the
  anchor already has — any in-DB witness to "rows once existed" can itself be dropped; it terminates only at the
  seal / hardware root of trust (docs/00 §3, the at-rest confidentiality backstop). The gate scopes the
  drop-both of `record`/`record_anchor` (the case 24REC-P2's closure claimed to cover); the marker closes
  exactly that. Named as the honest residual, not manufactured a gate for it.
- **24PROV-P2 (reopen route) vs this direct drop-both.** The reviewer called the genesis anchor the shared
  root-cause close. `carryRecord` (already built/accepted) covers the online-reopen route by carrying the record
  across the swap; my genesis+marker additionally means a reopened keyed store that carried nothing is still
  keyed-marked, and a direct drop-both on it is caught. `gates/provision-reopen` stays GREEN through the change.
  24PROV-P2 remains OPEN·REVIEWER awaiting Dave's Status; I did not manufacture a new gate for it.
- **CONTRACT change-log correction: I APPENDED, did not rewrite.** The reviewer asked the builder to "correct …
  the 24REC-P2 closure note." I added a new dated correction row rather than editing the frozen 2026-07-27 row,
  preserving the append-only audit trail (docs/06 §3). The historical OPEN-FINDINGS CLOSED 24REC-P2/24WIRE-P1
  rows I left untouched — those are Dave's Status domain. If the reviewer wants the historical row struck
  through in place, that is a reviewer/Dave call.
- **No per-round tripwire observer.** Same standing residual as G-L22h / guard-output: `G-L2.2i` proves teeth
  when run under `-tags gate`, but is not in the `just tripwire` `-run` subset. I did not wire a source-regex
  proxy (the "green over a regression" antipattern). Left as the genuine prover/operator design tension —
  parallel to the OPEN 24TRIP-P3.

## Nothing in GATES.md / CONTRACT.md I think is wrong
The gate pair forces the fix shape by effect exactly as intended; the two controls are load-bearing, not
decoration. No objection.

Awaits reviewer mutant pass over the three `G-L22i` tests + `/v1/status` `exercised`.
