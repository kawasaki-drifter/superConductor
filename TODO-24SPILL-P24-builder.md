# TODO — `24SPILL-P24` (`gates/seal-absence` + `G-DEK-i`)

**Gated by:** `REVIEW-r62-gate-24SPILL-P24-seal-absence.md`. Unit `gates/seal-absence` (4 arms) plus the
`gates/provision-dek` amendment `G-DEK-i`. Row is `OPEN · REVIEWER (gate first; then BUILDER)`.

**Baseline measured at `ec8997e9` before a line was written:**

```
$ go test -tags gate -count=1 -run 'TestGAbsA|TestGAbsB|TestGAbsC' ./gates/seal-absence/
--- FAIL: TestGAbsA_...  (4.04s)
    SETUP: mission "g-abs-a" sealed ... — 57372 bytes of ciphertext, 3 authenticated record rows inside.
    G-ABS-a FAILED (24SPILL-P24): ... openErr=<nil> rows=0 verifyErr=<nil>
    (G-ABS-b, G-ABS-c PASS)
$ go test -tags gate -count=1 ./gates/provision-dek/
--- FAIL: TestGDekI_TheStoreAxisIsNotAWildcard
      present x present : blobLen=30 state=1 refused=false
      present x ABSENT  : blobLen=30 state=1 refused=false     <- indistinguishable
      absent  x present : blobLen=0  state=0 refused=true
      absent  x absent  : blobLen=0  state=2 refused=false
    (the other 8 arms PASS)
```

---

## 1. What the exam actually forces (read off the arms, not off the prose)

`G-ABS-a` and `G-ABS-c` both call **the identical 4-argument `knowledge.OpenSealed(sealedPath, dek, id,
scratchMB)`** with no extra arguments, and demand **opposite outcomes**:

| arm | on-disk state at the call | required |
|---|---|---|
| `G-ABS-c` | store absent, nothing ever sealed here | **succeed** (first provision) |
| `G-ABS-a` | store absent, a mission WAS sealed here | **refuse** (or report the loss) |

So the discriminator **cannot** come from the caller. `CONTRACT.md` §2's shape (b) — *"the operator's
invocation states which request this is"* — is not reachable by these arms on its own, and shape (a) —
route `dekblob.Inspect`'s verdict — is SE-custody-only while `G-ABS-d` drives PBKDF2. **Shape (c) is the
only one that satisfies all four arms: a commitment artefact published at the first successful `Seal`.**
It is also the finding's own arm (b): *"PBKDF2 mode has no companion artefact and so no discriminator at
all — needs a mission marker beside the store."*

## 2. The plan

1. **`services/knowledge/seal_commitment.go` (new).** `<sealedPath>.mission` — a fixed magic string
   **sealed under the mission key** (`Encrypt`/`Decrypt`, AES-256-GCM). Presence answers *"a mission has
   been sealed at this path"*; the AEAD means it cannot be **forged** by a writer who has never held the
   key. Absence is decided by `os.Lstat` (`24PROV-P5`: a dangling symlink is not an absence).
2. **`SealedDB.Seal()`** publishes/refreshes the commitment **after** the ciphertext lands.
   **At `Seal`, never at open** — the blob/store window is a whole session long, and a commitment written
   at open would brick every box interrupted during its first mission (`REVIEW-r62` §3).
3. **`OpenSealedDB()`'s `fs.ErrNotExist` arm** consults it. `(false, nil)` — positive evidence that
   nothing was ever sealed here — is the ONLY answer that permits the cold open. Present, or
   *"I could not tell"*, REFUSES.
4. **`core/dekblob.Inspect`** consults the store axis on the blob-PRESENT diagonal too, returning a third
   `State`. **Not a refusal** — that is the brick `REVIEW-r62` §3 measured and the reviewer's own
   partial disagreement with the finding's ranked arm (a).
5. **`cmd/scd/provision.go`** handles the third state (unwrap, exactly as `Reopen`) and says so at boot.
6. **`services/knowledge/store.go:219-222`** — *"it terminates only at the seal"* — make it true or name
   the residue. `REVIEW-r62` §7 puts this in the builder lane and says explicitly that no gate covers it.

## 3. Order, and what blocks what

