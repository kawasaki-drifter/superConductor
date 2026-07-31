# REPORT — `24SEC-6` + `24SEC-7` closed against `G-STOREp`

*Builder round 29. Gate authored at `b6eaeecb`, committed at `ffb667b7`, before this fix existed. Fix
committed at `27a42293`. No `gates/` file was written, edited or moved — not a test, not
`CONTRACT.md`, not a mutant, not a change-log row.*

---

## 1. What was built

**ONE new home, two call sites, in `services/inference/ollama_store.go`.**

```go
func (s *OllamaStore) derivedDir(name string) (string, error)
```

The appliance's own derivation of `<root>/blobs` and `<root>/manifests` — the only two children of the
store root this file derives — with the kernel asked **what is at that name** at the moment of use.
`blobPath` and `manifestPath` take their directory from it; **nothing else moved.** Both existing
containment guards are byte-identical (`24SEC-1`'s two in `manifestPath`, `24SEC-2`'s `HasPrefix` in
`blobPath`), because six mutants are anchored on them.

| | before | after |
|---|---|---|
| `blobPath` | `blobsDir := filepath.Join(s.root, "blobs")` | `blobsDir, err := s.derivedDir("blobs")` |
| `manifestPath` | `path := filepath.Join(s.root, "manifests", registry, …)` | `manifestsDir, err := s.derivedDir("manifests")` then `filepath.Join(manifestsDir, registry, …)` |

**The placement is the reviewer's call and I built it as decided**
(`REVIEW-24SEC-6-24SEC-7-gate.md` §4, made by building all four candidate shapes in a clone):
everything AT and ABOVE `<root>` is the operator's own configuration and keeps working; everything the
appliance derives below `<root>` is not the operator's to redirect. **Asked at every use** — not pinned
at construction, because both `cmd/scd` sites call `NewOllamaStore("")` at boot on a possibly
unprovisioned box and `log.Fatalf` under launchd `KeepAlive`; and not validated-once-then-re-derived,
because that is check-then-use over a NAME.

### The one sub-decision the gate does NOT observe, and I measured that it does not

**Absence is tolerated; a non-directory is refused.** `derivedDir` refuses iff `Lstat` **succeeds** and
the entry is not a directory. `ENOENT` returns the derived path unchanged and lets the downstream open
fail exactly as it does today.

- It admits nothing: `Lstat` does not follow, so a symlink — dangling or not — is a symlink here and is
  refused. `ENOENT` means there is no entry at all, so nothing can be redirected *through* it and every
  path beneath fails at the open regardless.
- Any other `Lstat` error is a refusal: *"I could not tell"* is never *"it is fine"*.
- It keeps the unprovisioned box byte-identical to HEAD, which is arm 5's shape and both boot sites.

**MEASURED, not reasoned:** the alternative — refuse `ENOENT` too — is **also green** across
`gates/{STORE,bounded-read,loadverify}`. So the gate does not distinguish the two, and a later refactor
could flip it silently. That is `H-r29-3` below, not a property I am claiming as gated.

---

## 2. The gates' state

### `G-STOREp` — all five arms, read line by line with `-v`, not by exit code

```
--- PASS: TestGStoreP_AReplacedManifestsDirectoryIsNotResolvedThrough        (was RED, 8 clauses)
--- PASS: TestGStoreP_AReplacedBlobsDirectoryIsNotResolvedThrough            (was RED, 4 clauses)
--- PASS: TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse              (was RED, both parts)
--- PASS: TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed   (control, stays green)
--- PASS: TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned (control, stays green)
```

**The construction-refusal escape hatch did NOT fire.** `gstorepConstructionRefusalIsAVerdict` logs
before it returns green, and `-v` printed no such line on either defect arm: these are greens that ran
every clause, not greens that returned early. (`NewOllamaStore` still makes no filesystem call at all.)

### I MEASURED THE MUTATION OF MY OWN FIX, in a clone, rather than reasoning about it

