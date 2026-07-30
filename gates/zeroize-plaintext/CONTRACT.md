# CONTRACT — the crypto-shred's THIRD half: the mission's working PLAINTEXT

**Authored by the reviewer, 2026-07-29, BEFORE any implementation exists.** OPEN-FINDINGS `24ZERO-P3`
(HIGH, prover pass 35). Nothing in this document restates `docs/`; it references it. It is the sequel to
`gates/zeroize-shred/CONTRACT.md` and it does not restate that either — §2 there (why the observer goes in
a package rather than in a `main` closure) is the same decision, made for the same reason, and it is not
re-argued here.

---

## 1. The defect this unit exists for

`24ZERO-P2`'s fix observed the two halves that had **errors to discard**. The third half has none, because
it has nowhere to put one:

```go
func (s *SealedStore) Zeroize() {          // returns NOTHING
    s.sealed.Scrub()                       // returns NOTHING
    if s.scratchStop != nil { s.scratchStop() }
    s.key.destroy()
    _ = os.Remove(s.sealed.WorkPath())
}
```

and `cmd/scd/main.go:216` now says, in the round's own voice, *"it is the plaintext scrub and **it cannot
fail**"*.

**It can, and the prover ran it.** All three measurements are in a throwaway clone, no product code
modified except where stated:

| what was run | result |
|---|---|
| `knowledge.ShredCorpusFile` over a non-writable file in a non-unlinkable directory | returns **void**; the main file **and** `-wal` survive **byte-identical**, canary present |
| `SealedDB.Scrub()` on a REAL RAM-backed mission scratch | returns **void**; `/Volumes/sc-*/work.db` **61440 bytes, canary present** |
| the exact `shredEffect` closure from `main.go:225-231`, both `cryptoshred` halves succeeding | **`shredEffect() = <nil>` → `200 {"zeroized":true}`** while the mission plaintext is readable on the still-mounted scratch |

*Honest scoping of the third, from the row: the scrub failure is REAL and mode-induced; the detach failure
was INJECTED — but it models a condition the project already discards at `ramscratch_darwin.go:39` and
already sweeps for (`SweepOrphanedScratch`, "a persistently-stuck orphan").*

**Why nothing sees it — a SHAPE mismatch, not an oversight.** The discipline `24ZERO-P2` installed is *"its
error is never discarded"*, a rule about **error values**. `SealedStore.Zeroize`, `SealedDB.Scrub`,
`shredDBFiles` and `shredFile` all return **`void`**, and *a function with no error to discard cannot be
caught by a rule about discarded errors.* `G-SHRED-a…h` are complete with respect to a contract that is
short by one half; A04 is Go-blind and there is no `|| true` to match.

**Reach.** SE custody is the shipping default and its verdict is decided entirely by the two key halves.
**PBKDF2 mode is worse**: `keyShred` is nil, so `shredEffect` returns `nil` UNCONDITIONALLY and the whole
zeroize verdict rests on the one step nothing observes.

---

## 2. Where the decisions go, and why the signatures change

**A destroy step on the irreversible path may not have a `void` signature.** That is `24ZERO-P3` fix
property (2) and it is the whole shape of this unit: a signature with nowhere to put a failure is an
unobservable claim whatever the comment above it says. `cryptoshred.Half.Destroy` is already
`func() error`; the plaintext half cannot be built out of functions that return nothing.

The observation goes in `services/knowledge` for the reason `gates/zeroize-shred/CONTRACT.md` §2 gives —
the gates can import it, and `main` cannot be imported by anything. What lands in `main` is one argument.

---

## 3. FROZEN — `services/knowledge`

