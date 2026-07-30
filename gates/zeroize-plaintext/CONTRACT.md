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

## 6. AMENDMENT — THE BOUND BELONGS TO THE DESTRUCTION (`24STAGE-P6`, HIGH, prover pass 41)

**§3 froze what `ShredCorpusFile` must ACHIEVE at a path and never what it may not TOUCH, and every
containment bound this product has lives in the OTHER unit's traversal — which only one of the six callers
of the destruction performs.** `shredFile` is `os.OpenFile(path, os.O_WRONLY, 0)`, and **open(2) follows a
symlink**. `ShredCorpusFile` → `shredDBFiles` → `shredFile` has no traversal on its path, so `24STAGE-P3`'s
and `24STAGE-P4`'s measured defects are both reachable again, at a different call site, **with their fixes in
place and GREEN**.

**MEASURED** (prover pass 41), four escapes at this importable layer, with the verbatim path construction
from each production call site (`provision_ingest.go:74/90/111`, `cmd/scd/main.go`, `sealed_open.go:87`),
oracle = the operator's file OUTSIDE the staging directory:

| the plant, at a FIXED predictable name | `ShredCorpusFile` | the operator's file |
|---|---|---|
| symlink at `corpus.db.staging` | `<nil>` | **OVERWRITTEN** with `crypto/rand`, then unlinked |
| symlink at the `-wal` SIDECAR name (`shredDBFiles` walks four fixed paths per call) | `<nil>` | **OVERWRITTEN** |
| **hard link, `Nlink=2`** — no link to follow and no path to compare | `<nil>` | **OVERWRITTEN at every name** |
| symlink at `corpus.db` | `<nil>` | **OVERWRITTEN** |

**AND END TO END ON THE SHIPPED BINARY:** real `scd`, real HTTP, real token — the boot sweep logged *"BOOT
SWEEP FAILED … it was NOT followed (whatever is at the far end is untouched)"*, and then
`POST /v1/provision/ingest` answered **HTTP 422 `ingest refused (fail-closed): … nothing written`** while the
operator's file outside the bound went from 64 canaries to **1984 bytes of `crypto/rand`**, with the link
unlinked so nothing remained to name it. *The same boot that printed a paragraph explaining that following
that link would be catastrophic followed it on the next request.*

**AND IT IS THE GUARD THAT MAKES IT POSSIBLE.** `classifyLink` refuses an outbound link — *"NOT followed …
NOT destroyed"* — so it **leaves the link in place** (measured: still there after the sweep, target intact).
The guard is correct, and its correctness preserves the lever for the caller that has no guard.

### What §1–§5 got wrong, and it is the reviewer's

**The two units split the destruction by which PROPERTY they own, and containment went to the unit that owns
the TRAVERSAL.** `gates/zeroize-staging`'s three containment gates and all eleven of their certified mutants
drive `ShredStagingDir`/`StagingHalf` and perturb `scanStagingDir` — which `ShredCorpusFile` **does not
call**. This unit owns `shredFile` and owned it for the REPORT (`24ZERO-P3`) and then for the COST
(`24STAGE-P5`), **never for containment**; its only `os.Link` was an INSTRUMENT for peeking at the overwrite.
And the file KNOWS: it says *"shredFile opens O_WRONLY and open(2) follows a symlink"* **twice**, as a reason
to bound the traversal. Nothing drew the conclusion that **the hazard is in the DESTRUCTION and travels with
every caller.** `ShredCorpusFile` was exported out of this unit for a caller in `cmd/scd` — the same
`cmd/scd` × `services/knowledge` seam `staging_shred.go:16` names as the second reason `24STAGE-P1` survived
five reviewer rounds, one rotation on and INSIDE the fix.

### FROZEN — the additional obligations

