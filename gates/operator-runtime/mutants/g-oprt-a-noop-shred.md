# Mutant: g-oprt-a-noop-shred — HISTORY. The runnable mutant is `g-oprt-a-noop-shred.sh`.

> **SUPERSEDED 2026-07-29.** The payload below names `keyShred`, a symbol `24ZERO-P3` deleted:
> `cmd/scd/main.go` now assembles `shredHalves` (SE key, wrapped blob, working plaintext) and hands them
> to ONE `cryptoshred.Shred`. **The builder found it and could not fix it, because it is in `gates/`**
> (`REPORT-24ZERO-P3` `H-pt-5`/`H-pt-6`) — third round running that the standing "grep `gates/*/mutants/`
> for every call site a contract renames" practice has caught reviewer-owned rot.
>
> A `.md` mutant cannot rot LOUDLY: nothing runs it, so nothing objects when its payload stops describing
> any code, and `--verify-coverage` counts the file either way. That is `docs/04` #3 — a name pointing at
> nothing — inside the mechanism built to catch names pointing at nothing. So it is now a script that
> applies, verifies against CODE, builds the product, and fails the pass when its anchor stops matching.
>
> **This file is kept, not deleted:** the 2026-07-27 certification below is a real measurement of a real
> gate, and the vacuity history in its last paragraph is worth more than the space it takes. What it is
> NOT is a live mutant.

**Target:** G-OPRT-a (24ZERO-P1 runtime zeroize trigger).

**Defect injected (2026-07-27 shape, no longer in the tree):** in cmd/scd/main.go, replace the shred
effect with a no-op:
```go
shredEffect := func() error {
    _ = keyShred // MUTANT: no shred
    return nil
}
```
The runtime trigger still returns 200 on a valid grant, but NOTHING is crypto-shredded.

**Why the gate must RED:** the 200 from the trigger is not the property — the crypto-shred EFFECT is.
With the shred neutered, the working store survives, so the store-backed read /v1/library still returns
200 (the daemon can still serve the mission). G-OPRT-a asserts that a store-backed read AFTER a valid
zeroize must NOT return 200 (the store must be destroyed → read errors 500).

**Certified RED (2026-07-27):** with the no-op shred, G-OPRT-a fails:
"after a valid zeroize, the store-backed read /v1/library still returned 200 — the store was NOT destroyed."
Against the real (shredding) binary the same read returns 500 and the gate passes. So the gate observes the
EFFECT (store destroyed), not the trigger's 200.

**History:** the FIRST effect assertion (200-with-rows) was VACUOUS — the provisioned store is empty, so
empty-vs-empty passed the mutant. Caught by running this mutant; fixed to assert on read STATUS (200 = the
store survived = fail). A gate that a mutant survives is not a gate.
