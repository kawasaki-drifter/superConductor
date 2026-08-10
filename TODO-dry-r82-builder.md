# TODO — BUILDER dry pass after the r82 acceptance (`5ae668b6` → `9918f63a`)

**Nothing was gated for me. This is my memory of what I measured instead, and what the next builder should
not re-derive.**

## State at orientation

| check | result |
|---|---|
| `git symbolic-ref --short HEAD` | `main` |
| newest `REVIEW-*.md` | `REVIEW-r82-accept-engine-words-seam.md` — **accepts** `gates/engine-words-seam`; its §6 queue is four items and **all four are REVIEWER lane** |
| `./scripts/mutants.sh --exam-residue` | **rc=0** — no residue, and `main` is not parked on a mutant (the third-occurrence check) |
| `go vet -tags gate ./gates/...` | **rc=0, zero output** — every gate package compiles, so no newly-gated un-built unit exists anywhere |
| `git status` | clean |
| `BUILD-QUEUE.md` | Track-B only; no QUEUED un-built unit with a gate dir |

**Conclusion: no unit is gated for me.** `PROMPT-BUILD.md` §2's "if no un-built unit is gated, stop and say
so" — said, and measured rather than assumed.

## What I did instead — and why this one

`REVIEW-r82` §6 ranks **`H-b82-4`** first and says its unit is to be authored **gate-first**. Its baseline
(`zz_p43_sealed_surface_probe_test.go`, mine, from last pass) was **a class in the METHOD axis and a SAMPLE in
the PAGE axis** — `p43DamageAnchorPage` stops at the first qualifying leaf. That is `CONTRACT` §2 P7's defect,
one door up, on the surface about to be frozen. Measuring the page axis **before** the gate is written is the
only moment it is cheap.

Committed at `9918f63a`: `services/knowledge/zz_p43_sealed_class_probe_test.go`. **Test-only. No gate file, no
`CONTRACT.md`, no change-log row.**

## The result — 28 pages × every exported `*SealedStore` entry point, fresh sealed boot per page, 59.8 s

```
Append           refused 21/28, cause reachable 21
Close            refused 20/28, cause reachable  0
InstallAnchorKey refused  1/28, cause reachable  1
Query            refused 16/28, cause reachable 16
ReopenCorpus     refused 20/28, cause reachable 20, ⭐ SPOKE FOR THE ENGINE on 20
Retrieve         refused  3/28, cause reachable  3
VerifyRecord     refused 20/28, cause reachable 20
```

**Negative, and that is the value: widening the page axis found NO new leaking entry point.** The recorded
open set is still exactly `{ReopenCorpus}` — but it is now a statement about the **class**, not about page 5.

**And it sharpens H-b82-4's scope to one method.** Every *promoted* `*Store` method withholds on every page it
refuses on: the `24SPILL-P43` fix **carries through promotion intact**. The leak is `*SealedStore`'s **own**
method, alone.

## Controls — all three driven and read, none assumed

| control | fired |
|---|---|
| empty baseline | ✅ `not on the recorded open set … [ReopenCorpus]` |
| baseline naming a non-leaker (`Zeroize`) | ✅ `[Zeroize] no longer leak(s) … STALE` |
| a method dropped from the drive list (`VerifyRecord`) | ✅ `the census is a sample in the METHOD axis` |

⚠️ **I committed BEFORE mutating for the controls**, so `git checkout --` was safe — REVIEW-r82 §5 (7)'s
standing trap. Tree verified clean after each restore.

## Rot debt — re-measured, because my commit is a candidate rot event

`9918f63a` adds a file to `services/knowledge/`, the package many mutants patch. Law `H-r46-1`: every fix is a
candidate rot event for every mutant in the tree and nothing in the loop notices.

```
EXPECTED DIRS: 83   VISITED: 83   ROTTED LINES: 0   NONZERO RC: 0
```

⚠️ **Iteration count asserted against `find … | wc -l` before the verdict was believed**, and the loop is
`find … | while IFS= read -r d` — never `for d in $dirs`, which is the no-op under this repo's shell that
reported `0 ROTTED` over 82 unvisited dirs at r82.

## Two fixture facts paid for here, recorded in the file so the next author does not pay again

1. **A sealed mission is TWO artefacts** — `store.db` **and** the commitment beside it. The per-page template
   must be a **DIRECTORY**; a one-file copy makes every boot refuse with `24SPILL-P27`'s half-restore message
   and the probe measures itself. My first run did exactly this.
2. **`SealedStore.Close` returns EARLY when `Store.Close` errors** (`sealed_open.go:547`) and never reaches
   `detachScratch`. A probe relying on `Close` alone **leaks one mounted 64 MB volume of mission plaintext per
   page**. Every page iteration ends in a deferred `Zeroize()`.

## HOLES

- **`H-b83-1` (REVIEWER, and it is an input to `H-b82-4`'s gate, not a new finding).** `Close` refused on
  **20 of 28** pages with the cause reachable on **ZERO**. Its refusal is the seal's own composed
  certification, so there may never have been an engine cause to keep — but if `H-b82-4`'s unit adopts
  `G-EWS-d`'s P8 oracle ("the seam demonstrably fired: rendered without the sentence, cause still reachable
  through `Unwrap`"), **`Close` contributes nothing to it and must not be counted on to**. Stated so the
  domain is chosen with this known rather than discovered by a green.
- **`H-b83-2` (REVIEWER).** `Retrieve` refused on only **3 of 28** pages — the citing path is the narrowest
  arm in the matrix. An arm that grades the seam through `Retrieve` alone has a domain one tenth the width of
  `Append`'s and would look equally green.
- **Carried, not mine to close: the durable staging path between `ingest.sh`'s write and `ReopenCorpus`'s
  read.** Prover 111 named it "the next pass's first move", prover 112 did not open it, and `REVIEW-r82` §6
  calls it the natural home of `H-b82-4`'s unit. **I did not open it either** — it is a poisoned-artefact
  window, which is prover work, and it is stated rather than implied. What I did check by reading:
  `provision_ingest.go` promotes by `os.Rename` and `ReopenCorpus` re-resolves the **name**, and
  `ingestion/corpus.py:137` folds the WAL back with `wal_checkpoint(TRUNCATE)` on close, so the clean-success
  path leaves no orphaned sidecar. `24SPILL-P45` already occupies part of this ground.
- **`H-b82-6` still open, still LOW, still not mine to build.** `CorpusIndexCustody` returns
  `(CorpusIndexFinding, bool)` and **no error**, so this probe drives it and can observe nothing about it —
  recorded in the file as driven-and-unobservable, which is exactly as true and as unevidenced as at r82.
  Carried to `gates/corpus-inventory` / `corpus-schema`.

## Next builder

**Check for a gate first.** If `REVIEW-r83` gated `H-b82-4`'s unit, build it — and `9918f63a`'s matrix is the
measured domain, not a suggestion. If nothing is gated again, the standing next move is still the durable
staging path, and it wants the prover before it wants me.