With **only** `case !fi.IsDir():` neutered to `case false && !fi.IsDir():` and nothing else changed:

```
--- FAIL: TestGStoreP_AReplacedManifestsDirectoryIsNotResolvedThrough
--- FAIL: TestGStoreP_AReplacedBlobsDirectoryIsNotResolvedThrough
--- FAIL: TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse
--- PASS: TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed
--- PASS: TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned
```

The entry-kind question is the whole of the fix, all three defect arms attribute to it, and neither
control is touched by it. **This is offered to the reviewer as evidence about where a mutant should
point, not as a mutant — a mutant is a `gates/` file.**

### Tree

```
just gates      52 ok / 1 FAIL / 0 skips     (run THREE times; runs 2 and 3 diffed package-for-package: IDENTICAL)
  FAIL          gates/antipattern  TestA03_NoTestOnlyExports — A03 = 14, counted entry for entry, the standing ledger
  gates/STORE   was FAIL at ffb667b7 (G-STOREp RED) and is ok here — that is the 51→52 move
just mutants    455 swept / 53 units / 1 ROT / 47 MISSING     (git status clean, tracked, before and after)
golangci-lint   14 issues, identical set to feec8d67 measured in a clone — nothing new
go build ./... ; go vet ./...   clean
```

**The MISSING delta is BY NAME against `feec8d67` swept in a clone at `/tmp/r29base` (46 MISSING, 0
ROT). `diff` of the two sets is exactly ONE line:**

```
> TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot
```

That is not a new uncovered gate. It is the casualty in §3 — G-STOREn was covered and its certifying
mutant stopped applying, so the coverage index dropped it. The five `TestGStoreP_*` names were already
MISSING at `feec8d67` and are the reviewer's to write at acceptance.

---

## 3. THE ONE CASUALTY, DIAGNOSED RATHER THAN REPORTED — and NOT repaired

**`gates/STORE/mutants/gstoren-the-presence-stat-follows-the-link.sh` has ROTTED.** It certifies
`TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot`, which is therefore certified by nothing
until it is re-authored. **It is a `gates/` file. I did not touch it.** The sweep is not truncated by
it — the runner measured all 19 STORE mutants and this is the only one.

