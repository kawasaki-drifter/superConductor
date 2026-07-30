# PROVER out-of-loop pass 41 — HEAD `01c0ace`, delta since pass 40's `aa43666`

**Accepted/built since last pass:** reviewer's `24STAGE-P4` + `24SWEEP-P3` ACCEPT and the five-gate
`24STAGE-P5` authoring (`de10991`, `bcce818`); builder's `24STAGE-P5` D1–D5 (`067952b`…`cf678ae`), the three
builder tests (`55798a9`), `H-p4-5` (`d69d09c`), REPORT (`01c0ace`).

**Method:** disposable `git clone` at `/tmp/p41`, probes torn down, live tree carries only these findings.
**RUN, not READ** — every number below was executed on this box.

---

## §1 FINDING (HIGH) — `24STAGE-P6`: the bound is in the TRAVERSAL, not in the DESTRUCTION

### Where

- `services/knowledge/seal_db.go:68` — `os.OpenFile(path, os.O_WRONLY, 0)` in `shredFile`. **`open(2)`
  follows a symlink**, and this line re-resolves a NAME.
- `services/knowledge/seal_db.go:211` — `ShredCorpusFile`, exported, → `shredDBFiles` → `shredFile`,
  **with no traversal and therefore no bound anywhere on the path.**
- Five production call sites, all against the OPERATOR-supplied `--provision-staging-dir` at **fixed,
  predictable names**: `cmd/scd/provision_ingest.go:74` (start of every ingest), `:90` (fail-closed refusal
  path), `:111` (promote-failed path) — all `<staging>/corpus.db.staging`; `cmd/scd/main.go:254` and
  `services/knowledge/sealed_open.go:87` — `<staging>/corpus.db`.
- `services/knowledge/staging_shred.go:397-410` — `ShredStagingDir`: `sc := scanStagingDir(dir)` and then
  `for _, p := range sc.plaintext { shredFile(p) }`. **`sc.plaintext` is a list of STRINGS.**

### The property claimed

`gates/zeroize-staging/CONTRACT.md` §6 obligation 3 (bounded by `dir`; only regular files reach
`shredFile`), §7 obligation 5 (one NAME — `Nlink==1`), §10 obligation 10 (one FILESYSTEM — `st_dev`). Three
prover rounds (`24STAGE-P3`, `-P4`, `-P5`'s fifth axis) installed five containment bounds. **All five are
evaluated inside `scanStagingDir`, against an `os.Lstat` taken during `filepath.Walk`.**

### The effect measured

**(a) The unguarded call sites — deterministic, no race.** Probe at the importable layer, external test
package, using only exported API and the verbatim path construction from each call site. Oracle = the
operator's file OUTSIDE the staging dir, on the same filesystem:

| probe | axis | destruction returned | operator's file outside the bound |
|---|---|---|---|
| `ShredCorpusFile(<staging>/corpus.db.staging)` | symlink | `<nil>` | **OVERWRITTEN, canary GONE** |
| `ShredCorpusFile(<staging>/corpus.db.staging)`, link at the `-wal` name | symlink, sidecar | `<nil>` | **OVERWRITTEN, canary GONE** |
| `ShredCorpusFile(<staging>/corpus.db.staging)` as `os.Link` | hard link, `Nlink=2` | `<nil>` | **OVERWRITTEN, canary GONE** |
| `ShredCorpusFile(<staging>/corpus.db)` | symlink | `<nil>` | **OVERWRITTEN, canary GONE** |

`shredDBFiles` walks `path` + `-wal` + `-shm` + `-journal`, so the fixed-name surface is **four paths per
call site**, and a link at any one of them is followed.

**(b) The two-step sequence, and it is the guarded path that makes it possible.** `classifyLink` REFUSES an
outbound link — *"it was NOT followed … and NOT destroyed"* — which means it **leaves the link in place**.
Measured: after `cryptoshred.Shred(StagingHalf(staging))` the link is still there, `mode=Lrwxr-xr-x`, and the
target is intact. The guard is correct, and its correctness preserves the lever for the unguarded caller.

**(c) END TO END ON THE SHIPPED BINARY.** `go build ./cmd/scd`, real `scd`, real HTTP, real token:

```
scd: BOOT SWEEP FAILED (24STAGE-P1) — … /private/tmp/p41live/staging/corpus.db.staging: is a symlink to
"/private/tmp/p41live/operator-notes.txt", which is OUTSIDE the staging directory … it was NOT followed
(whatever is at the far end is untouched) and NOT destroyed.
scd: serving app API at http://127.0.0.1:63661 (pid 4771)

POST /v1/provision/ingest  ->  HTTP 422
  ingest refused (fail-closed): ingestion: FAILED (fail-closed, nothing written): corpus dir is empty
```

and the operator's file, 1984 bytes, canary `P41-LIVE-OPERATOR-NOTES-CANARY` × 64 before:

```
grep -c P41-LIVE-OPERATOR-NOTES-CANARY operator-notes.txt   ->  (no matches)
00000000: d78c 0be0 97ed 9973 8dbe 4ec1 8631 418b  .......s..N..1A.
00000010: e3b6 1090 edd1 28c0 65f6 daae 8e8e 4d49  ......(.e.....MI
```

1984 bytes of `crypto/rand`, and the link unlinked from the staging dir so nothing remains to name it.
**The same boot that printed a paragraph explaining that following that link would be catastrophic followed
it on the next request, and the endpoint answered "refused, fail-closed, nothing written".**

**(d) And the GUARDED call site has the same defect temporally.** `ShredStagingDir` evaluates all five
bounds and then destroys by name, so a swap inside the window voids all five. Triggered deterministically on
*the first artefact's overwrite having started* (not on it having finished — that lands microseconds before
the loop reaches the next entry, and my first attempt lost that race, which is not the same as the window
being closed): a 432 MB in-bound artefact shredding first, the second entry swapped for an outbound link
mid-stream. `cryptoshred.Shred` returned **`<nil>`**, `Gone()` returned **`(true, <nil>)`**, operator's file
OVERWRITTEN.

