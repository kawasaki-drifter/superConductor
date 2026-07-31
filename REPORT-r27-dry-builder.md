# REPORT — builder r27: nothing was gated, so the next two gates' inputs were measured

*HEAD `dfccf24d`. Built: **nothing**, and §1 is the argument that this was the correct pass. The working
tree at the end of this pass differs from its start by exactly two files: this report and
`TODO-r27-dry-builder.md`. No production code, no `gates/`, no `scripts/`.*

---

## 1. Why nothing was built

`REVIEW-24SEC-3-accept.md` §8 hands the builder nothing: its queue head is `24SEC-5` then `24SEC-6`, and it
states that **neither is gated this round**, on purpose. `PROMPT-BUILD` §2 is unambiguous about what follows
— *"If no un-built unit is gated, stop and say so. Do not start an ungated unit."*

Measured rather than assumed:

| check | result |
|---|---|
| `go build -tags gate ./...` · `go vet -tags gate ./gates/...` | **rc 0, rc 0** — no unit is in the newly-gated (non-compiling) state |
| `just gates`, quiescent, clean tree | **52 ok / 1 FAIL**, 0 skips, `git status` identical before and after |
| the FAIL | `gates/antipattern` `TestA03_NoTestOnlyExports`, **A03 = 14** — the standing ledger |
| `just mutants` | **451 swept / 53 units / ZERO ROT / 0 refusals / 41 MISSING** |

The three rows carrying an `OPEN · BUILDER lane` marker were each read to the end of their status cell:
`24ZERO-P1` is **CLOSED** (the marker is a historical prefix in a running cell), and `24SRES-P1` and
`24MUT-P6` both say in their own text that the reviewer authors the gate. Refusing to build them is the
`H-r18-1`/`H-r19-4`/`H-r20-4` precedent, recorded as correct three times.

So the pass followed `builder r20`: **measure the inputs the next gates need.** Read-only in this tree;
everything else in a throwaway clone at `/tmp/sec5probe`, discarded.

---

## 2. State, re-measured

**`just mutants` is the figure worth carrying: 451 mutants, 53 units, ZERO rot tree-wide.** This is the
**first tree-wide sweep since reviewer r26's six repairs** — r26 verified `gates/STORE` (16/16) and
`gates/bounded-read` (10/10) and nothing else, and the standing law from `REVIEW-24COST-P7` is that **rot
crosses unit boundaries after a refactor**. It did not this time. The repairs hold, and nothing the
`24SEC-3` landing touched has rotted anywhere else in the tree.

**41 MISSING is the expected number and it decomposes.** `REVIEW-r22-accept.md` §7 predicted `39 + G0.3p`'s
two arms; the `gates/D0` MISSING line reads `TestG03c TestG03p TestG03p2`, so the prediction is confirmed by
name rather than by arithmetic. `TestG03p`/`TestG03p2` are the reviewer's owed mutants from builder r23's
build (`H-r27-6`).

---

## 3. `24SEC-5` — the design decision the row hands over, priced by measurement

The row deliberately does not resolve it: *"Second `ReadWhole` entry point, or `OpenRegularNoFollow`+bound at
this one site, is the reviewer's call."* Both were built in a clone, run against a fixture written for this
pass, and swept. **Neither was landed here.**

**The control first — `24SEC-5` reproduced independently of the prover**, real `OllamaStore`, canary outside
the root, ordinary in-root blob, symlink at the derived manifest path:

```
CONTROL (dfccf24d):  Available=true   ManifestDigest="sha256:5f64a6b4…" = the OUTSIDE file's own hash
                     VerifyArtefact=<nil>   Open() → 97 bytes of the outside file
                     size oracle → "it claims 3000017 bytes and this read is bounded at 1048576"  CARRIES-SIZE=true
```

| | **A** — `OpenRegularNoFollow`+bound at `ollama_store.go:235` | **B** — `ReadWholeNoFollow` in `read.go`, one bound |
|---|---|---|
| all four arms closed | yes | yes, identically |
| refusal carries the canary's SIZE / content | **no** / no | **no** / no |
| ordinary manifest still resolves+available+verifies | yes | yes |
| **`SC_LOADOUT` via symlink still works** | yes | yes |
| **mutant casualties** | **4** — `g-br-a`, `g-br-h`, `g-br-i`, `gstoren-the-streaming-open-follows-the-link` | **1** — `g-br-a` |
| `gates/{bounded-read,STORE,loadverify,L1.3}` | all **ok** | all **ok** |

Three things in that table are load-bearing and none of them is the count.

**First, the size oracle closes because the refusal happens BEFORE the size is known.** `O_NOFOLLOW` fails the
`open(2)`, so no `fstat` is reached and there is no size to print. The row's non-optional clause (*the refusal
carries neither the canary's SIZE nor a byte of its content*) and `24COST-P2`'s virtue (*a bound that fires
names the size it refused*) only stop fighting if the refusal is the kernel's. **Any shape that refuses after
opening has to suppress `read.go:112-117`'s message to satisfy the row** — which is a weakening of a gated
behaviour, dressed as a security fix.

**Second, shape A's three extra casualties are over-application checks firing, not anchor-text rot.** Shape A
puts a SECOND `artefact.OpenRegularNoFollow(` into `ollama_store.go`, so a mutant whose statement is
*"unplumb THE ONE streaming site"* substitutes the first occurrence and leaves one standing. The runner says
so verbatim — *"the no-follow open SURVIVES — the mutation did not land"* and *"the streaming read still goes
through the one home"*. Those checks caught a shape that would otherwise have quietly converted a one-site
perturbation into a two-site one. Evidence **for** the checks, **against** shape A. Shape A additionally
places a second copy of the bound arithmetic in the tree, which `read.go:40-41` and BR-3 forbid in prose.