**I predicted zero rot in `TODO-r29-builder.md` §2 and I was wrong.** The prediction checked every
mutant's *anchor* (`grep 'filepath.Join(s.root' gates/*/mutants/*.sh` → no matches, still true) and did
not check any mutant's *post-conditions*. That is the gap.

### The mutant is SOUND. Only its own verification is over-broad.

Its three preconditions all still hold against the new source, measured:

```
grep -cF  'func (s *OllamaStore) statBlob(digest string) (os.FileInfo, error) {'  → 1   ✓
grep -cxF '	info, err := os.Lstat(path)'                                        → 1   ✓
grep -cxF '	if !info.Mode().IsRegular() {'                                      → 1   ✓
```

The `perl` still lands on exactly the intended line — applied by hand in a clone, `git diff -U0` is
**one line out, one line in, one file**, the tree compiles, and the mutated store reds G-STOREn on
precisely the two assertions its header says it reds and nothing else:

```
gstoren_blob_link_resolution_test.go:157  Available("olmo3-symlinked-mismatched")==true …
gstoren_blob_link_resolution_test.go:181  Available("olmo3-symlinked-matched")==true …
--- FAIL: TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot
   every other gate in gates/STORE PASS, including all five G-STOREp arms
```

**What fires is line 72 alone** — a WHOLE-FILE existence check:

```sh
if grep -qF 'os.Lstat(' "${s}"; then
    echo "…: the link-blind stat SURVIVES — the mutation did not land" >&2
```

`os.Lstat(` now occurs **twice** in the file: `derivedDir`'s `fi, err := os.Lstat(dir)` (line 150) and
`statBlob`'s untouched `info, err := os.Lstat(path)` (line 216). The check reads the second call site
as proof the first did not land.

**AND THE MUTANT'S OWN HEADER PREDICTED THIS EXACT FAILURE, ONE SECTION EARLIER.** Lines 43–46:

> *"`os.Lstat` appears once in the whole file today, but anchoring on a bare count would let this mutant
> land in some future second Lstat and certify nothing."*

The **application** was guarded against a second `Lstat` — anchored on the enclosing function and then
the exact line. The **verification** was not. And that sentence is now itself false as written, so the
re-authoring has two things to fix, not one.

### The repair the reviewer may want, MEASURED but not applied

`REVIEW-24SEC-3-accept`'s law — *a claim about a site must be measured over that site* — is the
construction `g-br-i` already uses at its own line 141. Scoping line 72's predicate to the function it
is a claim about discriminates correctly, measured in two clones:

```
sed -n '/^func (s \*OllamaStore) statBlob(/,/^}/p' "${s}" | grep -c 'os.Lstat('
    → 1 on the unmutated tree      (the mutation did not land — correctly rots)
    → 0 on the mutated tree        (the mutation landed — correctly proceeds)
```

Line 76's `grep -cF 'os.Stat(path)' == 1` is already tight and needs nothing.

---

## 4. Commands run, exactly

```sh
go build ./... && go vet ./...
golangci-lint run                                          # 14 issues; same 14 at feec8d67 in a clone
go test -tags gate -count=1 ./gates/STORE/ -run TestGStoreP -v
go test -tags gate -count=1 ./gates/STORE/ ./gates/bounded-read/ ./gates/loadverify/ ./gates/provision-reopen/
go test -count=1 ./services/inference/                     # my own tests; they do not count

# prove the check bites, in a throwaway clone at /tmp/r29bite
git clone . /tmp/r29bite && (cd /tmp/r29bite && git checkout feec8d67)
cp services/inference/ollama_store.go /tmp/r29bite/services/inference/ollama_store.go
# then: neuter ONLY `case !fi.IsDir():` → three arms RED, both controls GREEN
# then: refuse ENOENT as well           → every gate still GREEN (the unobserved sub-decision)

git add services/inference/ollama_store.go TODO-r29-builder.md      # explicit paths, never -A
git commit                                                          # 27a42293 — BEFORE any sweep

just gates                                                          # x3, quiescent; runs 2+3 diffed identical
sh scripts/mutants.sh --verify-applies gates/STORE                  # 1 ROT (§3)
sh scripts/mutants.sh --verify-applies gates/bounded-read           # all 11 still apply
sh scripts/mutants.sh --verify-applies gates/loadverify             # all 5 still apply
just mutants                                                        # TREE-WIDE: 455 / 53 units / 1 ROT / 47 MISSING
git clone . /tmp/r29base && (cd /tmp/r29base && git checkout feec8d67 && just mutants)   # 46 MISSING / 0 ROT
diff <MISSING sets>                                                 # exactly one added line
```

`git status` carried no modification to a tracked file before or after the sweeps. The five untracked
`drive-unmanned-*.log` at the repo root are the operator's and are queue item **Q7**; they were not
touched and they survived both full sweeps byte-identical.

---

## HOLES

### `H-r29-1` — THIS FIX IS LSTAT-THEN-JOIN-THEN-OPEN, WHICH IS CHECK-THEN-USE OVER A NAME

The standing law is *check-then-use must be the same OBJECT, not the same NAME*, and the sibling unit
closed exactly this shape with a **held descriptor** (`pinnedDir`, obligation 17,
`services/knowledge/staging_links_unix.go`) after the prover measured a directory swap landing in the
window and destroying an operator artefact 5/5 runs (`24STAGE-P9`, HIGH).

`derivedDir` closes the **relocation** both rows measured — the answer is now about what the
appliance's own derivation names when it is used, and a swap between two calls is refused (arm 3
measures precisely that). It does **not** close the window between its own `Lstat` and the open below
it.