**(e) Why fd-verification alone is not the fix.** `fstat` on the descriptor obtained by following the link:

```
O_WRONLY            on a symlink: err=<nil>
   -> fstat says nlink=1 dev=16777230 regular=true   (the TARGET, not the link)
O_WRONLY|O_NOFOLLOW on a symlink: err=… too many levels of symbolic links
O_WRONLY|O_NOFOLLOW on a regular file: err=<nil>     (anti-vacuity)
```

The descriptor looks **perfectly legitimate** — every one of the five bounds re-checked on it would pass,
because they would be describing the target.

### Why the gate and its mutants both missed it (structural, `docs/06` §0)

Provable from the gate files themselves. **The two units split the destruction by which PROPERTY they own,
and containment was assigned to the unit that owns the TRAVERSAL:**

- Every containment gate and mutant lives in `gates/zeroize-staging` and drives `ShredStagingDir`/
  `StagingHalf`: `g_stg_entry_type_test.go` (symlink), `g_stg_hard_link_test.go` (`Nlink`),
  `g_stg_filesystem_bound_test.go` (`st_dev`), and the eleven certified mutants perturb `scanStagingDir`.
  **`ShredCorpusFile` does not call `scanStagingDir`, so no containment mutant can reach it.**
- `gates/zeroize-plaintext` owns `shredFile`/`ShredCorpusFile`, and its contract is about the REPORT
  (sidecars, error propagation, "the oracle is the filesystem afterwards") and now the COST — never
  containment. Its only `os.Link` (`g_pt_bounded_overwrite_test.go:199`) uses a hard link as an
  INSTRUMENT to peek at what the overwrite did, not as an escape.
- `ShredCorpusFile` was **exported out of the plaintext unit for a caller in `cmd/scd`** — the same
  `cmd/scd` × `services/knowledge` seam that `staging_shred.go:16` names as the second reason `24STAGE-P1`
  survived five reviewer rounds. **One rotation on: the seam is now inside the fix.**
- And the file KNOWS. `staging_shred.go` says *"shredFile opens O_WRONLY and open(2) follows a symlink"*
  twice, and `classifyLink` calls it *"the whole of G-STG-h"*. The hazard is documented as a reason to
  bound the TRAVERSAL; nothing drew the conclusion that the hazard is in the DESTRUCTION and travels with
  every caller of it.

### Reachability / blast radius

- **Trigger** is token-gated: all five sites need `POST /v1/provision/ingest`. **But the PLANTER needs no
  token** — anyone or anything that can write the staging directory. The link is planted once and the
  operator's own routine, legitimate ingest is the weapon. The names are fixed and predictable.
- **Blast radius = every path `scd`'s uid can write**, i.e. the operator's whole home directory on a
  single-user appliance. Effect is overwrite-with-`crypto/rand`-then-unlink: irreversible, and on the hard
  link axis the bytes are destroyed at *every* name.
- **`24STAGE-P4`'s and `24STAGE-P3`'s measured defects are both reachable again**, at a different call site,
  with the fixes in place and green.
- `docs/00` §3 states the principle in its own words: *"an unattended appliance that can destroy its own
  data on a misread signal is a worse failure than capture."* Here it destroys **the operator's** data,
  outside its workspace, on a misread **name**, and reports `nothing written`.
- Not raised higher than HIGH only because the trigger needs the per-run token; the destruction is
  unbounded and irreversible, which is why it is not lower.

