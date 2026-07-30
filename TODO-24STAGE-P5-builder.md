# TODO — `24STAGE-P5` (the COST of the destruction), builder pass, 2026-07-30

Unit: **three** gate dirs, five gates, one OPEN-FINDINGS row. `REVIEW-24STAGE-P4-24SWEEP-P3-accept.md` §10 is
the authority for what is owed; `gates/zeroize-plaintext/CONTRACT.md` §5, `gates/zeroize-staging/CONTRACT.md`
§9 + §10 and `gates/zeroize-shred/CONTRACT.md` §5 are the frozen obligations.

## 0. The RED baseline, measured by me before touching anything (HEAD `bcce818`)

```
go test -tags gate -count=1 -p 1 -run 'TestGPTj|TestGShredI' ./gates/zeroize-plaintext/ ./gates/zeroize-shred/
  G-PT-j     RED  64 KiB -> 69,912 B allocated; 512 MiB sparse (4096 B on disk) -> 536,880,464 B; delta
                  536,810,552 vs a bound of 8,388,608. Its anti-vacuity halves PASSED in the same run.
  G-SHRED-i  RED  both finding subtests: "the panic ESCAPED cryptoshred.Shred". Its control PASSED.
go test -tags gate -count=1 -p 1 -run 'TestG_STG_l|TestG_STG_n' ./gates/zeroize-staging/
  G-STG-l    RED  "the destruction DIED on the irreversible path — runtime error: makeslice: len out of
                  range". Its 512 MiB anti-vacuity control PASSED.
  G-STG-n    RED  notes.txt on dev=16777251 UNLINKED by a shred of a root on dev=16777230; Shred=<nil>,
                  Gone=(true,<nil>). Its single-volume control PASSED.
go test -tags gate -count=1 -p 1 -run 'TestG_STG_m' ./gates/zeroize-staging/
  G-STG-m    RED  control bound in 2.44 s; subject exited in 21.7 ms, panic-in-log=true, stack
                  shredFile -> ShredStagingDir -> main.main() at main.go:120.
hdiutil info | grep -c 'ram://'  -> 0 after the run (G-STG-n's own volume cleaned up).
```

**Every one is RED for the reason its contract states.** No gate is red because it does not compile.

## 1. The decisions, in build order

| # | item | obligation | gate | blocks |
|---|---|---|---|---|
| **D1** | `shredFile` streams the overwrite through a FIXED buffer | pt §5 obl. 5 · stg §9 obl. 7 | `G-PT-j` | — |
| **D2** | an artefact whose overwrite this volume cannot carry out is a REFUSAL that names it, in `scanStagingDir` (never unlinked) **and** in `shredFile` (the four direct call sites) | stg §9 obl. 8 | `G-STG-l`, `G-STG-m` | D1 |
| **D3** | an entry not on the resolved root's FILESYSTEM is refused and named; a nested mount is not descended into | stg §10 obl. 10 | `G-STG-n` | — |
| **D4** | `cryptoshred.Shred` completes over a half that DIES: the panic is the survivor's cause, later halves still run, nothing escapes | shred §5 obl. 5 + Forbidden #5 | `G-SHRED-i` | — |
| **D5** | the boot sweep goes through the composition, so obligation 9 holds by MECHANISM and not by luck | stg §9 obl. 9 | `G-STG-m` | D4 |

### D1 — the buffer

`min(fi.Size(), 1 MiB)`, written in `WriteAt` windows, one `Sync` at the end. The bound the gate asserts is a
bound on SCALING, so a fixed 1 MiB would also pass; `min` is chosen so an ordinary 40-byte artefact does not
cost a megabyte, which is the case the RAM scratch actually meets.

### D2 — what "cannot process" is allowed to mean

The contract names two honest answers (refuse by size, refuse by free space) and picks neither. **I take free
space, expressed as the overwrite's own cost:** the overwrite must write `fi.Size()` bytes over an artefact
that currently occupies `st_blocks*512`, so the blocks it must NEWLY allocate are `size - allocated`. If that
exceeds the volume's available space, the overwrite cannot be carried out — it would fill the operator's disk
and then fail, on the one irreversible path in the product.

Why not a fixed ceiling: any constant is either below a legitimate corpus (bricking `provision_ingest.go:74`,
which shreds a complete prior corpus at the start of every ingest) or above nothing. **`size - allocated` is
zero for every fully-allocated artefact however large** — a 10 GB corpus is never refused — and it is
4.5 PB for `G-STG-l`'s fixture. That is the contract's own sentence made computable: *"a size the volume
cannot hold is not a corpus; a size it can is."*

The refusal goes in `scanStagingDir`, beside `containmentRefusal`, because the entry must NOT be unlinked and
`shredFile` unlinks unconditionally after its overwrite attempt. It ALSO goes in `shredFile` — with an early
return, before the unlink — because four production call sites reach that helper without the scan
(`provision_ingest.go:74/90/111`, `sealed_open.go:87`, `main.go:238`) and a sparse artefact at
`<staging>/corpus.db` reaches the ingest path directly.

### D3 — the device

