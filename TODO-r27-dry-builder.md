# TODO — builder r27 (DRY PASS). Nothing was gated; nothing was built.

*HEAD at start: `dfccf24d`. This file is the builder's memory. Read it before reconstructing anything below.*

---

## 0. Why this pass built nothing, and why that is the correct pass

`REVIEW-24SEC-3-accept.md` §8 hands the builder **nothing**. Its queue head is `24SEC-5` then `24SEC-6`, and
it says in terms that **neither is gated this round** — deliberately, because a gate authored in the same pass
as the acceptance that exposed the need for it is the one thing `docs/03` §3 separates.

Measured, not assumed, that no other gated-and-unbuilt work exists:

| check | result |
|---|---|
| `go build -tags gate ./...` | **rc 0** |
| `go vet -tags gate ./gates/...` | **rc 0** — so no unit is in the newly-gated state (`PROMPT-BUILD` §4: a newly-gated unit's gates DO NOT COMPILE) |
| `just gates` (quiescent, clean tree) | **52 ok / 1 FAIL**, 0 skips, tree clean after |
| the one FAIL | `gates/antipattern`, `TestA03_NoTestOnlyExports`, **A03 = 14** — the standing governance-precedes-consumer ledger, unchanged |

The three rows filed `OPEN · BUILDER lane` in `OPEN-FINDINGS.md` were each read to the end of their status
cell: **`24ZERO-P1` is CLOSED** (the lane marker is a historical prefix in a running cell, not the state);
**`24SRES-P1`** says *"Fix property (for the reviewer to gate)"* and is item 9 of the reviewer queue;
**`24MUT-P6`** likewise states the gate the reviewer must author (*"the gate is a file whose top-level
`func Test` is not at column 0"*). None is gated. Refusing to build them is the `H-r18-1` / `H-r19-4` /
`H-r20-4` precedent, recorded as correct three times.

**So this pass follows `builder r20`: measure the inputs the next gates will need, so the reviewer does not
re-derive them.** Everything done was read-only, or done in a throwaway clone at `/tmp/sec5probe` and
discarded. The working tree is byte-unchanged apart from this file and `REPORT-r27-dry-builder.md`.

---

## 1. State re-measured at `dfccf24d`

- **`just gates`: 52 ok / 1 FAIL / A03 = 14 / 0 skips.** Reproduces `REVIEW-24SEC-3-accept.md` §1 exactly.
  `git status --porcelain` identical before and after the run (five untracked `drive-unmanned-*.log`, nothing
  else) — the r25 incident's rule applied: **a count is not evidence until the tree is clean after it.**
- **`just mutants`: 451 recorded mutants swept across 53 units, ZERO ROT tree-wide, 0 refusals, 41 MISSING
  across 11 units.** This is the **first tree-wide rot sweep since reviewer r26's repairs** — r26 verified
  `gates/STORE` (16) and `gates/bounded-read` (10) only, and the standing law is that **rot crosses unit
  boundaries after a refactor**. It did not this time: the six repairs hold and nothing else moved.
- **The 41 MISSING is the expected figure and it is 39 + 2.** `REVIEW-r22-accept.md` §7 predicted exactly
  that: 39 plus `G0.3p`'s two arms. Confirmed by name — `gates/D0` MISSING is
  `TestG03c` (uncertifiable in place), `TestG03p`, `TestG03p2`. See `H-r27-6`.

---

## 2. `24SEC-5` — the reviewer's design decision, priced by measurement

The row hands the reviewer one decision and deliberately does not resolve it: **a second `ReadWhole` entry
point, or `OpenRegularNoFollow`+bound at the one site.** Both shapes were built in a throwaway clone, run
against a fixture written for this pass, and swept for casualties. **Neither was landed.**

### 2.1 The control — `24SEC-5` reproduced independently of the prover

Real `OllamaStore`, canary outside the root, symlink at the derived manifest path, blob ordinary and in-root:

```
CONTROL (dfccf24d, unfixed):
  Available=true   ManifestDigest="sha256:5f64a6b4…" (the OUTSIDE file's own hash)
  VerifyArtefact=<nil>   Open() returned 97 bytes of the outside file
  size oracle: "it claims 3000017 bytes and this read is bounded at 1048576 … it was NOT read"  CARRIES-SIZE=true
```

All four arms, from a fixture that never saw the prover's. The row is real at HEAD.

### 2.2 The two shapes, measured

| | **shape A** — `OpenRegularNoFollow` + bound inline at `ollama_store.go:235` | **shape B** — `ReadWholeNoFollow` in `read.go`, sharing the bound |
|---|---|---|
| effect (all four arms) | **closed** | **closed, identically** |
| `Available` / `Verify` / `Open` on the symlinked manifest | `false` / non-nil / 0 bytes | `false` / non-nil / 0 bytes |
| refusal carries the canary's SIZE | **no** (`CARRIES-SIZE=false`) | **no** |
| refusal carries a byte of content | no — it is the kernel's `ELOOP`, and it names the path | no |
| anti-vacuity: ordinary manifest resolves/available/verifies | **yes** | **yes** |
| anti-vacuity: `SC_LOADOUT` via symlink still loads | **yes** | **yes** (`LoadManifest` stays on `ReadWhole`) |
| **mutant casualties** | **FOUR** | **ONE** |
| which | `g-br-a`, `g-br-h`, `g-br-i`, `gstoren-the-streaming-open-follows-the-link` | `g-br-a` |
| `gates/{bounded-read,STORE,loadverify,L1.3}` | **all ok** | **all ok** |

**The non-optional clause is satisfied for free by both, and the mechanism is worth stating: the size oracle
closes because the refusal happens BEFORE the size is known.** `O_NOFOLLOW` fails the `open(2)`, so no
`fstat` is ever reached and there is no size to print. Any shape that refuses *after* opening — an
`Lstat`-then-read, say — would have to suppress `read.go:112-117`'s size in its message, and that message is
`24COST-P2`'s virtue over a contained path. The two requirements only stop fighting if the refusal is the
kernel's.

**Shape A's three extra casualties are not anchor-text rot, and the distinction matters.** They are
*over-application* checks firing: shape A puts a SECOND `artefact.OpenRegularNoFollow(` call into
`ollama_store.go`, so a mutant whose whole statement is *"unplumb THE ONE streaming site"* performs its
`perl s///`, replaces the first occurrence, and leaves one standing. The runner reports it verbatim —
*"the no-follow open SURVIVES — the mutation did not land"*, *"the streaming read still goes through the one
home"*. The checks caught a shape that would otherwise have silently turned a one-site perturbation into a
two-site one. That is evidence **for** the checks and **against** shape A.

**Shape A also puts a second copy of the bound arithmetic in the tree,** which `core/artefact/read.go:40-41`
(*"ReadWhole … adds the bound on top of this and is the only place that arithmetic lives"*) and BR-3 both
forbid in prose. Shape B keeps one home and keeps `ReadWhole`'s deciding line
`f, fi, err := OpenRegular(path)` **byte-identical**, which is what buys `g-br-h`/`g-br-i`/`g-br-j` their
survival (builder r23's law, applied as a prediction and then measured).

**`g-br-a` rots under EVERY shape that fixes this row**, and the reason is precise: its over-application
check asserts `raw, err = artefact.ReadWhole(path, artefact.ControlFileMax)` is still present in
`ollama_store.go` — *"the Ollama manifest's bound (site 3) was disturbed"*. Any fix disturbs site 3 by
definition. **One unavoidable casualty, named before the code exists.**

### 2.3 The row's `ReadWhole` caller census is wrong, and it is the input the decision turns on

`24SEC-5` says *"**both** of its other callers … are on the operator-named side"*. **`ReadWhole` has ELEVEN
production callers**, measured tree-wide (`--include=*.go`, `/gates/` excluded):

| # | site | which side of `OpenRegularNoFollow`'s own criterion |
|---|---|---|
| 1 | `services/inference/ollama_store.go:235` | **appliance-derived** — the subject of this row |
| 2 | `services/inference/loadout.go:64` (`SC_LOADOUT`) | operator-named — the row's anti-vacuity case |
| 3 | `services/knowledge/staged_read.go:40` | operator-named — the row names it |
| 4 | `services/knowledge/seal_db.go:722` (sealed store) | appliance-derived path under the run dir |
| 5 | `core/dekblob/dekblob.go:140` (wrapped DEK) | appliance-derived |
| 6 | `core/capability/capability.go:122` (ledger) | appliance-derived |
| 7 | `cmd/superd/main.go:315` (`<runDir>/probe.json`) | appliance-derived FILE under a possibly operator-named DIR |
| 8 | `cmd/superd/main.go:444` (`d.deployF`) | appliance-derived |
| 9 | `cmd/scd/main.go:279` (`-op-pubkey-file`) | operator-named |
| 10 | `cmd/scd/provision.go:230` (key material) | operator-named |
| 11 | `cmd/scd/provision_refresh_dark.go:87` | operator-named |

The decision is priced against **eleven**, not three, and roughly half are on the appliance-derived side.
That does not change which shape is cheaper — shape B still wins 1 casualty to 4 — but it changes what
choosing shape B *commits to*, which is `H-r27-1`.

---

## 3. `24SEC-6` — inputs measured, including two the row does not state

- **`s.root` is joined in exactly TWO places**: `ollama_store.go:120` (`blobs`) and `:378`
  (`manifests/<registry>/<ns>/<name>/<version>`). The row's *"derives exactly two filesystem paths"* is
  confirmed at the derivation level, and the blob-side ancestor fix has **one** site to change.
- **`NewOllamaStore` makes no filesystem call at all** (`:39-52`: `Getenv`, `UserHomeDir`, `filepath.Join`,
  return). It cannot fail on an absent or unprovisioned root today, and both production sites —
  `cmd/scd/compute_prod.go:49` and `cmd/scd/verbs_prod.go:56` — call it with `""` at **boot**. So
  *resolve-once-and-pin at construction* is a **boot-path behaviour change on an unprovisioned box**, in two
  `package main` sites where `docs/00` §5 leaves nobody to notice. *Refuse-outright* (`pinnedDirOpenFlags`)
  has the same property with a louder failure. **Pinning at first USE has neither.** That is `H-r27-3`, and
  it is the concrete half of the decision the row says is the reviewer's.
- **`services/inference` has no build-tag split** — five files, all platform-neutral. The template
  (`services/knowledge/staging_links_unix.go`) is `//go:build unix` over `golang.org/x/sys/unix`
  (`pinnedDirOpenFlags = O_RDONLY|O_NOFOLLOW|O_DIRECTORY` at `:57`, `unix.Openat` `:115`, `unix.Fstatat`
  `:140`). Copying it introduces a `_unix.go`/`_other.go` pair into a package that has none — the shape
  `core/artefact/open_unix.go`/`open_other.go` already establishes — and the `!unix` half gets **half the
  fix**, which is `H-24SEC-3-6`'s honest limit arriving one unit over.
- **The asymmetry the row does not state, and it decides how far the fix may go.** Below `<root>` the blob
  side has **one** appliance-derived component (`blobs`). The manifest side has **four**
  (`manifests`/registry/namespace/name), and `parseTag` (`:412-414`) lets the operator's own TAG supply
  registry, namespace and name — `[registry/][namespace/]name[:version]`, with `registry.ollama.ai`/`library`
  as *defaults*, not as constants. So *"refuse a link at an appliance-derived ancestor"* is clean for
  `<root>/blobs` and `<root>/manifests` and is **brick-the-boot for the three components below them**. `H-r27-4`.

---

## HOLES

**`H-r27-1` — if shape B is chosen, `ReadWholeNoFollow` is a hypothesis about a CLASS, and the row's own
lesson applies to the row's own fix.** Six of `ReadWhole`'s eleven callers are on the appliance-derived side
of the criterion (§2.3). `24SEC-5` exists *because* `OpenRegularNoFollow`'s criterion was read as a
specification and found to select an unfixed site; landing a second entry point and pointing exactly one
caller at it re-arms that reading at five more. Not the builder's call and not this row's scope — but it
should be a decision, recorded, rather than a residue.

**`H-r27-2` — `g-br-a` rots under every shape that closes `24SEC-5`.** Measured, before any code exists, with
the runner's own words. The reviewer owns the re-author; this is the prediction, made in the plan.

**`H-r27-3` — `24SEC-6`'s pin has three placements, not two, and the row offers two.** Refuse-outright at
construction, resolve-once-and-pin at construction, or pin at first use. The first two change what
`NewOllamaStore` can do at boot on an unprovisioned box (it currently makes no syscall and cannot fail); the
third does not. The row's *"refuse outright vs resolve-once-then-pin"* framing skips the placement question,
and placement is where the boot risk lives.

**`H-r27-4` — the manifest-side ancestor axis is four components deep and partly OPERATOR-named.** See §3.
A `G-STG-v` copy that refuses a symlink at any appliance-derived ancestor is correct for `blobs` and
`manifests` and wrong one component further down. If `24SEC-6` is gated on `blobs` alone this is a residual
that belongs in a row rather than in a comment — the rule `H-24SEC-3-2` was praised for.

**`H-r27-5` — a pinned-dirfd fix introduces the first platform split into `services/inference`,** and its
`!unix` half gets half the property. Precedent and honest wording both exist (`core/artefact/open_other.go`,
`REVIEW-24SEC-3-accept.md` §4 on `H-24SEC-3-6`); flagged so the split is a decision rather than a discovery
made at build time.

**`H-r27-6` — `G0.3p` and `G0.3p2` have been running green and certified by nothing since builder r23.**
They are 2 of the 41 MISSING and they are the reviewer's owed mutants from that acceptance. Not new, not
mine to write, and not visible in the queue text — recorded here so it is not carried by memory alone.

**`H-r27-7` — no gate in the tree observes either candidate `24SEC-5` fix.** `gates/bounded-read`,
`gates/STORE`, `gates/loadverify` and `gates/L1.3` are **ok** under both shapes and under HEAD. That is the
measured form of *"why the gate and its mutant miss it"*, and it is the reason the row cannot be built before
it is gated: a builder landing either shape today would have no red to turn green, and the reviewer would be
authoring a gate against an implementation it can see. This is the whole argument for the refusal in §0.