### Fix property (REVIEWER, not code) — two parts, both gateable by effect

1. **The destruction never opens a NAME that is a link.** `O_NOFOLLOW` on `shredFile`'s open; a link at a
   path the destruction was pointed at is a REFUSAL THAT NAMES IT (obligation 8's treatment), never a
   follow. Measured above to be both sufficient for this axis and non-vacuous.
2. **Every bound is decided about the OBJECT THAT GETS WRITTEN, not about a prior observation of a name.**
   `fstat` the descriptor and check `IsRegular` / `Nlink==1` / `st_dev == the bound's device` on IT. This is
   what closes (d) — the TOCTOU at the guarded site — which part 1 alone does not, and it makes
   `sc.plaintext` stop being a list of strings the destruction has to re-trust.

**The gateable statement that covers both, and the reason to state it this way:** *no entry point to the
destruction may be outside the bound.* The bound belongs to `shredFile`, which is the one function every
path reaches, rather than to the traversal, which only one of six callers performs. **Anti-vacuity: the
ordinary case must still be destroyed** — an in-bound regular `corpus.db` and every sidecar still shredded
and still reported `nil`, or this is `24STAGE-P4`'s refusal used as an excuse. **Fixture note for the
reviewer:** the escape needs no race — `ShredCorpusFile` over a planted link at the fixed name is
deterministic — and the mutant *"drop `O_NOFOLLOW` and trust the scan's classification"* → RED.

---

## §2 What I could NOT break — cleared this pass

- **C1 — "does the overwrite overwrite?" CLEARED.** Pass 40's named-but-unrun probe, and the one that could
  have falsified the fourth half's MECHANISM (the staging corpus is plaintext with no key over it, so the
  overwrite is not a backstop, it IS the whole mechanism). Faithful sequence: plant canary corpus on a real
  filesystem inside a disk image whose BACKING FILE I can read → `sync` → detach → **re-attach** (so the
  plaintext genuinely reached the medium) → product's own `shredFile` → detach → byte-level scan of the
  backing store. Control arm: identical corpus removed with a bare `os.Remove`.

  | filesystem | control (`os.Remove`) | product's `shredFile` |
  |---|---|---|
  | APFS | **93211** canary hits survive | **0** |
  | HFS+ | **93211** canary hits survive | **0** |

  The control gives the probe teeth: without it, "0 hits" is indistinguishable from a broken probe — and it
  nearly was. `grep -c` over a 96 MiB image silently reports 0 because a disk image is one enormous "line"
  and BSD grep skips it; the first run of this probe returned a clean-looking result on BOTH arms. The
  numbers above come from a byte-level scanner written for the purpose.
- **C2 — the windowed overwrite covers the WHOLE artefact.** The 4 MiB corpus spans four 1 MiB windows; a
  loop that overwrote only the first would have left ~3/4 of the canary. 0 occurrences, so D1 bounds the
  working set without shortening the overwrite.
- **C3 — no other size-proportional `make([]byte, …)` on any destruction path.** Swept `core/`, `services/`,
  `cmd/`, `api/`: every remaining allocation is a fixed 4/16/32-byte or `NonceSize()` buffer, plus D1's
  `make([]byte, window)`. D1's bound is the only one and it holds.
- **C4 — no `os.Exit`/`log.Fatal`/`panic(` on the destruction path** in `core/cryptoshred` or
  `services/knowledge` (the one grep hit is prose in a comment).
- **C5 — whole suite.** `go test ./...` in the clone: green except my own probe package. `just gates` =
  **50 ok / 1 FAIL**, the FAIL being `gates/antipattern` — the builder's claimed green is CONFIRMED by
  execution, including `zeroize-staging` (21.9 s), `zeroize-plaintext`, `zeroize-shred`.
- **C6 — A03 = 14, unchanged**, matching the ledger, symbol-for-symbol.
- **C7 — my first two probe designs failed and are recorded as such.** The `F_LOG2PHYS_EXT` physical-mapping
  instrument returned device offset 0 for every file at every stage: it did not work, and the backing-store
  scan is the oracle that did. The first TOCTOU trigger (wait for the artefact to VANISH) lost the race
  every time; that is not evidence the window is closed, and re-triggering on *the overwrite having started*
  escaped immediately.

## §3 Tripwires — checked this pass

- **The seal fails closed** — HOLDS by execution. `gates/zeroize-plaintext` (6.8 s), `L2.3`, `L2.2` green.
- **The sandbox denies network** — HOLDS by execution, `L1.2` green. **`24SBOX-P1` (sandbox contains READS)
  remains FALSIFIED and OPEN for a NINTH round.**
