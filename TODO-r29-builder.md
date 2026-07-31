# TODO — builder r29: close `24SEC-6` + `24SEC-7` against `G-STOREp`

*Builder memory. Written at PHASE 1, before any implementation. HEAD at start: `feec8d67`.*

---

## 0. Lane

`REVIEW-24SEC-6-24SEC-7-gate.md` §8.1: **BUILDER'S NOW.** `G-STOREp` was authored at `b6eaeecb`,
committed at `ffb667b7`, RED on three arms, GREEN on two controls, before any fix existed.
`BUILD-QUEUE.md` **Q5** names the same head. Nothing else is half-landed.

**The gate is `gates/STORE/gstorep_derived_directory_ancestor_test.go`. Five test functions, no
subtests.** I do not touch it, or `gates/STORE/CONTRACT.md`, or any mutant.

---

## 1. Gap analysis — what the gate asks for that HEAD does not do

`services/inference/ollama_store.go` derives **exactly two** filesystem paths from the store root, and
each has **ONE home**:

| derivation | home | line at HEAD |
|---|---|---|
| `<root>/blobs` | `blobPath` | `blobsDir := filepath.Join(s.root, "blobs")` |
| `<root>/manifests` | `manifestPath` | `path := filepath.Join(s.root, "manifests", registry, namespace, name, version)` |

Both re-derive the STRING on every call and pin nothing. `O_NOFOLLOW` (`ReadWholeNoFollow`,
`OpenRegularNoFollow`) and `Lstat` (`statBlob`) bind the **final component only**, so a symlink AT
either derived child relocates the whole derivation with ordinary regular files and directories
throughout — invisible to every check shipped by `24SEC-1`/`-2`/`-3`/`-5`.

**The placement call is the reviewer's and it is made** (`REVIEW-24SEC-6-24SEC-7-gate.md` §4, and the
gate file's own header): *the appliance-derived CHILDREN of `<root>` must be REAL DIRECTORIES, asked
about at the moment of USE.* Everything at and above `<root>` is the operator's. I build that. I do
not re-litigate it — it was decided by building all four candidate shapes in a clone, and two of the
four die on controls that are green at HEAD.

### The five arms, and what each requires of the fix

| arm | at HEAD | after |
|---|---|---|
| `…AReplacedManifestsDirectoryIsNotResolvedThrough` | RED, 8 clauses | all four probes refused, refusals INDISTINGUISHABLE once tag/path/target/outside-dir are elided |
| `…AReplacedBlobsDirectoryIsNotResolvedThrough` | RED, 4 clauses | `Available` false, `VerifyArtefact` non-nil, refusal must not carry the out-of-root file's sha256 or bytes |
| `…TheDerivedDirectoryIsAskedAboutAtEveryUse` | RED, both parts | after an `mv`+`ln -s` under a LIVE store object, neither call may answer about the substituted object |
| `…AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed` | GREEN | must STAY green — root itself a symlink, and a symlinked ancestor |
| `…AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned` | GREEN | must STAY green — `NewOllamaStore` makes no filesystem call, and the SAME object serves after provisioning |

---

## 2. The plan — ONE new home, two call sites

**`derivedDir(name string) (string, error)`** — the appliance's own derivation of `<root>/<name>`,
with the kernel asked what is at that name **at each call**:

1. `blobPath` takes `blobsDir` from it instead of `filepath.Join`.
2. `manifestPath` takes `manifestsDir` from it instead of joining `"manifests"` inline.

Nothing else moves. Both existing containment guards (`24SEC-1`'s two in `manifestPath`, `24SEC-2`'s
`HasPrefix` in `blobPath`) stay **byte-identical**, because six mutants are anchored on them.

### DECISION: absence is tolerated, a non-directory is REFUSED

`derivedDir` refuses iff `Lstat` **succeeds** and the entry is not a directory. `ENOENT` returns the
derived path unchanged and lets the downstream open fail as it does today.

- **It admits nothing.** `Lstat` does not follow, so a symlink — dangling or not — is a symlink here
  and is refused. `ENOENT` means there is no entry at all, so there is nothing to be redirected
  THROUGH; every path beneath it fails `ENOENT` at the open regardless.
- **It keeps the unprovisioned box byte-identical to HEAD**, which is the arm-5 control and both
  `cmd/scd` boot sites (`NewOllamaStore("")` under launchd `KeepAlive`).
- **It is the minimum blast radius.** The only behaviour that changes is the defect itself.

### Predicted casualties — PREDICTED HERE, MEASURED AFTER (`REVIEW-r19-accept`'s standard)

`grep 'filepath.Join(s.root' gates/*/mutants/*.sh` → **no matches.** Neither line I replace is any
mutant's anchor. The 28 mutants that touch `ollama_store.go` anchor on: the `HasPrefix` block and its
`blobsDir` identifier (`gstorek`), `manifestPath`'s two guards (`gstorei`), `statBlob`'s `os.Lstat`
line (`gstoren`), `verifyBlob`'s `OpenRegularNoFollow` line (`gstoren`, `g-br-h`, `g-br-i`),
`loadManifest`'s `ReadWholeNoFollow` line (`gstoreo`), `Available`'s two-line presence form
(`gstored`, `gstoree`, `gstoreh`, `glvb`), the pin compare (`gstoreb`, `glva`), `isHex`/`validateDigest`
(`gstorel`, `gstorem`), the `type ManifestDigest` line (`gstorej`), the layer append (`gstorea`), the
`Open` return (`gstoreg`), `len(blobs)==0` (`gstoref`), `got != digest` (`gstorec`).