```go
// ShredCorpusFile destroys a plaintext DB file and its sqlite sidecars (-wal, -shm, -journal).
// Its error is never discarded: it names every path that was still there afterwards.
// It returns nil IF AND ONLY IF nothing remains at path or at any of its sidecars.
func ShredCorpusFile(path string) error            // was: func ShredCorpusFile(path string)

// Scrub destroys the working plaintext without sealing. Same rule, same reason.
func (s *SealedDB) Scrub() error                   // was: func (s *SealedDB) Scrub()

// WorkingPlaintextGone reports whether ANYTHING remains at workPath or at any of its sqlite sidecars
// (-wal, -shm, -journal). It is an INDEPENDENT observation: it must not consult, cache or be derived
// from whatever the destruction returned.
//
// It reports (false, nil) for something still present, and a non-nil error when it cannot tell —
// which is never "it is gone". It never returns (true, err).
func WorkingPlaintextGone(workPath string) (bool, error)

// Zeroize crypto-shreds: destroys the DEK and the working plaintext WITHOUT sealing. It returns a
// non-nil error naming what survived if any part of the destruction failed. It DESTROYS; it does not
// observe — the observation is ShredHalf().Gone, and keeping them apart is the point (a Destroy that
// reports on itself is exactly the evidence 24ZERO-P2 exists to stop accepting).
func (s *SealedStore) Zeroize() error              // was: func (s *SealedStore) Zeroize()

// ShredHalf returns the mission's working PLAINTEXT as the crypto-shred's third half.
//
//	Name    "working plaintext"          — operator-facing, verbatim, in the 500 body
//	Destroy the scrub                     — Zeroize
//	Gone    an INDEPENDENT observation    — nothing remains at the working path or its sidecars,
//	                                        AND the mission's scratch DEVICE has been released
//	                                        (amended 2026-07-29, 24SWEEP-P1 — "no longer mounted" was
//	                                        the wrong word: an unmounted-but-attached RAM disk hands
//	                                        the whole mission back to an unprivileged `diskutil mount`)
func (s *SealedStore) ShredHalf() cryptoshred.Half
```

### What these gates observe

| the input | result | gate |
|---|---|---|
| `ShredCorpusFile` over a file that cannot be unlinked | error naming the path; the file and its `-wal` are still there | `G-PT-a` |
| `ShredCorpusFile` over an ordinary DB + sidecars | `nil`, and every one of them is gone | `G-PT-b` |
| `WorkingPlaintextGone` with the working DB present | `(false, nil)` | `G-PT-c` |
| `WorkingPlaintextGone` with the main DB gone and only `-wal` / `-shm` / `-journal` left | `(false, nil)` | `G-PT-d` |
| `WorkingPlaintextGone` where the entry cannot be examined | `(false, err)` — never `(true, …)` | `G-PT-e` |
| `WorkingPlaintextGone` over a genuinely empty working path | `(true, nil)` | `G-PT-f` |
| a REAL sealed mission: `ShredHalf().Gone` before and after `Zeroize` | `(false, nil)` then `(true, nil)`, and the canary is gone from the volume | `G-PT-g` |

Rows 1 and 4 are the finding: the failure that is not reported, and the `-wal` that carries the plaintext
after the main file is gone. Rows 2 and 6 are the anti-vacuity halves and they are not formalities —
`ShredCorpusFile` that always errors satisfies row 1, `WorkingPlaintextGone` hard-wired to `false`
satisfies rows 3, 4 and 5, and each of those is *an appliance that can never complete a zeroize*, which is
the worst version of this finding rather than a cautious one. Row 7 is both directions on the real thing.

### Forbidden

1. Any path on which the working plaintext is reported destroyed without `WorkingPlaintextGone` (or
   `ShredHalf().Gone`) having been asked and having answered `(true, nil)`.
2. Deriving the observation from the destruction — sharing a variable, caching the scrub's own view of
   what it removed, or letting `Gone` return what `Destroy` decided. It must be able to DISAGREE.
3. Treating the sidecars as incidental. The prover's canary was in `work.db-wal`, **103032 bytes**, with
   the main file already gone.