**G-STOREp accepts this deliberately and says so** — arm 3's assertions are disjunctive because
"asks the kernel at every use" and "holds the directory open" are both sound answers. So this is a
recorded RESIDUAL of a gated fix, not a defect in what was delivered. But it is the same axis whose
sibling has already been measured exploitable once, and it should be a ROW rather than a paragraph in
a report, because a residual that is not in a queue is not routed (pass 60's law).

Closing it means fd-relative resolution — `openat` through a pinned `<root>/blobs` — which needs a new
`core/artefact` entry point and **re-anchors four mutants across two units**
(`gstoren-the-streaming-open-follows-the-link`, `gstoreo-the-manifest-read-follows-the-link`, `g-br-h`,
`g-br-i`). Not mine to decide, and not something to start inside a round that was gated for a different
placement.

### `H-r29-2` — THE MANIFEST ROUTE STILL HAS FOUR UNPINNED COMPONENTS BELOW `manifests`

`manifestPath` derives `manifests/<registry>/<namespace>/<name>/<version>` and `parseTag` lets the TAG
supply the first three. After this fix the manifest route has **one** component the appliance owns and
asks about, and **four** it does not. The gate asserts neither direction about them (`H-r27-4`, ruled
on by declining to widen) and I did not widen it. Recorded so what was closed is not read as more than
it is: `24SEC-7`'s axis is closed at the appliance's own derivation, not along the whole route.

### `H-r29-3` — THE ENOENT DECISION IS UNOBSERVED BY THE GATE, MEASURED

§1 above. Both `derivedDir` variants — tolerate `ENOENT`, or refuse it — leave
`gates/{STORE,bounded-read,loadverify}` entirely green. Nothing in `gates/` can tell them apart, so
nothing stops a future round flipping it. Refusing absence would wedge nothing today (the arm-5 control
happens to survive it, measured), but it would make an unprovisioned box refuse with a different
sentence and it removes the "there is nothing to redirect through" argument's only observable trace.
**If the reviewer wants the tolerance to be a property rather than a builder's choice, it needs a
clause; if they want the refusal instead, it needs one too. Today it is neither.**

### `H-r29-4` — A MUTANT'S POST-CONDITIONS ARE AS ROT-PRONE AS ITS ANCHOR, AND ONLY THE ANCHOR IS EVER PREDICTED

§3 is the instance. `--verify-applies` catches both, which is why this was found rather than shipped —
but a builder predicting casualties (`REVIEW-r19-accept`'s standard, and what I did in
`TODO-r29-builder.md` §2) greps for the **mutation's** anchor text, because that is what "the line the
fix touches" means. Every mutant in this tree also carries a block of `grep`-based over-application
checks *about lines the fix did not touch*, and a whole-file predicate in that block rots when the fix
introduces a **second instance of an idiom somewhere else in the file** — which no anchor grep can
predict.

`gates/zeroize-shred`'s four-mutant loss at `24STAGE-P5` was recorded as *"one whose guard COUNTS an
idiom the fix legitimately introduced a second instance of"*, in `scripts/mutants.sh`'s own header.
**That is this, one round later, in the same shape.** The cheap systematic answer, if the reviewer
wants one: the over-application block's predicates should be scoped to the function they are claims
about, as `g-br-i` line 141 already does — it is `REVIEW-24SEC-3-accept`'s law applied to the checks
rather than only to the mutation. I am not proposing to sweep the tree for it; I am naming that the
class is known, recurring, and currently guarded only by discovery after the fact.

---

## 5. Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing.** `gates/STORE` has no `GATES.md`; `CONTRACT.md` carries the frozen signatures and the
change-log row recording the placement call, and both were accurate against what I built. The four
candidate shapes were priced before the gate was written, the two both-halves controls are exactly the
constraints that made shape 1 the only one that survives, and I did not have to argue with any of it.

The one thing I would ask the reviewer to look at is not a correction but a scope note: G-STOREp's
header says *"the appliance-derived children of the store root must be REAL DIRECTORIES"*, and
`derivedDir` implements "must not be a NON-directory". `H-r29-3` is where those two sentences differ,
and the difference is currently unobservable.