**PREDICTION: ZERO rot, ZERO vacuity.** The one to watch is `gstorei`: its mutant deletes BOTH
`manifestPath` guards, and if `derivedDir` refused an ABSENT `manifests` the traversal fixture could
refuse for the wrong reason and make the mutant vacuous. It does not — `<store>/manifests` is a real
directory in that fixture (the legit in-root artefact is written first) and absence is tolerated
anyway. Measured, not reasoned, in step 5 below.

> **MEASURED AFTER — THE PREDICTION WAS WRONG. ONE ROT:
> `gates/STORE/mutants/gstoren-the-presence-stat-follows-the-link.sh`.** Not its anchor — its
> anchor still lands, one line out one line in, and the mutated tree still reds G-STOREn on exactly
> its two `Available(…)==true` assertions. Its **post-condition** at line 72 is a WHOLE-FILE
> `grep -qF 'os.Lstat('`, and `derivedDir` is a second `os.Lstat(` in the same file, so the check
> reads the new call site as "the mutation did not land". `gstorei` was fine, as predicted.
> **The gap in the prediction: I grepped every mutant's MUTATION ANCHOR and no mutant's
> OVER-APPLICATION BLOCK.** Full diagnosis + the measured repair in
> `REPORT-24SEC-6-24SEC-7.md` §3; the class is `H-r29-4`. The mutant is the reviewer's file and was
> not touched.

---

## 3. Order of work

1. [x] PHASE 1 — this file. No implementation.
2. [x] `derivedDir` + the two call sites.
3. [x] `go build ./...`, `go vet ./...`, `golangci-lint` — 14 issues, the SAME 14 as `feec8d67`
   measured in a clone. Nothing new.
4. [x] `go test -tags gate -count=1 ./gates/STORE/ -v` — **all five arms PASS**, and the
   construction-refusal escape hatch did NOT log, so these are greens that ran every clause.
5. [x] Scoped neighbours `gates/{bounded-read,loadverify,provision-reopen}` ok; `services/inference` ok.
6. [x] **PROVED THE CHECK BITES** in a clone: `case !fi.IsDir()` neutered → three defect arms RED,
   both controls GREEN. The entry-kind question is the whole of the fix.
7. [x] **COMMIT `27a42293`** — before any sweep, tracked tree clean.
8. [x] `--verify-applies` gates/STORE (**1 ROT**, see above), bounded-read (11/11), loadverify (5/5);
   `just mutants` TREE-WIDE → **455 swept / 53 units / 1 ROT / 47 MISSING**; MISSING diffed BY NAME
   against `feec8d67` swept at `/tmp/r29base` (46 / 0 ROT) → exactly one added line.
9. [x] `just gates` — **52 ok / 1 FAIL (A03=14) / 0 skips**, three runs, last two diffed
   package-for-package IDENTICAL.
10. [x] `REPORT-24SEC-6-24SEC-7.md` with `## HOLES` — four, `H-r29-1`…`-4`.

---

## HOLES

*(Filled as they are found. Each is a thing the docs, the contract or the gate did not answer.)*

### `H-r29-1` — LSTAT-THEN-JOIN-THEN-OPEN IS CHECK-THEN-USE OVER A NAME, AND THIS FIX IS THAT SHAPE

The standing law is *check-then-use must be the same OBJECT, not the same NAME*, and the sibling unit
one over closed exactly this with a held descriptor (`pinnedDir`, obligation 17,
`services/knowledge/staging_links_unix.go`) after the prover MEASURED a swap landing in the window
(`24STAGE-P9`, 5/5 runs). `derivedDir` asks at every use, which closes the *relocation* the two rows
measured — but between its `Lstat` and the open below it there is still a window, and a swap landing
inside it is answered about the substituted object.

**The gate accepts this deliberately and says so** (arm 3's header: the assertions are disjunctive
because "asks the kernel at every use" and "holds the directory open" are both sound). So this is a
RESIDUAL, not a defect in the delivered fix — but it is a residual the row's own family has already
been bitten by once, and it should be a row rather than a paragraph. Closing it means fd-relative
resolution (`openat` through a pinned `<root>/blobs`), which needs a new `core/artefact` entry point
and would re-anchor `gstoren-the-streaming-open-follows-the-link`, `g-br-h`, `g-br-i` and
`gstoreo-the-manifest-read-follows-the-link` — four mutants across two units. **Not mine to decide:
recorded for the reviewer.**

### `H-r29-2` — the manifest route keeps FOUR unpinned components below `manifests`

`manifestPath` derives `manifests/<registry>/<namespace>/<name>/<version>` and `parseTag` lets the TAG
supply the first three. The gate asserts **neither direction** about them (`H-r27-4`, ruled on by
declining to widen). So after this fix the manifest route has one component the appliance owns and
asks about, and four it does not. That is the reviewer's call and I am not widening it; it is recorded
so the shape of what was closed is not read as more than it is.

### `H-r29-3` — the ENOENT decision is UNOBSERVED by the gate, measured

Both variants of `derivedDir` — tolerate `ENOENT`, or refuse it — leave
`gates/{STORE,bounded-read,loadverify}` entirely green. Nothing in `gates/` tells them apart. Recorded
so the tolerance reads as a builder's choice under a stated argument, not as a gated property.

### `H-r29-4` — a mutant's POST-CONDITIONS are as rot-prone as its anchor, and only the anchor is predicted

The measured casualty in §2 is the instance. `scripts/mutants.sh`'s own header already records one of
`24STAGE-P5`'s four losses as *"one whose guard COUNTS an idiom the fix legitimately introduced a
second instance of"* — this is that, one round later, in the same shape. Full argument and the
measured repair in `REPORT-24SEC-6-24SEC-7.md` §3 and `## HOLES`.
