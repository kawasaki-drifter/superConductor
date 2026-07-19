# REPORT-L4 — Plugin / Pack tier built; 7/7 gates green; stop for reviewer mutant pass

Built to `gates/L4/CONTRACT.md` (frozen by REVIEW-L4.md, written without reading any L4 code — there was
none). Home: **`services/plugin`** (pkg `plugin`), the provisional home the contract named (H1). I kept it —
argument below.

## What I built

`services/plugin/` — two files, no framework, Python-free (core discipline):

- **`manifest.go`** — the manifest convention (L4.1) and the loader:
  - `DataScope` string + closed consts `CorpusRead` / `RecordRead` / `RecordAppend`. **No `CorpusWrite`** —
    the const does not exist to be granted (G-L4.2c).
  - `Manifest` (all fields unexported) · `NewManifest(pack, caps, scopes)` (copies the slices, so a later
    mutation of the caller's slice cannot re-scope a manifest) · `AddTool(agent.Tool) *Manifest` (takes
    `agent.Tool` — never a name; there is no `AddToolByName`) · `Pack()` · `Tools()` (a copy, derived from
    what was added — the ONE source, no second catalogue).
  - `Load(m, r) (*Grant, error)` — **validate-then-register, all-or-nothing.** Refuses, and on any refusal
    registers **nothing**:
    - zero-tool pack (docs/04 #6);
    - a capability outside router's closed six (docs/04 #7/#10);
    - a data scope outside the closed three — **including `DataScope("corpus:write")` built by a string
      cast** (see HOLE H-scope below);
    - a tool name colliding with an incumbent **or** with another tool in the same manifest.
    The collision check sweeps the whole manifest **before** any `Register`, so a manifest that adds a fresh
    tool then a colliding one leaks nothing (G-L4.1d).
- **`grant.go`** — `Grant` (unexported sets, built only by `newGrant`, so it cannot be forged open) ·
  `Pack()` · `Allows(router.Capability) bool` · `MayTouch(DataScope) bool`. **Fails closed:** declared → true,
  everything else (incl. a valid-vocabulary capability the pack didn't ask for, and the empty-declaration
  pack) → false.

## Gate state

`go test -tags gate ./gates/L4/...` → **7/7 green** (l41: G-L4.1a/b/c/d; l42: G-L4.2a/b/c). Each test ran
(verbose confirms none skipped).

The two compile-negative gates now bite for the **right reason against the real package** — the check the
reviewer flagged (REVIEW-L4 "My own errors and limits") could only be made at acceptance:

- **G-L4.1b** — `_probe/x.go:21: cannot use "run_analysis" (untyped string constant) as agent.Tool value in
  argument to m.AddTool`. Names `agent.Tool` → passes the gate's substring guard, not vacuously.
- **G-L4.2c** — `_probe/x.go:20: undefined: plugin.CorpusWrite`. Names `CorpusWrite`. Real red, not a
  missing-package red.

I also proved **G-L4.1d actually bites** (discipline #6): a throwaway register-as-you-go loader leaks `bravo`
on the alpha collision, which is exactly what G-L4.1d asserts against — so my validate-then-register green is
not vacuous.

## Exact commands run

```
go build ./services/plugin/ && gofmt -w services/plugin/ && go vet ./services/plugin/
go test -tags gate ./gates/L4/...                 # 7/7 ok
go test -tags gate -v ./gates/L4/...              # confirm each test ran
go build ./...                                    # whole tree still builds
# compile-negative fixtures copied into throwaway pkgs and built → right-reason errors (above)
go test -tags gate ./gates/antipattern/           # A03 — see standing tension below
```

## The full suite is still RED, by design — two reds, neither actionable by me

1. **`gates/L4/mutants/` is empty → not part of `just gates` yet.** A mutant patches an implementation, so it
   follows one. The reviewer writes them at acceptance (REVIEW-L4 "Phase A"). Not a red I can close.
2. **`gates/antipattern` A03 — the standing tension, now moved up one layer, exactly as REVIEW-L4 predicted.**
   A03 now flags `services/plugin.Load` and `NewManifest` as test-only (only gates call them). This is the
   builder-predicted A03 behaviour: L4's own production caller is **L5** (the app surface that loads a pack),
   which is unbuilt. **My build discharged one:** `agent.Register` dropped off the A03 list — `Load` calls
   `r.Register`, giving it its first production caller (`NewToolRegistry`/`NewTool` remain test-only until a
   real pack + app construct them). A03 is **not a gate defect and not mine to close** — it resolves only when
   L5 wires plugin into a serving path, and must not be forced green by weakening A03. Recorded, not routed
   around.

`/v1/status = exercised` is likewise a **serving-path concern deferred to L5** (REPORT-L0 handled its core
primitives the same way): `Load` has no live server invoking it in this tree, so the `exercised` ledger entry
is a wiring concern for the app surface, not this build.

## HOLES

- **H1 (home) — kept `services/plugin`, did not move it.** The contract offered a defensible alternative:
  split the `Manifest` *type* into `api/manifest` (a shared contract beside `api/envelope`) and keep the
  loader in a service. I kept the single `services/plugin` home because **`Load` mutates L3.2's registry** —
  it is a *service action*, not a pure data contract, and the manifest type has no consumer today that lives
  below the loader and would need it in `api/`. If L5's wiring later needs the `Manifest` type in `api/`
  without the loader (e.g. an app-config layer that builds manifests it does not itself load), that split
  becomes right and the gate's import moves with the seam — the properties don't. No drift today; flagging the
  trigger.

- **H-scope (NEW, a decision I made beyond the contract's literal enumeration — please rule on it).** The
  contract's `Load` doc enumerates **three** refusals (empty pack · off-vocab capability · name collision) and
  does not list a scope-vocabulary check. **I added a fourth: `Load` refuses a data scope outside the closed
  three.** Reason: `plugin.DataScope("corpus:write")` is constructable by a raw string cast — the one escape
  hatch the *missing const* (G-L4.2c) cannot close — and without a door check, `Load` would accept it and
  `MayTouch` would then grant corpus-write, which is precisely "the L2.2 invariant defeated at the plugin
  layer" the contract's own prose says this seam exists to prevent. The const-absence + this door check
  together make corpus-write ungrantable by *any* route. **No gate exercises a bogus scope, so this neither
  makes nor breaks a gate** — it is strictly a fail-closed hardening. If the reviewer considers it over-reach
  (a refusal not in the frozen enumeration), it is a one-line deletion; I judged the L2.2 alignment worth
  more than literal minimalism, and I record it first-class because it is the one place I went beyond the
  contract.

- **H2 (from CONTRACT, carried) — the `Grant`'s runtime *consumer* is still unspecified and LIVE-deferred.**
  I gated the closed *decision* (`Allows`/`MayTouch` fail closed). *Blocking a pack tool's out-of-scope router
  call at execution* needs the L1 router wired into the tool-execution path, which `docs/` does not specify and
  L3.2's frozen `Invoke(ctx, name, args)` (no scope arg) cannot express. Deferred to that wiring, same split
  L3/L4.2's contract took. **A03 is its backstop:** if nothing in production ever consults a `Grant`, A03 will
  flag `Allows`/`MayTouch` dead — so the deferral cannot silently rot into a proxy.

- **H-register-race (minor, named for honesty).** `Load`'s atomicity is validate-then-register over a
  pre-check sweep — fully atomic in the single-threaded manifest case the gate exercises (G-L4.1d). A
  *concurrent* racer registering a colliding name between my pre-check and my `Register` loop would make the
  loop error partway and leak the earlier tools. Closing that fully needs a batch/transactional API on L3.2's
  **frozen** `ToolRegistry` (it has none). I surface the residual `Register` error rather than swallow it. Not
  gate-tested, not in scope; recorded so acceptance isn't surprised.

## Anything in CONTRACT I think is wrong

**Nothing.** Every signature implemented verbatim. The contract is sound and its "corpus-write unconstructable
by absence" framing is right; my only addition (H-scope) *strengthens* it rather than disputing it, and I hand
that decision back rather than assume it. The one home question (H1) I resolved with an argument, per §2's
load-bearing channel; if the reviewer disagrees, the seam moves and the properties hold.

Stopping here for the reviewer's mutant pass — green is necessary, not sufficient (§3). The adversarial mutant
REVIEW-L4 pre-committed to inventing (a `Load` that registers-then-validates, reproducing the partial-
population defect directly) is the right one; my G-L4.1d bite-probe above is the same shape and already reds
on it.