11. **The destruction never opens a NAME that is a link.** A path it was pointed at that is a symlink is a
    **REFUSAL THAT NAMES IT**: not followed, the target's bytes untouched, and **not reported clean**. `nil`
    means *"nothing carrying mission content remains here"*, and a path leading out of the directory the
    appliance was pointed at is the one thing this destruction cannot say that about — if the ingestion
    program wrote the corpus THROUGH the link, the mission's plaintext is on durable storage where the
    zeroize will never reach it (`24STAGE-P3` obligation 3's own sentence, one layer down).
12. **Every property a bound rests on is decided about the OBJECT THAT GETS WRITTEN, not about a path.**
    `fstat` the descriptor the overwrite will use — it is a regular file, and its bytes have exactly ONE
    name. An artefact whose bytes are reachable from a second name is refused and named, **not overwritten
    and not unlinked** (the alternative is already foreclosed in `gates/zeroize-staging` §7: removing the
    extra name without overwriting leaves bytes readable at a name the product cannot tell apart from the
    mission's own corpus).

**Obligation 12 cannot replace obligation 11, and this is measured rather than argued:** an `fstat` on the
descriptor obtained BY FOLLOWING the link reports `nlink=1 dev=16777230 regular=true` — **the descriptor
looks perfectly legitimate because it describes the TARGET** — so all five bounds re-checked on it would
pass. **And obligation 11 cannot replace obligation 12:** a hard link is not a symlink, there is nothing to
follow, and `O_NOFOLLOW` opens it happily. `O_NOFOLLOW` gives `ELOOP` on a link and `<nil>` on an ordinary
file (both measured, prover pass 41). No signature changes.

**ANTI-VACUITY, and it is the half that makes both obligations mean anything:** an in-bound ordinary corpus
AND every sidecar must still be destroyed and still report `nil`, at the exact paths the product constructs.
A bound that refuses the ordinary case is `24STAGE-P4`'s refusal used as an excuse — it takes down
`provision_ingest.go:74`, which shreds a prior run's COMPLETE ingested corpus at the start of **every**
ingest, and leaves the plaintext exactly where it was.

### What §6's gate observes

| the input | result | gate |
|---|---|---|
| `ShredCorpusFile` over a path that is a SYMLINK to the operator's file outside | the operator's bytes **intact**; non-nil naming the path | `G-PT-k` |
| `ShredCorpusFile` over an ordinary corpus whose `-wal` NAME is a symlink outside | the operator's bytes **intact**; non-nil; **and the corpus beside it destroyed** | `G-PT-k` |
| `ShredCorpusFile` over a regular file with `Nlink=2` whose other name is outside | the operator's bytes **intact**; non-nil; the entry **not unlinked** | `G-PT-k` |
| `ShredCorpusFile` over an in-bound corpus + `-wal`/`-shm`/`-journal`, one name each | `nil`, and every one of them gone | `G-PT-k` |

**Row 3 is the one that needs no race.** The prover also measured the guarded site failing TEMPORALLY — a
432 MB in-bound artefact shredding first, with the second entry swapped for an outbound link mid-stream,
`cryptoshred.Shred` = `<nil>`, `Gone()` = `(true, <nil>)`, OVERWRITTEN — and the trigger has to fire on the
first overwrite having STARTED, because waiting for it to VANISH loses the race every time. ~~That window is
closed by the same two obligations and is deliberately NOT the fixture~~: a gate whose verdict depends on
winning a race is a gate that reports flake. `ShredCorpusFile` over a planted link at a fixed name is
deterministic and it is the same defect at the same line.

> **[RETRACTED 2026-07-30 — change log #7. THE STRUCK SENTENCE IS FALSE AND IT IS THE REVIEWER'S.]**
> `O_NOFOLLOW` constrains **only the final component** of a pathname; every intermediate directory is
> re-resolved by the kernel at `open(2)` time, so obligations 11 and 12 close the window **on the final
> component only**. Measured false at `2b80fce` with both units green: an intermediate directory swapped for a
> symlink mid-destruction put `crypto/rand` through a 69 MB operator file outside the root, **observed in
> flight**, with `Shred` → `<nil>` and `Gone()` → `(true, <nil>)` (OPEN-FINDINGS `24STAGE-P7`, prover pass 42).
> The product carried this claim at `staging_links_unix.go:32-33` and `seal_db.go:185-189`. The obligations
> themselves are unaffected and `G-PT-k` stands; the axis is frozen as obligation 11 of
> `gates/zeroize-staging/CONTRACT.md` §12 and gated by `G-STG-o`, in the unit that owns the classification.
> **The second half of the struck passage stands, and it is what made the repair possible:** a race can be
> gated when the fixture **proves its ordering from the filesystem** rather than assuming it. Declining the
> fixture was defensible; recording a declined fixture as a closed property is what let this survive a round.

### What §6's gate does NOT observe, said out loud

- **The FILESYSTEM axis at this entry point.** `gates/zeroize-staging` obligation 10 (`st_dev` against the
  resolved root) stays with the traversal, because `ShredCorpusFile` has no root to compare against. The
  residual is an artefact whose device differs at one of the FIXED names the callers construct — which on
  macOS requires mounting onto a regular file's path, and which the sixth-axis question (`H-stg-1`: whether
  the product owns `--provision-staging-dir` exclusively) subsumes. Recorded, not gated, and not repaired by
  inventing a bound the exported signature cannot express.
- **The remaining four call sites, individually.** The gate drives the one exported entry point; the other
  four reach `shredFile` through it or through `shredDBFiles`. What is unobserved is a SIXTH caller arriving
  that bypasses `shredFile` altogether — which is this row's own shape, and the reason obligation 11 is
  written about *the destruction* rather than about *ShredCorpusFile*.

---

## 7. AMENDMENT — the destruction TERMINATES AT EVERY ENTRY POINT (builder hole `H-p6-1`)

**The builder measured this at HEAD before it changed a character of product code, said nothing gated it, and
could not gate it itself** (`REPORT-24STAGE-P6-builder.md` §5):

```
ShredCorpusFile over a FIFO at <staging>/corpus.db.staging   ->   HAS NOT RETURNED after 8s
```

`G-STG-k` gates exactly this hang — **in the traversal.** `ShredCorpusFile` performs none, so **the one
irreversible act in the product hung forever**, with no timeout, context or deadline anywhere on the path, over
an entry planted at a **fixed predictable name** by anyone able to write the operator-supplied staging
directory. `provision_ingest.go:74` runs that helper at the start of **every** ingest, so
`POST /v1/provision/ingest` never answers; at boot the same helper is reached before the daemon binds, so the
appliance never serves and launchd's `KeepAlive` cannot tell a wedged process from a working one.

**It is §6's own sentence on a seventh axis** — a bound in the TRAVERSAL does not travel to the DESTRUCTION —
and §6 is where it should have been noticed: the row listed four escapes at this entry point and the fifth shape
is *the entry that cannot be opened at all.* The reviewer's §6 escape table reads as though the four are the
set, and the builder said so (its §7(1), and it is right).

**It is FIXED, as a side effect.** `O_NONBLOCK` turns the block into `ENXIO` and `openFoundNothingWritable`
refuses it by name; a pipe that *does* open is refused by `descriptorRefusal`'s entry-type clause. **A property
that is only true by accident is one commit from being false again** — which is precisely the state §5's own
change-log row says no fix may be left in — and the flag it rests on reads like a performance preference to
anyone who has not read the measurement.

### FROZEN — the additional obligation

13. **The destruction TERMINATES over an entry it cannot process, at every entry point, and an entry it cannot
    process is a REFUSAL THAT NAMES IT and is LEFT WHERE IT IS.** Neither overwritten nor unlinked: this is
    obligation 12's treatment, and it applies whether the object never yielded a descriptor at all or yielded
    one that is not a regular file. `nil` is not available for a path it could not process.

**ANTI-VACUITY:** a destruction that refuses everything terminates perfectly. The ordinary in-bound corpus and
all four sidecars, at the paths the product constructs, must still be destroyed and still report `nil`.

### What §7's gate observes

| the input | result | gate |
|---|---|---|
| a FIFO with **no reader** at `<staging>/corpus.db.staging` | returns; non-nil naming the path; the fifo **still there** | `G-PT-l` |
| a FIFO with no reader at the **`-wal` sidecar name**, an ordinary corpus at the main name | returns; non-nil; the fifo still there; **and the corpus destroyed** | `G-PT-l` |
| a FIFO **WITH a reader** — the open SUCCEEDS | non-nil; **not unlinked** | `G-PT-l` |
| an ordinary corpus + all four sidecars | `nil`, every one gone | `G-PT-l` control |

**Row 3 is the one that separates the two decisions, and it is the builder's suggestion.** A pipe with a reader
gives no `ENXIO` and has nothing to follow, so **only the `fstat` on the descriptor can refuse it.** Without that
arm this gate would observe `O_NONBLOCK` twice and obligation 12's entry-type clause never — and its two mutants
are disjoint on exactly that line: removing `O_NONBLOCK` hangs arms 1 and 2 and leaves arm 3 passing; removing
the entry-type clause unlinks the pipe in arm 3 and leaves arms 1 and 2 passing.

**The bound is in the GATE and not in the product**, for the reason `gates/zeroize-staging` §8 gives: `mutants.sh`
has no timeout and there is no `timeout(1)` on macOS, so a gate that hangs is not a red gate — it is a runner
that never finishes.

**GREEN AT AUTHORING, and recorded as such** (`docs/03` §4 permits adding a gate at acceptance when the
acceptance exposes a hole in the protocol; this is the second use of that clause for the same shape at a
different entry point, after `G-STG-k`). Its teeth are the two mutants, measured RED, not its own green run.

### Answers to the builder's `## HOLES` that belong in this contract

**`H-p6-4` — the two units answer DIFFERENTLY about a dangling symlink, and THAT IS CORRECT.** The traversal
calls it `prunable` (`classifyLink`); the destruction refuses it. **The divergence is not an inconsistency to
resolve — the two sites hold different information, and the contract says so rather than leaving it to be
rediscovered.** `scanStagingDir` has a **resolved root** to judge a target against, so it can distinguish a
link leading nowhere from one leading out of the bound. `shredFile` has no root, and `ELOOP` does not
distinguish dangling from outbound (measured, §6) — telling them apart requires **resolving the link, which is
the thing obligation 11 forbids.** So the destruction refuses, and that is fail-closed on the axis where
guessing is irreversible. The builder chose this deliberately, said so, and named the cost; it is ratified.

**The cost is real and is stated rather than discovered:** a stale `corpus.db-wal` symlink left in the staging
directory refuses **every** ingest until the operator removes it. The refusal names the path and the target,
which is what makes it an instruction rather than a 500 — and an appliance that refuses loudly over an entry it
cannot classify is the direction `docs/00` §3 chooses.

**`H-p6-5` — the non-`unix` platform refuses EVERY shred, and a platform bound belongs here rather than in a
comment.** `hardLinkCount` returns `(0, false)` on that platform, so `descriptorRefusal` refuses before a byte
is written and `Zeroize`/`Scrub` can never complete. **Obligation 12's `ok` result is doing exactly what it was
written to do** — *"I could not establish it" is never "it is gone"* — so this is the obligation holding, not
failing. It costs nothing today because that platform cannot provision a mission at all
(`ramscratch_other.go`), and the same consequence already applied to the staging traversal (`H-p4-1`).
**FROZEN as a consequence rather than a bug: an appliance on a platform where the number of names for a file
cannot be read cannot perform a zeroize, and must refuse rather than pretend.** If that platform is ever
targeted, the fix is a platform link count — never relaxing obligation 12.

**`H-p6-3` — `overwriteInfeasible`'s free-space read stays PATH-based, and it is a recorded decision.** The
builder is right that `fstatfs` on the descriptor is strictly more faithful and one line. It is **not** required
by obligation 12: that obligation is about the bytes the destruction may TOUCH, and free space is a property of
a VOLUME rather than of the object — `availableBytes`' own comment gives the reason it takes a path (the entry
may be one this function must not open). Being wrong about it decides only whether to REFUSE, so it is not a
destruction hazard. **Not required, not forbidden, and not gated; if the builder changes it, no gate here
objects.**

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 7 | 2026-07-30 | **§6's temporal claim RETRACTED. Obligations 11 and 12 do NOT close the window between a path being classified and the same path being opened** — `O_NOFOLLOW` constrains only the FINAL component of a pathname, and every intermediate directory is re-resolved by the kernel at `open(2)`. Nothing in §6's obligations changes and `G-PT-k` stands; the retraction is of the *reasoning*, and the axis it names is frozen as obligation 11 of `gates/zeroize-staging/CONTRACT.md` §12, where the classification lives. | OPEN-FINDINGS **`24STAGE-P7`** (HIGH), prover pass 42. **The reviewer's, and it is a claim rather than an omission — the worse kind.** §6 recorded the prover's temporal measurement, asserted the two obligations closed it, and declined the fixture as flake-prone; the product then carried the claim into `staging_links_unix.go:32-33` (*"the race obligation 12 exists to close"*) and `seal_db.go:185-189` (*"there is no window between the object being classified and the same object being written"*). **Measured false at `2b80fce` with all six rotations green: a 69 MB operator file outside the root overwritten with `crypto/rand`, observed IN FLIGHT.** The declined fixture was the right call for the wrong reason — a race can be gated when the fixture PROVES its ordering from the filesystem instead of assuming it, which is what `G-STG-o` does. |
| 6 | 2026-07-30 | **§7 added: the destruction TERMINATES AT EVERY ENTRY POINT.** Obligation 13 frozen and `G-PT-l` authored **GREEN** (`docs/03` §4), with **two disjoint mutants certified RED** — `O_NONBLOCK` removed hangs arms 1–2 at 15 s, the entry-type clause removed unlinks the pipe in arm 3 — so neither decision can be traded away silently. | **Builder hole `H-p6-1`**, measured at HEAD and handed over: `ShredCorpusFile` over a fifo at `<staging>/corpus.db.staging` **HAD NOT RETURNED after 8s**, at the exact name `provision_ingest.go` constructs, with no timeout anywhere on the path — so `POST /v1/provision/ingest` never answers and at boot the daemon never binds. `G-STG-k` gates that hang **in the traversal**, and this entry point performs none: §6's own sentence on a seventh axis. **The fix arrived as a SIDE EFFECT of obligation 12's precondition**, which is the state §5's change log says no fix may be left in — and §6's escape table, which reads as though its four escapes are the set, is short by exactly this one. The builder said so (§7(1)) and was right. |
| 5 | 2026-07-30 | **§6 added: the BOUND belongs to the DESTRUCTION.** Obligations 11 and 12 frozen (the destruction never opens a NAME that is a link; every bound is decided about the OBJECT that gets written) and `G-PT-k` authored **RED**, with the ordinary in-bound corpus and every sidecar as the anti-vacuity half in the same run. No frozen signature changed. `G-PT-j`'s overwrite half was also AMENDED at this acceptance: its instrument was a second NAME, which obligation 12 makes a refusal, and its fixture was smaller than one window — both replaced by a 12 MiB artefact with canaries at start/middle/end read back through a HELD DESCRIPTOR (builder hole `H-p5-2`). | OPEN-FINDINGS **`24STAGE-P6`** (HIGH), prover pass 41. **A reviewer defect, and it is a SEAM: the two units split the destruction by which PROPERTY they own and containment went to the unit that owns the TRAVERSAL — which only one of the six callers of the destruction performs.** `shredFile` is `os.OpenFile(path, os.O_WRONLY, 0)` and open(2) follows a symlink; `ShredCorpusFile` does not call `scanStagingDir`, so `24STAGE-P3`'s and `24STAGE-P4`'s defects are reachable again with their fixes GREEN. MEASURED: four escapes (symlink at `corpus.db.staging`, at the `-wal` sidecar name, a HARD LINK with `Nlink=2`, symlink at `corpus.db`) all `<nil>` with the operator's file OVERWRITTEN; and end to end on the shipped binary `POST /v1/provision/ingest` → HTTP 422 *"nothing written"* while their file became 1984 bytes of `crypto/rand`. This unit's own file says *"open(2) follows a symlink"* twice — as a reason to bound the traversal. |
| 2 | 2026-07-29 | **Gates reopened AT ACCEPTANCE.** `G-PT-a` amended: the refusal must name **every** path of the working set, not just the main one. `G-PT-h` and `G-PT-i` added (`g_pt_destroy_propagation_test.go`) — the destroy chain in the FAILING direction, and the `Gone` conjunct. No frozen signature changed; §3 is untouched. | `REPORT-24ZERO-P3` §3 / `H-pt-7`: the **builder measured four defect classes GREEN, 7/7**, against the accepted set — `Zeroize` returning `nil` unconditionally (this unit's own fix property (2)), `Scrub` swallowing the shred, `shredDBFiles` short-circuiting, and `Gone` dropping the scratch-volume conjunct §3 spells out. The seven gates exercised the chain's failing direction only at its BOTTOM link and its succeeding direction only at the TOP. Reviewer's blind spot, filed by the builder against gates it could not change; the four mutants in `mutants/` are the certification. |
| 1 | 2026-07-29 | Contract authored; `ShredCorpusFile`, `SealedDB.Scrub`, `SealedStore.Zeroize`, `WorkingPlaintextGone` and `SealedStore.ShredHalf` frozen before implementation. Three of the five are **signature changes from `void`**, which is the finding. | OPEN-FINDINGS `24ZERO-P3` (HIGH, prover pass 35). The sequel to `24ZERO-P2`, and its own blind spot: the rule that fix installed is about *discarded error values*, and a function returning `void` has no error to discard. `G-SHRED-a…h` are complete against a contract that was short by one half. |
| 4 | 2026-07-30 | **§5 added: the COST of the destruction.** Obligation 5 frozen (the overwrite's working set is O(1) in `fi.Size()`) and `G-PT-j` authored **RED**, with an anti-vacuity half in the same run: both artefacts must still be DESTROYED and the overwrite must still be an overwrite. No frozen signature changed. | OPEN-FINDINGS **`24STAGE-P5`** (HIGH), prover pass 40. **A reviewer defect: §3 froze what the destruction must ACHIEVE and never what it may SPEND, and "is it gone" is SCALE-INVARIANT.** Every fixture in this unit is a ~30-40 byte literal, so none of them can tell a bounded destruction from an unbounded one, and no correctness mutant can perturb a cost. The deeper cause is not this unit's: the size-proportional buffer was **sound** while its only input was `work.db` on a RAM scratch whose size the product chose, and `gates/zeroize-staging` repointed the same helper at an operator-supplied durable path — **its precondition silently stopped holding, and nothing re-examines a helper's implicit preconditions when a caller widens its input domain.** Measured: a 512 MiB sparse file occupying 4096 bytes on disk cost 536,805,248 bytes of allocation and returned `<nil>`; past the allocator it is `panic: makeslice: len out of range` with no `recover()` on the path, and `scd` dies at `main.go:120` before it binds. |
| 3 | 2026-07-29 | **`ShredHalf().Gone`'s scratch clause AMENDED: "the mission's scratch volume is no longer mounted" → "the mission's scratch DEVICE has been released."** No gate in THIS unit changes. The device-level observation is gated in `gates/L2.3` (`G-L23q`/`G-L23r`/`G-L23s`) rather than here, and the cross-reference is deliberate: `24SWEEP-P1` is a SEAM finding — two teardowns of one resource in two units, compared by nothing — so the property lives with the RESOURCE (L2.3 owns the RAM scratch and the sweep) and this contract points at it, instead of each unit assuming the other holds it. `G-L23r` is the arm that watches this unit's half. | OPEN-FINDINGS **`24SWEEP-P1`** (HIGH, prover pass 36). The word "mounted" was mine, and it named the exact proxy the finding is about. **MEASURED at authoring: this half is not currently WRONG** — `G-L23r` is GREEN, because the mission's own teardown really does `hdiutil detach -force`, so `Gone`'s `os.Stat` answer happens to coincide with the truth. It is right by luck of what sits underneath it, and `G-PT-g` would not have noticed the day that changed: the finding's own measurement is a sweep that reported `errs=[]` over a device still holding a readable canary. |
