# Mutant: g-oprt-a-noop-shred

**Target:** G-OPRT-a (24ZERO-P1 runtime zeroize trigger).

**Defect injected:** in cmd/scd/main.go, replace the shred effect with a no-op:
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