4. Deleting, repairing or retrying anything not named as a `Half` (`docs/00` §3 — the same rule as
   `gates/zeroize-shred/CONTRACT.md` Forbidden #3).

### The caller obligations this contract also freezes

**`cmd/scd/main.go`.** `shredEffect` passes `sealed.ShredHalf()` to `cryptoshred.Shred` as a **third
half**, alongside the key and blob halves, and returns the composition's error unchanged. The comment at
`:216-217` — *"it is the plaintext scrub and it cannot fail"* — does not survive; fix property (4) permits
deleting it or making it true by observation, and only one of those is available.

**PBKDF2 mode.** `keyShred` is nil there and `shredEffect` currently returns `nil` unconditionally, which
is the finding at its worst: the box's whole reach in that mode IS the plaintext scrub, and it is the one
step nothing observes. The shred becomes `cryptoshred.Shred(sealed.ShredHalf())` — one half, genuinely
attempted, honestly reported. `operator.ErrNothingToShred` keeps its `501` for a box with nothing wired at
all, and a PBKDF2 box with a mounted mission is not one.

**`ramscratch_darwin.go:39`.** `_ = hdiutil detach -force` is on the irreversible path once `ShredHalf` is
wired: *"the volume is still mounted"* is *"the plaintext is still there"* (fix property 3). Its failure
reaches `Zeroize`'s error rather than the floor.

---

## 4. What these gates do NOT observe

- **The HTTP status mapping and the `main` wiring.** `shredEffect` is in `package main` and cannot be
  imported. What is frozen above is the DECISION — is the plaintext gone — in a package the gates drive;
  what remains unobserved is *which halves `main` passes*, one argument on one line. Said out loud rather
  than implied, because `24ZERO-P2` was a `return nil` that survived a planted `panic()` in exactly this
  gap. The narrowing is real and it is not zero: **a `shredEffect` that simply never passes the third half
  would pass every gate here.** A tripwire declaration for this unit is **owed at acceptance** and is the
  reviewer's, not the builder's.
- **The scratch volume half, on a host with no RAM-disk support.** `G-PT-g` builds a real sealed mission
  and will skip where `OpenSealed` cannot mount one (the same host reason `record-survives-reopen sealed`
  carries `--skip unreachable` for). `G-PT-a` … `G-PT-f` are pure filesystem and run anywhere; they carry
  the finding on their own, and `G-PT-g` is what makes the volume half more than frozen text where the
  hardware allows. Measured on this host: `OpenSealed` mounts and `G-L23f` scans a real
  `/Volumes/sc-*` volume in 2.3 s.
- **A locked or captured box's filesystem behaviour.** As with the key halves, what is gated here is that
  the answer is a function of the OBSERVATION rather than of the attempt.

---

## 5. AMENDMENT — the COST of the destruction (`24STAGE-P5`, HIGH, prover pass 40)

**§3 froze what the destruction must ACHIEVE and never what it may SPEND, and *"is it gone"* is
SCALE-INVARIANT.** `shredFile` (`seal_db.go:59`) is `buf := make([]byte, fi.Size())` — the artefact's
**APPARENT** size — filled from `crypto/rand` and written back in one `WriteAt`. So an artefact with **zero
bytes on disk** costs its whole nominal size in memory, and past the allocator it is a **PANIC**
(`makeslice: len out of range`) on the one irreversible path in the product.

**MEASURED** (prover pass 40; re-measured at `f4bc76f` through the exported `ShredCorpusFile` while authoring
`G-PT-j`): 64 MB→74.6 MB, 256 MB→266.7 MB, 1 GB→1035.8 MB, 8 GB→8212.6 MB peak RSS, every one returning
`<nil>`; a 512 MiB sparse file occupying **4096 bytes on disk** cost **536,805,248 bytes** of allocation.
**FIVE production call sites** now reach this helper, including `provision_ingest.go:74` — which shreds a prior
run's COMPLETE ingested corpus at the start of **every** ingest, on a 64 GB box with a ~18-20 GB resident model.

### What §1–§4 got wrong, and it is the reviewer's

**Every fixture in this unit is a ~30-40 byte literal**, so no fixture here can distinguish a bounded
destruction from an unbounded one, and **no correctness mutant can perturb a cost** — the certified twelve all
perturb the report, the observation or the working set's membership. **And the precondition was never written
down:** the size-proportional buffer was SOUND while its only input was `work.db` on a RAM scratch whose size
the PRODUCT chose (`OpenSealed(…, scratchSizeMB)`); `gates/zeroize-staging` repointed the same helper at
durable storage under an **operator-supplied** path. The helper did not change — **its precondition silently
stopped holding**, and nothing in this regime re-examines a helper's implicit preconditions when a new caller
widens its input domain. That is the general lesson and it is recorded in
`gates/zeroize-staging/CONTRACT.md` §9 as well, because the row spans both units.

### FROZEN — the additional obligation

5. **The overwrite's WORKING SET is bounded: peak allocation is O(1) in `fi.Size()`.** No signature changes.
   It is a bound on the working set and **not** permission to skip the overwrite — an artefact that is
   unlinked without being overwritten is a bare `os.Remove` and leaves the plaintext on the medium, which is
   §1's whole reason for existing.

**ANTI-VACUITY, and it is the half that makes obligation 5 mean anything:** a bound achieved by REFUSING large
artefacts brings down the ingest path and leaves the plaintext exactly where it was. A multi-gigabyte corpus is
the ORDINARY case here. The pathological end — an artefact whose apparent size no buffer can process at all —
is gated at the fourth half in `gates/zeroize-staging` (`G-STG-l`, `G-STG-m`), where the boot path measured it.

### What §5's gate observes

| the input | result | gate |
|---|---|---|
| `ShredCorpusFile` over a 64 KiB artefact, then over a 512 MiB SPARSE one (4096 bytes on disk) | both **gone**, both `nil`, and the allocation difference **< 8 MiB** | `G-PT-j` |
| an ordinary artefact whose inode is also named elsewhere, so its bytes outlive the unlink | the bytes were **OVERWRITTEN** — the canary is not readable off the surviving name | `G-PT-j` |

**The oracle is the ALLOCATOR (`runtime.MemStats.TotalAlloc`), not the wall clock**: a clock is noisy and
machine-dependent, an allocation count is deterministic and it is the thing that kills the process. The large
fixture is SPARSE, so the gate measures the defect without a 512 MiB corpus needing to exist — which is also
the reach, since sparse files are routine on macOS.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-07-29 | **Gates reopened AT ACCEPTANCE.** `G-PT-a` amended: the refusal must name **every** path of the working set, not just the main one. `G-PT-h` and `G-PT-i` added (`g_pt_destroy_propagation_test.go`) — the destroy chain in the FAILING direction, and the `Gone` conjunct. No frozen signature changed; §3 is untouched. | `REPORT-24ZERO-P3` §3 / `H-pt-7`: the **builder measured four defect classes GREEN, 7/7**, against the accepted set — `Zeroize` returning `nil` unconditionally (this unit's own fix property (2)), `Scrub` swallowing the shred, `shredDBFiles` short-circuiting, and `Gone` dropping the scratch-volume conjunct §3 spells out. The seven gates exercised the chain's failing direction only at its BOTTOM link and its succeeding direction only at the TOP. Reviewer's blind spot, filed by the builder against gates it could not change; the four mutants in `mutants/` are the certification. |
| 1 | 2026-07-29 | Contract authored; `ShredCorpusFile`, `SealedDB.Scrub`, `SealedStore.Zeroize`, `WorkingPlaintextGone` and `SealedStore.ShredHalf` frozen before implementation. Three of the five are **signature changes from `void`**, which is the finding. | OPEN-FINDINGS `24ZERO-P3` (HIGH, prover pass 35). The sequel to `24ZERO-P2`, and its own blind spot: the rule that fix installed is about *discarded error values*, and a function returning `void` has no error to discard. `G-SHRED-a…h` are complete against a contract that was short by one half. |
| 4 | 2026-07-30 | **§5 added: the COST of the destruction.** Obligation 5 frozen (the overwrite's working set is O(1) in `fi.Size()`) and `G-PT-j` authored **RED**, with an anti-vacuity half in the same run: both artefacts must still be DESTROYED and the overwrite must still be an overwrite. No frozen signature changed. | OPEN-FINDINGS **`24STAGE-P5`** (HIGH), prover pass 40. **A reviewer defect: §3 froze what the destruction must ACHIEVE and never what it may SPEND, and "is it gone" is SCALE-INVARIANT.** Every fixture in this unit is a ~30-40 byte literal, so none of them can tell a bounded destruction from an unbounded one, and no correctness mutant can perturb a cost. The deeper cause is not this unit's: the size-proportional buffer was **sound** while its only input was `work.db` on a RAM scratch whose size the product chose, and `gates/zeroize-staging` repointed the same helper at an operator-supplied durable path — **its precondition silently stopped holding, and nothing re-examines a helper's implicit preconditions when a caller widens its input domain.** Measured: a 512 MiB sparse file occupying 4096 bytes on disk cost 536,805,248 bytes of allocation and returned `<nil>`; past the allocator it is `panic: makeslice: len out of range` with no `recover()` on the path, and `scd` dies at `main.go:120` before it binds. |
| 3 | 2026-07-29 | **`ShredHalf().Gone`'s scratch clause AMENDED: "the mission's scratch volume is no longer mounted" → "the mission's scratch DEVICE has been released."** No gate in THIS unit changes. The device-level observation is gated in `gates/L2.3` (`G-L23q`/`G-L23r`/`G-L23s`) rather than here, and the cross-reference is deliberate: `24SWEEP-P1` is a SEAM finding — two teardowns of one resource in two units, compared by nothing — so the property lives with the RESOURCE (L2.3 owns the RAM scratch and the sweep) and this contract points at it, instead of each unit assuming the other holds it. `G-L23r` is the arm that watches this unit's half. | OPEN-FINDINGS **`24SWEEP-P1`** (HIGH, prover pass 36). The word "mounted" was mine, and it named the exact proxy the finding is about. **MEASURED at authoring: this half is not currently WRONG** — `G-L23r` is GREEN, because the mission's own teardown really does `hdiutil detach -force`, so `Gone`'s `os.Stat` answer happens to coincide with the truth. It is right by luck of what sits underneath it, and `G-PT-g` would not have noticed the day that changed: the finding's own measurement is a sweep that reported `errs=[]` over a device still holding a readable canary. |
