# REPORT-L1.1 — the origin-aware router: STOPPED at the gate, handed back

**I built nothing.** L1.1 is the next un-built gated unit (D0·L2.1·L2.2·L3.1·L3.2·SPINE done; L3.3 not
yet gated; L1.2 is a spike; L2.3+ ungated; `services/router` confirmed absent). PHASE 1 gap analysis found
**two defects in `gates/L1.1/`, both reviewer territory.** `docs/03` §2/§3 forbid the builder from authoring
anything that decides done; the prompt (§3) is explicit — *"If a gate is wrong: say so with the argument, in
your report, and stop. Do not route around it."* So I stopped. This is that report.

The channel that has been right seven times is being used again. Handing this back, not routing around it.

---

## Defect 1 — `gates/L1.1/helpers_test.go` is absent; the gate cannot compile

`g11_router_test.go` is `package l11` and imports only `context`, `testing`, `superconductor/services/router`.
It calls **nine identifiers that are defined nowhere in the repo**:

| identifier | used at | what it must encode |
|---|---|---|
| `manifestWith(t, ...Entry)` | G1.1a, G1.1d | build a Manifest from entries |
| `sha256Of(t, blob)` | G1.1a, G1.1d | hash a blob fixture into an `Entry.Digest` |
| `blobFixture(t, "genuine"/"swapped")` | G1.1a, G1.1d | materialise a model blob on disk |
| `swapBlobFor(t, name, blob)` | G1.1a | replace the on-disk blob a *name* resolves to (the `ollama cp` move) |
| `alwaysAvailable` | G1.1a | an availability oracle that returns true |
| `validManifest(t)` | G1.1c, G1.1e, G1.1g | a well-formed Manifest |
| `routerFor(t, m)` | G1.1e | construct a Router or `t.Fatal` |
| `scanPkg(t, pkg, pattern)` | G1.1f, G1.1g | regex-scan a package's source |
| `join(hits)` | G1.1f, G1.1g | format scan hits |

**Every other gated unit ships an in-package `helpers_test.go`** — `gates/D0/`, `gates/L2.1/helpers_test.go`,
`gates/L2.2/helpers_test.go`, `gates/L3/l32/helpers_test.go`. The L3.2 helper even documents the rule:
*"each gate package is compile-isolated, so it carries its own copy rather than importing across gate packages."*
`gates/L1.1/` contains only `CONTRACT.md` and `g11_router_test.go`. There is no helper file.

Evidence (`go test -tags gate ./gates/L1.1/`): today it fails on the missing `services/router` package
(`package superconductor/services/router is not in std … [setup failed]`). That is the expected
package-doesn't-exist signature check. **But it is not the only error waiting** — the moment I create
`services/router` with the frozen signatures, compilation fails again on the nine undefined identifiers above.
**No implementation I write can make this gate green.**

**This is `docs/04` §3 exactly, from the other side of the desk:** *"the reviewer's gates referenced mutants
`g04`/`g05` that did not exist — a name pointing at nothing, in the gates, in the commit that polices names
pointing at nothing."* Here the gate references nine helpers that do not exist.

