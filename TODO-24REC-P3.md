# TODO-24REC-P3 — genesis anchor at keying (builder)

Reviewer word: `REVIEW-24REDACT-P3-accept-24REC-P3-gate.md`. Gate `gates/L2.2/g_l22i_keyed_anchor_delete_test.go`
gated RED at HEAD. Fix property (reviewer): write a genesis anchor (count=0, MAC'd) at InstallAnchorKey so
`present==false` while keyed is tamper, not cold. Closes 24REC-P3 AND root-causes OPEN 24PROV-P2 (same `!present`
branch via reopen route).

## Root cause
`VerifyRecord`'s `!present` branch (record_chain.go:280-287) returns nil for `count==0` without consulting keyed
state. On a KEYED store, `DROP TABLE record; DROP TABLE record_anchor` → reopen → both recreated empty →
present=false,count=0 → reads cold though N authenticated rows were destroyed.

## Design (the ONE reconciliation of teeth + both controls)
Genesis anchor alone is not enough: after drop-both+reopen, InstallAnchorKey would re-write the genesis and hide
the wipe. Need a marker that SURVIVES drop-both (the gate drops only `record`+`record_anchor`):

1. New table `record_keyed` (id=0, mac) — persistent "this store was committed to keyed mode". Survives the
   drop-both because the gate drops only record/record_anchor.
2. `InstallAnchorKey` (now returns error): on FIRST keying (marker absent) → write marker + genesis anchor
   (count=0, tail=genesis, MAC'd). On reopen (marker present) → NO-OP: never re-write genesis, so a wiped
   anchor stays absent → detectable.
3. `VerifyRecord` `!present && count==0`: if `record_keyed` present → TAMPER; else cold/clean.

Trace: COLD → genesis persisted → present=true → clean. TEETH → marker survived, anchor dropped → present=false
+ marker → tamper. DROP-REC-ONLY → anchor survived → present=true → count mismatch → tamper. g_l22h (unsealed,
no key, no marker) → cold branch unchanged.

## Tasks
- [ ] schema: add `record_keyed` table (store.go migrate).
- [ ] `InstallAnchorKey(key) error` + `ensureKeyedGenesis` + `keyedMarkerPresent` (record_chain.go).
- [ ] VerifyRecord `!present` branch consults marker.
- [ ] SealedStore.InstallAnchorKey returns error; ReopenCorpus + provision.go handle it.
- [ ] gate GREEN: `go test -tags gate -count=1 -run 'TestG_L22[hi]' ./gates/L2.2/`
- [ ] regression: full L2.2 suite + provision-reopen gate (record carry across reopen).
- [ ] correct overstated comments: record_chain.go:53-57/128, sealed_open.go:26-29, store.go schema; append
      CONTRACT.md change-log correction row (append-only, don't rewrite frozen rows or touch gate tests).

## HOLES
- The `record_keyed` marker itself can be `DROP TABLE`d by a DDL attacker who also drops it, returning to
  cold-shaped. Same recursion the anchor has — terminates only at the seal/hardware. Gate scopes drop-both of
  record/record_anchor only; noted as the honest residual.
