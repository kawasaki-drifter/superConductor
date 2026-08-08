# TODO — 24SPILL-P25 (`gates/seal-checkpoint`) + 24SPILL-P26 (`G-ABS-e`)

**Round:** builder pass on `41279387`, gated by `REVIEW-r63-accept-seal-absence-gate-24SPILL-P25-P26.md` §6.
**Units:** `gates/seal-checkpoint` (NEW, `G-CHK-a` RED) and `gates/seal-absence` amendment (`G-ABS-e` RED).

Measured at HEAD before any edit:

```
$ go test -tags gate -count=1 ./gates/seal-checkpoint/
--- FAIL: TestGChkA_ASealOverADroppedRecordDoesNotReopenClean (4.51s)
    ... openErr=<nil> rows=0 verifyErr=<nil>   (57372 bytes of ciphertext)
FAIL	superconductor/gates/seal-checkpoint	18.952s     (G-CHK-b/-c/-d green)
```

---

## 1. THE DESIGN, decided before any code, and the one decision that matters

**The naive reading of `CONTRACT.md` §3.3 — "capture it inside `Seal`" — is a BRICK, and it is the first thing
to write down.** `Seal()` runs after `Store.Close()`, and the only thing it can read at that moment is
`work.db` — *the very file the attacker just rewrote.* A checkpoint READ OUT OF THE WORKING DB AT SEAL TIME
records `0` over a dropped record, matches `0` at the reopen, and greens `G-CHK-a` while changing nothing.
⭐ **A CHECKPOINT DERIVED FROM THE ATTACKER'S OWN ARTEFACT IS NOT A CHECKPOINT.** §3.3's real content is its
second clause — *"from the store's own authenticated state, so that a scratch-writer cannot make the two
disagree"* — and the only state on this box a scratch writer cannot reach is **this process's memory**.

So the fix is a **high-water mark maintained by the record's own writer**:

- `Store` carries `(count, tail)` — advanced ONLY by a committed `Append`, from the value `updateAnchorTx`
  signed, never re-read from the table (24REC-P6's derivation rule, one artefact along);
- `Seal` writes that mark into the ciphertext, **ahead of the DB image and outside it**;
- the next `OpenSealed` decrypts, reads the mark, and compares it against the record it actually got.

**WHERE IT LIVES: a header inside the ciphertext, NOT a second file beside it.** `CONTRACT.md` §3.2 blesses
either. The header wins on three measurements, not on taste:

1. **It cannot be deleted.** The `.mission` commitment's disclosed residual (`H-r62-2`) is that a writer who
   can delete the store can delete the companion. A checkpoint in a companion file inherits that residual —
   and here it is worse than for `24SPILL-P24`, because the store is still PRESENT, so deleting the companion
   would leave nothing to refuse on and the whole fix is bypassed by one `rm`. Inside the ciphertext it is
   under GCM: altering it is a content tamper, and `gates/L2.3`'s seven arms already refuse those.
2. **It adds no artefact to the run dir**, and `G-ABS-e` — the OTHER row this round — plants junk on every
   name it finds there. A new sidecar would be a new brick surface bought in the same commit as the fix for
   the last one.
3. `docs/01` §7 — at rest the store is ONE FILE. A second one was already a cost paid once.

---

## 2. PRIORITISED — what blocks what

| # | item | blocks | state |
|---|---|---|---|
| 1 | `seal_checkpoint.go`: `recordCheckpoint`, the envelope framing (magic + length + JSON + DB image), encode/decode, the legacy (headerless) reading | 2,3,4 | |
| 2 | `Store`: the high-water mark — advanced in `Append` under `appendMu` from `nextSeq`/`rowHash`; `recordExtent` (the DB's own answer) for the comparison | 3,4 | |
| 3 | `Seal` captures the mark and writes the envelope; `OpenSealedDB` decodes it; `OpenSealed` COMPARES and refuses | 5,6 | |
| 4 | `ReopenCorpus`: carry the mark across the corpus swap, under the old store's append lock | 6 | |
| 5 | **P26** — a RECOVERY sentence on all three of `missionWasSealedHere`'s non-absence returns | 7 | |
| 6 | `gates/seal-checkpoint` green 4/4 | 7 | |
| 7 | `gates/seal-absence` green 5/5, then the tree-wide baseline | — | |

**Item 4 is not optional and it is not tidiness.** `carryRecord` is documented as best-effort — *"a row
appended concurrently during the carry may be missed"*. With a mark that outlives the swap, that accepted
edge stops being a silently-lost row and becomes a REFUSAL ON THE NEXT BOOT with no operator act behind it —
i.e. exactly `24SPILL-P26`, manufactured by the fix for `24SPILL-P25`. Holding the old store's `appendMu`
across the carry closes the race instead of inheriting it.

---

## 3. HOLES

*(filled as they are found; the REPORT is where they are argued)*