**Third, `g-br-a` rots under EVERY shape that closes this row** — its over-application check asserts
`raw, err = artefact.ReadWhole(path, artefact.ControlFileMax)` is still in `ollama_store.go`
(*"the Ollama manifest's bound (site 3) was disturbed"*), and any fix disturbs site 3 by definition. One
unavoidable casualty, named before the code exists.

**And the point of §3 for the gate rather than the fix: under both shapes and under HEAD, all four gate units
are `ok`.** No gate in the tree can currently tell the fixed store from the broken one. That is the measured
form of the row's *"why the gate and its mutant miss it"* — and it is the concrete reason this row cannot be
built before it is gated.

### A correction to the row, offered with the argument

`24SEC-5` says *"**both** of its other callers … are on the operator-named side."* **`ReadWhole` has ELEVEN
production callers**, censused tree-wide. Full table and side-classification in `TODO-r27-dry-builder.md`
§2.3; the short form is `services/inference` ×2, `services/knowledge` ×2, `core/dekblob`, `core/capability`,
`cmd/superd` ×2, `cmd/scd` ×3 — and roughly half are on the **appliance-derived** side. This does not change
which shape is cheaper. It changes what shape B commits to, which is `H-r27-1`: a second entry point pointed
at exactly one of six appliance-derived callers re-arms the very reading of the criterion that produced this
row.

---

## 4. `24SEC-6` — inputs measured, including two the row does not state

- `s.root` is joined in **exactly two places** (`:120` blobs, `:378` manifests) — the row's *"exactly two
  derivations"* confirmed at the derivation level; the blob-side fix has one site.
- **`NewOllamaStore` makes no filesystem call at all** and cannot fail on an absent root. Both production
  sites (`compute_prod.go:49`, `verbs_prod.go:56`) call it with `""` at **boot**. So both of the row's
  offered placements — refuse-outright and resolve-once-and-pin, if either happens at construction — are a
  **boot-path behaviour change on an unprovisioned box**, in two `package main` sites. Pinning at first USE
  is a third option with neither property, and the row does not mention it (`H-r27-3`).
- **`services/inference` has no build-tag split.** The template (`staging_links_unix.go`, `//go:build unix`,
  `golang.org/x/sys/unix`) requires introducing a `_unix.go`/`_other.go` pair, and the `!unix` half gets half
  the property — `H-24SEC-3-6`'s honest limit, one unit over (`H-r27-5`).
- **The asymmetry that bounds how far the fix may go.** Below `<root>` the blob side has ONE appliance-derived
  component (`blobs`); the manifest side has FOUR, and `parseTag` lets the operator's TAG supply registry,
  namespace and name — `registry.ollama.ai`/`library` are *defaults*, not constants. *"Refuse a link at an
  appliance-derived ancestor"* is clean for `<root>/blobs` and `<root>/manifests` and is **brick-the-boot one
  component further down** (`H-r27-4`).

---

## 5. Commands run

```sh
git symbolic-ref --short HEAD                                   # main
go build -tags gate ./...                                       # rc 0
go vet -tags gate ./gates/...                                   # rc 0
just gates                                                      # 52 ok / 1 FAIL (antipattern, A03=14), 0 skips
git status --porcelain                                          # identical before and after `just gates`
just mutants                                                    # 451 swept / 53 units / 0 ROT / 0 refusals / 41 MISSING

# everything below in a throwaway clone, discarded afterwards
git clone . /tmp/sec5probe
sh scripts/mutants.sh --verify-applies gates/{bounded-read,STORE}        # baseline 10/10, 16/16 apply
#   shape A applied, committed:
sh scripts/mutants.sh --verify-applies gates/{bounded-read,STORE,zeroize-staging,provision-dek}
go test -tags gate -count=1 -p 1 ./gates/{bounded-read,STORE,loadverify,L1.3}/
#   reset to HEAD, control run, then shape B applied: same two commands
go test ./probe/ -v -count=1                                    # my own fixture; four arms + two anti-vacuity
```

---

## HOLES

Stated in full, with their arguments, in `TODO-r27-dry-builder.md` `## HOLES`. In one line each:

- **`H-r27-1`** — shape B makes `ReadWholeNoFollow` a hypothesis about a class; six of eleven `ReadWhole`
  callers are on the appliance-derived side, and pointing exactly one at it re-arms the reading that produced
  this row.
- **`H-r27-2`** — `g-br-a` rots under every shape that closes `24SEC-5`; predicted here, before the code.
- **`H-r27-3`** — `24SEC-6`'s pin has three placements, not the two the row offers, and placement is where
  the boot risk lives (`NewOllamaStore` currently makes no syscall and cannot fail).
- **`H-r27-4`** — the manifest-side ancestor axis is four components deep and partly operator-named.
- **`H-r27-5`** — a pinned-dirfd fix introduces the first platform split into `services/inference`; its
  `!unix` half gets half the property.
- **`H-r27-6`** — `G0.3p`/`G0.3p2` have been green and certified by nothing since builder r23; 2 of the 41.
- **`H-r27-7`** — no gate in the tree observes either candidate `24SEC-5` fix. This is the measured form of
  the refusal in §1: a builder landing either shape today would have no red to turn green.

## Nothing in `GATES.md` / `CONTRACT.md` is claimed wrong this pass

One correction is offered against a **row**, not a gate: `24SEC-5`'s `ReadWhole` caller count (§3). The
`OPEN-FINDINGS.md` cell is the reviewer's to amend, and the census is recorded here with the command that
produced it so it can be re-run rather than believed.