| # | item | blocks | state |
|---|---|---|---|
| 1 | `seal_commitment.go` + its own (non-counting) tests | 2, 3 | DONE |
| 2 | `Seal()` publishes | 3 | DONE |
| 3 | `OpenSealedDB` refuses ⇒ `G-ABS-a` | 5 | DONE |
| 4 | `dekblob` third state ⇒ `G-DEK-i` | 5 | DONE |
| 5 | `cmd/scd` wiring ⇒ `G-ABS-d` | — | DONE |
| 6 | `store.go` prose | — | DONE |
| 7 | tree-wide serial sweep (`-p 1`, `H-b60-12`) | — | DONE |

## 4. Rot hazards guarded BEFORE editing (every fix is a candidate rot event)

Read out of the mutant scripts, not remembered:

- `core/dekblob/dekblob.go` — `g-dek-d`/`g-dek-e` require the literal `return blob, Reopen, nil`;
  `g-dek-h`'s over-apply check requires `grep -cF 'return nil, FirstProvision, nil'` to be **1**
  pre-mutation. Both preserved.
- `services/knowledge/seal_db.go` — `g-br-b`/`g-br-c` require `case errors.Is(err, fs.ErrNotExist):`,
  `ct, err := artefact.ReadWhole(sealedPath, bound)` ×1, `bound, ok := availableBytes(...)` ×1,
  `func OpenSealedDB(...)` ×1, and the `"superconductor/core/artefact"` import ×1. All preserved.
- **`g-pt-f`'s post-mutation self-check is `grep -qF 'if errors.Is(err, fs.ErrNotExist) {'` must NOT
  match `seal_db.go`.** There is exactly **one** such line today (the one it deletes). **A second copy
  anywhere in that file rots it.** The new code therefore never writes that literal form.
- `services/knowledge/sealed_open.go` — `g-br-c` requires `derr := detachOnFailure()` ×**3**. Not touched.
- `gates/durable-channel` G-DUR-b parses every `.go` file in production packages: no `log.`, no
  `os.Stdout`/`os.Stderr` in `services/knowledge`. The new file returns errors and logs nothing.

## 5. HOLES

- **`H-b63-1` — `G-ABS-d`'s mechanism forecloses the option `CONTRACT.md` §4 says it leaves open.**
  §4 states a `log.Fatalf` and *"a quarantined boot that still answers `/v1/status` and
  `/v1/operator/zeroize`"* both satisfy P1. The arm decides "served" by whether **`.run/address`
  appears** — and a quarantined boot that answers any HTTP surface **must** publish an address, because
  that file is how anything reaches the box. So the arm is greenable only by the fail-closed shape. I
  built the fail-closed shape (it is in-contract and it is what `provisionSealedStore` already does for
  every other seal failure), but the contract's claim of equivalence is not true of its own arm.
- **`H-b63-2` — the recursion's next level, and it is `H-r62-2` measured rather than predicted.** The
  commitment is one filename over from the store and a writer who deletes one deletes both. The AEAD
  buys something real (it cannot be **forged**) and nothing at all against **deletion**. §5 says this
  unit does not gate that level; §7 of the REPORT says what would.
- **`H-b63-3` — `dekblob.Inspect`, blob present + store UNEXAMINABLE, has no row in the truth table.**
  Rows 1/2 are store present/absent; row 7 is blob-absent + store-unexaminable. I chose `Reopen` (the
  status quo, row 1's answer) rather than a refusal, because the consequence here is *unwrap the blob
  that already exists*, not *mint a DEK over a mission* — the asymmetry that justifies `inspectStore`'s
  refusing default arm does not hold on this diagonal. Argued in the REPORT; the row is the reviewer's.
- **`H-b63-4` — a legitimate operator re-provision at the same path now refuses.** `rm store.db` to start
  a fresh mission in a live run dir leaves the commitment, and the next boot refuses. `scripts/run-stop.sh`
  is unaffected (it `rm -rf`s the whole `.run/`). The recovery route is §6's obligation and is answered in
  the REPORT.
- **`H-b63-5` — `H-r62-1` (durability) is real and I did not widen scope to it.** A box power-cycled
  mid-mission has no store AND no commitment, so it reads cold by the same mechanism, with no attacker.
  The commitment is written at `Seal` precisely so that the interrupted-FIRST-session box is not bricked,
  and the same choice is what leaves this open. Named, not fixed.