`hardLinkCount` already extracts the `*syscall.Stat_t`; `deviceOf` reads `st.Dev` from the same place, so no
new platform split. Checked for EVERY entry the traversal reaches, not only regular files: a symlink on the
mounted volume is `os.Remove`d by the prune loop, which modifies the other filesystem's directory. A
DIRECTORY whose device differs is refused and `filepath.SkipDir`ped — a mount point under the staging dir is
not a subtree to walk, and walking it would drag a network share or a Time Machine volume into the boot sweep.

### D4 — where the recover goes

Per-half, INSIDE `Shred`, wrapping `h.Destroy()` and `h.Gone()` separately, because the contract requires the
two to be distinguishable in the report and `Gone` must still be asked after a `Destroy` that died. The panic
value becomes an ordinary `error` in `survivor.cause`, so `Error()`, `Unwrap()` and `Survived()` need no
change at all — which is the argument for putting it there rather than at the call sites.

### D5 — the boot sweep

`main.go:120` calls `ShredStagingDir` DIRECTLY, so D4's recover does not cover it. Three ways to satisfy
obligation 9: a recover in `main` (unobservable, ungateable), a recover in `ShredStagingDir` (the per-half
panic-proofing `gates/zeroize-shred` §5 explicitly refuses as the answer), or **route the boot sweep through
`cryptoshred.Shred(knowledge.StagingHalf(dir))`** — the composition the contract already chose, which also
gives the boot sweep the INDEPENDENT `Gone` observation it has never had. Third one.

## 2. Order of work

1. D4 (`core/cryptoshred`) — independent, and `G-SHRED-i` is the fastest gate to run.
2. D1 (`seal_db.go`) — `G-PT-j`.
3. D2 (`staging_links_*.go` + `staging_shred.go` + `seal_db.go`) — `G-STG-l`.
4. D3 (`staging_links_*.go` + `staging_shred.go`) — `G-STG-n`.
5. D5 (`cmd/scd/main.go`) — `G-STG-m`, then the whole `zeroize-*` trio in one run, then `just gates`.
6. `H-p4-5`'s apply-only mutant mode (`scripts/mutants.sh` + `justfile`), which §5 of the review authorises
   explicitly as a builder-owned mechanism, with `verify_coverage`'s verdict made to depend on it.

Commit at every green. Paths added explicitly — `git add -A` has swept the reviewer's untracked files into a
builder commit before, and there are six untracked files in the tree right now that are not mine.

## 3. DONE — all five gates GREEN, the round's own numbers

| | |
|---|---|
| D4 `0141f41` | `core/cryptoshred` — `attempt`/`observe`, a death is a survivor. `G-SHRED-i` green |
| D1+D2 `ce91ab8` | `seal_db.go` + the platform stat split. `G-PT-j`, `G-STG-l` green |
| D3+D5 `cf678ae` | `staging_shred.go` + `main.go:120`. `G-STG-n`, `G-STG-m` green |
| `55798a9` | builder tests for the three defect classes no gate can see |
| `H-p4-5` | `scripts/mutants.sh --verify-applies` + coverage downstream of it |
| `just gates` | **50 ok / 1 FAIL** — the only failing test tree-wide is `TestA03_NoTestOnlyExports`, A03 = 14, identical to the ledger |
| `just mutants` | RED: 44 uncovered, **6 ROTTED** named with diagnoses (the reviewer's to re-author) |
| `hdiutil info \| grep -c 'ram://'` | 0, before and after every run |

**D2 changed on contact with the code and the report says why**: the feasibility refusal went into
`shredFile` ONLY, not also into `scanStagingDir`. One place, five call sites protected, and obligation 8's
exact shape still falls out of it because the early return leaves the entry unlinked and the existing loop
records the survivor.

## HOLES

**The full text, with the measurements, is `REPORT-24STAGE-P5-builder.md` §7.** In one line each:

- **`H-p5-1`** — the overwrite's window SIZE (1 MiB) is my choice and nothing observes it; the gate bounds
  SCALING, not the constant, and I do not think it should be gated.
- **`H-p5-2`** — **a PARTIAL overwrite (first window only) is caught by NO gate.** `G-PT-j`'s overwrite half
  plants a file smaller than one window; `G-STG-l`'s large fixture is unlinked. Highest-value hole here.
- **`H-p5-3`** — the filesystem refusal is observed only for a REGULAR file; the symlink and mount-point arms
  are invisible to `G-STG-n`.
- **`H-p5-4`** — an observation that DIED answering `(true, err)` is invisible: `Shred`'s switch tests `gerr`
  first, so the property is true by statement order.
- **`H-p5-5`** — six ROTTED mutants, each diagnosed; the reviewer's files, not repaired here.
- **`H-p5-6`** — `G0.3b`'s `exit 0` synthetic mutant forces NO-OP to be a warning rather than a coverage
  disqualifier, and its untracked scratch dir cannot express a landing mutation.
- **`H-p5-7`** — the free-space rule's edge (a nearly-full volume refuses a legitimate destruction) is a
  judgement call between two honest answers and neither end is gated.
- **`H-p5-8`** — `main.go`'s boot composition is unobservable at the importable layer, now on two lines.
- **`H-p5-9`** — the boot sweep runs a second traversal (`Gone`) that nothing measures.
