# TODO-L1.1 — the origin-aware router (`services/router`)

*Builder memory. State lives here + git, not in context.*

## Status: BLOCKED at PHASE 1 — gate is materially incomplete. Handed back (REPORT-L1.1.md).

L1.1 is the next un-built unit with a `gates/<unit>/` dir (D0·L2.1·L2.2·L3.1·L3.2·SPINE done;
L3.3 not yet gated; L1.2 is a spike; L2.3+ ungated). Confirmed `services/router` does not exist.

**I did not write any implementation.** Two defects in `gates/L1.1/` stop the unit at the gate,
and both are reviewer territory (method §2/§3 — the builder cannot author what decides done).

---

## The two blocking defects (full argument in REPORT-L1.1.md)

### D1 — `gates/L1.1/helpers_test.go` is ABSENT → the gate cannot compile.

`g11_router_test.go` (package `l11`) calls **9 undefined identifiers**:
`manifestWith`, `sha256Of`, `blobFixture`, `swapBlobFor`, `alwaysAvailable`, `validManifest`,
`routerFor`, `scanPkg`, `join`.

Every other gated unit ships an in-package `helpers_test.go` (D0, L2.1, L2.2, L3/l32). L1.1 does not.
`go test -tags gate ./gates/L1.1/` fails setup on the missing `services/router` package first; once I
create that package, the 9 undefined identifiers surface. **The gate cannot go green regardless of what
I build.** I must not author these helpers — `manifestWith`/`validManifest`/`blobFixture`/`swapBlobFor`
encode the gate's ground truth (what a valid manifest is; how a blob-swap manifests on disk). Same
pattern as `docs/04` §3 ("the reviewer's gates referenced mutants that did not exist"), from the other side.

### D2 — G1.1a's blob-source seam is unspecified, and it lives ONLY in the absent helper.

G1.1a ("the most important gate in the project") needs `Serve` to hash **the actual blob bytes that
will load for a model *name*** and compare to `Entry.Digest`. The frozen signatures give no seam for
those bytes:
- `New(m Manifest, available func(name string) bool)` — `available` returns a bool, not bytes.
- `Serve(ctx, c, class) (Session, error)` — no loader arg.

The name→bytes convention (content-addressed store path? injected loader? models dir?) is exactly what
`swapBlobFor(t, name, blob)` / `blobFixture` would reveal — and that's the absent file. Inventing it =
the future helper must match my invention = "the gate learns the implementation's shape" (`docs/03` §2,
the one disease). So I must not.

## Why I did not build the "unambiguous" parts either

Vocabulary consts, `Entry`, `MayUseTool` (T3 tool reach), nil-fail-closed `New`, tier-before-availability
`Select`, empty-`Manifest` `Verify` are all pinned. But:
- `Serve`'s body (the crux, D2) cannot be built without inventing gate ground-truth.
- `Manifest`'s construction shape (exported fields / constructor) is NOT frozen in CONTRACT, yet the
  absent `manifestWith`/`validManifest` need it — building it now lets the future helper learn my shape.
- A router with real `Select`/`MayUseTool` but a `Serve` that cannot verify is a stub at the exact point
  that matters (`docs/04` #4/#8 — "a predicate that cannot say no"). Absence is the honest representation.

So the disciplined move is STOP + hand back, not partial build. Prescribed by prompt §3 and `docs/03` §5.

## HOLES
- H1 (=D1) missing `gates/L1.1/helpers_test.go`. Reviewer must ship it.
- H2 (=D2) `Serve` blob-source seam absent from CONTRACT and from the (absent) helper. Reviewer must
  make it explicit — ideally frozen into CONTRACT, since it is load-bearing shape (`docs/03` §2 says a
  gate must not hide load-bearing shape from the frozen contract).
- H3 `Manifest`'s construction surface (how the gate builds one) and `Session`'s shape are unspecified.
  `Session` is mine to define; `Manifest`'s construction must be pinned by the reviewer's helper (H1).

## When D1+D2 are resolved — the build plan (no work done yet)
1. `services/router/router.go`: consts, `Entry`, `Manifest`+`Verify` (fail on empty), `New` (nil-fail-closed),
   `Router`, `Select` (tier eligibility filtered BEFORE availability; refuse if none eligible+available),
   `Serve` (resolve → hash blob via the pinned seam → compare Digest → refuse on mismatch), `MayUseTool`
   (T3 + non-sandboxed ⇒ false; T3 + sandboxed ⇒ true).
2. No verification bypass strings anywhere (G1.1f). No `Set/Override/Update/Patch*(Tier|Entry|Roster|Portfolio)`
   methods (G1.1g).
3. My own tests (do not count). Then reviewer mutant pass.