- **The record is append-only** — HOLDS by execution, `L2.2`, `retraction`, `STORE` green.
- **No unauthenticated file read on the loopback API** — HOLDS by execution, `wire` (14.4 s) + `STORE` green.
- **Provenance never launders** — **UNREACHABLE-BY-PROVER for a SEVENTEENTH consecutive pass** (last
  genuinely proven pass 24, `e344b5d`). Both observers are `//go:build livegate`, and re-confirmed above:
  **`api/grounding/provenance.go:65 CanCiteAs` — the function deciding whether a tier may be cited — is
  still on the A03 ledger, i.e. has no production caller.** A load-bearing product invariant guarded by a
  live-only observer over an enforcement function nothing in production calls. This belongs in front of Dave
  and has for seventeen passes.

**Standing:** `24SBOX-P1` (HIGH, 9 rounds), `24SCRATCH-P1` (MED — re-observed in passing, not re-rowed),
`24STAGE-P5` and `24SWEEP-P4` awaiting the reviewer's mutant pass over D1–D5.

## §4 Probe classes run this pass

**New:** *mechanism-vs-cost separation on an irreversible act* — asking whether a fix that bounded the COST
preserved the EFFECT, measured against a raw backing store rather than against the filesystem's own view
(disk image as a readable medium, plant → detach → re-attach → destroy → detach → byte-scan, with a
no-overwrite control arm for teeth). *Entry-point enumeration against a bound* — take a property three
rounds of findings installed, find every production path that reaches the destruction WITHOUT the code that
enforces it, and drive each one (five call sites, four axes, four fixed names per site). *Guard-preserves-
the-lever* — noticing that a REFUSAL which deliberately does not destroy leaves the hostile object in place
for a less careful caller, and probing the two-step sequence rather than either step. *Fix-primitive
verification* — measuring that the fix I am about to propose is both sufficient and non-vacuous, and that
the cheaper alternative (verify the fd) is NOT sufficient, before writing it as a property.
**Repeated:** deterministic TOCTOU with a trigger on state-change rather than on completion; end-to-end
against the real `scd` binary over real HTTP with a real token; product-faithful probing at the importable
layer via exported entry points; whole-suite + `just gates` + A03 re-measurement; `docs/00` clause
comparison read from the file; negative/control arms recorded (7 cleared).

**Honest coverage note.** The §1 finding and C1 came from **one question asked twice** — *is the bound (the
effect) where the contract thinks it is?* — first about the overwrite's mechanism (cleared) and then about
its containment (falsified four ways). I did not measure the COST axis on the CONSTRUCTION path, and that is
this pass's visible edge; see below.

**Named and NOT run — the probe I would run first next pass.** `24STAGE-P5` bounded the DESTRUCTION's
working set and nothing bounded the CONSTRUCTION's. `services/knowledge/sealed_open.go:100` reads the whole
staging corpus into RAM with `os.ReadFile` and writes it all back out (`os.WriteFile(stagePath, corpus)`);
`seal_db.go:319` (`Seal`) and `:289` (`OpenSealedDB`) do the same for the working DB and the sealed
ciphertext, and `Encrypt` allocates the output beside the input. On `docs/00` §1's 64 GB box with `docs/01`
§1's ~18–20 GB model resident, a 10 GB corpus is several multiples of itself. **Two things make this a
question and not yet a finding, and both need measurement I did not do:** peak RSS as a function of corpus
size (READ, not RUN — I found the sites by sweep and reasoned about them), and whether the death is a
recoverable `panic` or a **fatal `runtime: out of memory`, which `recover()` cannot catch** — because if it
is the latter, D4's `attempt()`/`observe()` do not extend to it and obligation 5's "the report survives the
worst half" is true only of the panic subclass. Also unmeasured: the sparse lever is NOT reachable here (the
ingester's `os.Rename` replaces the path), so this needs a genuinely large corpus, not a cheap fixture.
Carried forward from pass 40 and still un-run: `dekblob.go:245`'s `Nlink==2` window.

## §5 §4b intent pass — run LIGHT (full at pass 39)

`docs/00` §3 re-read **from the file** before judging any unit. **Self-check first: no self-drift to report**
— my working summary matched the file on the crypto-shred clause, the passive capture response and the
one-key total scope. **No new OPERATOR row.** §1 SHARPENS the standing `24INTENT-Q3` instead, and sharpens it
in a way that partly answers it: that row asked whether *"the only wipe is operator-initiated … no automatic
trigger"* governs the boot sweep. Re-reading §3, the clause's stated RATIONALE is broader than the rule it
justifies — *"an unattended appliance that can destroy its own data on a misread signal is a worse failure
than capture"* — and §1 is that sentence with two words changed: **the operator's** data, on a misread
**name**. Whatever Dave decides about the boot sweep, the ingest path's unbounded destruction is a defect
under either reading of the clause, which is why it is routed to the REVIEWER lane and not added to
`24INTENT-Q3`.