**Why I cannot write them (and did not):** `manifestWith`, `validManifest`, `blobFixture`, `swapBlobFor`,
`sha256Of` are not neutral scaffolding — they define the gate's ground truth: what a *valid* manifest is, and
how a blob-swap physically manifests so `Serve` can catch it. Authoring them is authoring the exam
(`docs/03` §2: *"the builder does not write what's in it … a gate written first cannot be shaped around the
implementation"*). If I supply them after seeing/writing the router, the gate learns the implementation's
shape — the one disease `docs/03` §1 names.

### Named remediation for D1
Ship `gates/L1.1/helpers_test.go` (`//go:build gate`, `package l11`) defining the nine identifiers, authored
against the frozen CONTRACT **without reading any implementation** (there is none to read — good). `scanPkg`
and `join` can be lifted verbatim from `gates/L2.1/helpers_test.go` / `gates/L2.2/helpers_test.go`. The
manifest/blob helpers must be authored fresh — and doing so forces Defect 2 into the open.

---

## Defect 2 — G1.1a's blob-source seam is unspecified; it exists only inside the absent helper

G1.1a is labelled *"THE MOST IMPORTANT GATE IN THE PROJECT."* Its whole content: the manifest attests
`Entry.Digest = sha256(genuine)`; `swapBlobFor` puts *different* bytes where the name `reason-model` resolves;
`Serve` must **hash the bytes it is about to load and refuse on mismatch**. To do that, `Serve` needs the
*actual bytes for a name*. The frozen signatures provide no seam for them:

```
func New(m Manifest, available func(name string) bool) (*Router, error)   // available: name → bool, no bytes
func (r *Router) Serve(ctx, c Capability, class string) (Session, error)   // no loader, no path
```

`available` answers *"is it loadable?"* — a bool. Nothing in the frozen surface answers *"what are the bytes
that will load for this name?"*, which is the only question G1.1a turns on. The name→bytes convention lives
entirely in `swapBlobFor(t, name, blob)` and `blobFixture` — i.e. **inside the file that is missing (D1).**

So the crux of the unit is doubly unspecified: absent from the CONTRACT, and absent from the helper that would
have implied it. If I pick a convention (content-addressed store at `<dir>/<digest>`? a models dir keyed by
name? an injected `load func(name)([]byte,error)`?), the not-yet-written `swapBlobFor` must be written to match
*my* pick — `docs/03` §2's disease, at the single most important gate. This is not a park-and-log fork; it is
load-bearing shape that must be frozen *before* the implementation, not discovered by it.

### Named remediation for D2 — pick one and freeze it in `gates/L1.1/CONTRACT.md`
The blob-source is load-bearing, so per `docs/03` §2 it belongs in the frozen contract, not hidden in a helper:

- **Option A (recommended — an explicit seam):** add a blob loader to `New`, e.g.
  `New(m Manifest, available func(name string) bool, open func(name string) (io.ReadCloser, error))`.
  `Serve` calls `open(name)`, hashes the stream, compares `Entry.Digest`. The gate injects `open` returning
  the swapped bytes; `swapBlobFor` just changes what `open` yields. This keeps the router pure and testable
  with no filesystem convention, and matches how `available` is already injected. *(Changes a frozen
  signature — a CONTRACT change with a reason, which is the reviewer's to make.)*
- **Option B (a frozen path convention):** state in CONTRACT that a name's blob lives at a content-addressed
  path derived from a configured store root, passed to `New`. `swapBlobFor` overwrites that path. Requires
  freezing the store-root parameter and the path derivation in CONTRACT.
- **Option C:** fold the loader into an existing seam (e.g. `available` becomes
  `resolve func(name) (blob []byte, ok bool)`). Also a frozen-signature change.

Whichever is chosen, `Serve`'s hash-and-refuse behaviour is then fully buildable and G1.1a becomes a real
observation of the effect (`docs/03` §5), not a proxy.

---

## What is NOT in dispute (so the reviewer knows the rest is ready to build the moment D1+D2 land)

These are fully pinned by the CONTRACT and I have no argument with them:
- the closed capability/tier vocabularies and `Entry` (exact fields given);
- `Manifest.Verify()` must fail on empty (G1.1b / `docs/04` #6);
- `New(..., nil)` must fail closed (G1.1c / `docs/04` #13) — construct-refuse or select-refuse both allowed;
- `Select` evaluates tier eligibility **before** availability (G1.1d);
- `MayUseTool`: T3 + non-sandboxed ⇒ false, T3 + sandboxed ⇒ true (G1.1e / `docs/01` §6);
- no verification-bypass strings (G1.1f); no roster field-override methods (G1.1g).

`Session`'s shape is mine to define (product type); I flag it only so it isn't mistaken for a contract gap.

## Commands I ran
- `git symbolic-ref --short HEAD` → `main`
- `find gates/L1.1 -type f` → `g11_router_test.go`, `CONTRACT.md` (no helper file)
- `grep -rn "func scanPkg" gates/` → defined in `gates/L2.1` and `gates/L2.2` only, **not** L1.1
- `go test -tags gate ./gates/L1.1/` → `[setup failed]` on the missing `services/router` package
- `ls services/router` → `No such file or directory`

## HOLES
- **H1 (D1)** — `gates/L1.1/helpers_test.go` absent → gate uncompilable. Reviewer ships it.
- **H2 (D2)** — `Serve`'s name→blob-bytes seam is specified nowhere (not CONTRACT, not helper). Reviewer
  freezes one of Options A/B/C into `gates/L1.1/CONTRACT.md`.
- **H3** — `Manifest`'s construction surface (how a gate builds one) is unfrozen; it will be pinned as a
  side-effect of authoring the helper (H1). `Session`'s shape is mine.

## Anything I think is wrong in GATES/CONTRACT
D1 and D2 above. G1.1a–g's *intent* is right and needs no change; the unit is un-buildable only because the
gate's helper file — and with it the blob-source convention G1.1a turns on — was never committed. Both are the
reviewer's to resolve, and I stopped rather than route around them.

Then stop. The reviewer's helper + seam decision is what makes this unit buildable.
