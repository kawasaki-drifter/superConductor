# REVIEW-L4 — gating the Plugin/Pack tier (§4), and closing two reopens landed today

**Phase C — gate the next unit.** The frontier: D0 · L2.1 · L2.2 · L1.1 · SPINE · L3 · L0 are all accepted
(mutants red); **L5 is gated to its floor and, per `REVIEW-L5.md`, cannot reach `done` in the current tree** —
it hands off explicitly to **L4** as the next buildable, Go-gateable unit. `docs/02` order is
`… L0 → L5 → L4`, and L4 depends only on the already-frozen L3.2 registry. So the next *ungated* unit is L4.
**I did not read any L4 implementation — there is none** (`services/plugin/` is absent).

## A prior iteration had already started this gate — I finished it, I did not clobber it

`gates/L4/` existed uncommitted (untracked), created earlier today: a complete, well-reasoned `CONTRACT.md`,
the `l41/` helpers, and the G-L4.1b compile fixture — **but no gate test file.** I read the contract, judged it
**sound and stronger than the draft I had begun** (it types capabilities as the real `router.Capability`
closed set rather than strings — closing the exact stringly-typed hole `docs/01 §4 [MEASURED]` names — and
makes `corpus:write` an *unconstructable* scope rather than a checked one). I treated it as the frozen contract
and **wrote the executable gates it was missing.**

### Gates added (all `//go:build gate`, importing the real `services/agent` + `services/router`)

- **`gates/L4/l41/g_l41_manifest_test.go`** — L4.1, the manifest convention:
  - **G-L4.1a** — `Load` populates the registry with *exactly* the pack's tools, and **each is invokable
    through `r.Invoke` to its own handler's output** — the effect (a tool that runs), not a field or a name in
    a list. Also the positive/both-halves companion to every refusal below (Load does not reject everything).
  - **G-L4.1b** — a manifest tool built from a **bare name string does not compile** (`AddTool` takes
    `agent.Tool`, never a string). Fixture-copy + `go build`, asserting the failure names `agent.Tool` — so a
    typo or the (current) missing-package error reads **INCONCLUSIVE = RED**, never a vacuous pass (`docs/04`
    #10). Mirrors the accepted G-L3.2a one layer up.
  - **G-L4.1c** — an **empty pack (zero tools) is refused** at `Load` and the registry is left untouched
    (`docs/04` #6, the empty-set-passes class).
  - **G-L4.1d** — `Load` is **atomic**: a manifest whose second tool collides with an incumbent fails the
    whole load and **does not leak the first tool** in (`docs/04` #14, partial-population-under-error). The
    colliding tool is placed *after* a fresh one, so a naive sequential loader is caught.
- **`gates/L4/l42/g_l42_permissions_test.go`** (+ its own `helpers_test.go`, `fixtures/corpus_write.go.fixture`)
  — L4.2, capability-scoped permissions:
  - **G-L4.2a** — the `Grant` **fails closed**: a declared cap/scope is allowed (not deny-everything), an
    undeclared-but-valid one is denied (least privilege), and an **empty-declaration pack grants nothing**
    (`docs/04` #13 fail-open, #8 a predicate that cannot say no).
  - **G-L4.2b** — a capability **outside `router`'s closed six** is refused at `Load`; the six real ones load
    (`docs/04` #7/#10 — `router.Capability` is a string type, so the runtime check is real, not decorative).
  - **G-L4.2c** — **`plugin.CorpusWrite` is unconstructable** (no such `DataScope`; a fixture referencing it
    does not compile), with the three real scopes asserted to exist by a package-level `var`. The corpus is
    never writable by the running system (`docs/02` L2.2) — the scope must not *exist* to be granted.

### Run result — RED, and red for exactly the right reason

```
$ go test -tags gate ./gates/L4/...
# superconductor/gates/L4/l41
gates/L4/l41/g_l41_manifest_test.go:27:2: package superconductor/services/plugin is not in std …
FAIL	superconductor/gates/L4/l41 [setup failed]
# superconductor/gates/L4/l42
… package superconductor/services/plugin is not in std …
FAIL	superconductor/gates/L4/l42 [setup failed]
```

**The ONLY build error is the absent `services/plugin` package.** Every reference to the real `agent` and
`router` symbols compiles. This is the intended §4 property — *"They import the real package, so a signature
drift means the gate does not compile, and that is red. They will not compile until the builder builds."* The
gate is red because the unit is unbuilt, and it goes green only when `services/plugin` matches the contract.

## Two reopens landed today — I ran the mechanical pass that closes them

Both were landed (commits) but their `--apply-all` verification was not yet recorded in a review. My word is
not the pass; here is the pass, verbatim:

- **L2.1 / G2.1g reopen (`e.Class = X` provenance-laundering, the out-of-loop audit's finding).** The gate was
  rewritten to scan the core for the **assignment effect** `\.(Class|Kind)\b\s*=[^=]` rather than a `Set…`
  method name, and the mutant rewritten to inject `e.Class = envelope.Measured` into a *consumer*
  (`services/knowledge/store.go`) — the exact statement the old setter-regex was green over.
  ```
  $ sh scripts/mutants.sh --apply-all gates/L2.1
    … g21g-class-setter.sh: RED  (gate TestG21g_ClassNotReassignedInCore caught it)
  MUTANT PASS: every recorded mutant made its gate RED.   (8/8)
  ```
  **The reopen is closed.** The proxy the audit found is now an effect scan, and its adversarial mutant reds.
- **L1.1 / blob-seam fix.**
  ```
  $ sh scripts/mutants.sh --apply-all gates/L1.1
  MUTANT PASS: every recorded mutant made its gate RED.   (9/9)
  ```

## The one thing that must not be glossed: `just gates` is RED right now, and mostly by design

The full suite has **two** reds, and I separate them because they are not the same kind:

1. **`gates/L4/*` — red-until-built.** Correct and expected for a gate authored before its unit (above).
2. **`gates/antipattern` A03 — red by dead wiring, and PREDICTED.** `TestA03_NoTestOnlyExports` flags 17
   exported symbols across `api/grounding`, `api/prompts`, `core/{auth,repair-broker,supervisor}`,
   `services/{agent,guard,knowledge}` whose only callers are tests. This is **not a regression** — the builder
   predicted it repeatedly (`REPORT-SPINE-prompts.md`: *"surfaced by A03 as dead until L3 wires them"*;
   `REPORT-SPINE-auth.md` H1). The cores are built; the **wiring tier that calls them into production is L4/L5,
   which is exactly what I just gated.** Building `services/plugin.Load` gives `agent.NewToolRegistry`/
   `Register` their first production caller; the app surface (L5) gives the guard/grounding/auth spine theirs.
   **This is builder work, not reviewer work** — I do not write product code, and A03 is not a gate defect. But
   I record it plainly because a permanently-red `just gates` erodes the "green = good" signal, and *that*
   tension is real: it is discharged only when L4/L5 wire the spine, not by muting A03.

## Builder `## HOLES` — resolved or deferred

**None to resolve.** L4 has no builder report (`services/plugin/` is unbuilt). The holes here are the
reviewer's, carried in `gates/L4/CONTRACT.md` §Holes:

- **H1 — home package.** `docs/05 §2` names no `plugin/`/`pack/` dir. `services/plugin` is the most-defensible
  reading (it ships, it's Go, it populates L3's registry). I verified the depguard layer rules
  (`.golangci.yml`) do **not** block a `services/plugin → services/{agent,router}` import — the only rule
  constrains `core/**`, and `gates/` is lint-excluded — so the home is buildable. If the builder moves it, the
  gate's import drifts red; **bring the argument to the report**, the channel is load-bearing.
- **H2 — `Permits`/`Grant` gates the DECISION; runtime enforcement is deferred LIVE.** The full L4.2 effect —
  a pack tool blocked *at execution* from an undeclared scope — needs the router wired into the tool-execution
  path, unspecified in `docs/` and not expressible against L3.2's **frozen** `Invoke(ctx, name, args)`
  (no scope arg). Gated the closed decision now; deferred the wiring, same split L3.3/L3.4 took. **Named
  first-class because this is the one that could rot into a proxy** — and A03 is its backstop: if nothing in
  production ever consults the `Grant`, A03 will flag it dead.
- **H3/H4** — signatures are reviewer-authored over effect-mandating docs (drift = compile-red, intended);
  data scopes are opaque strings.

## What prior rounds / the builder were right about

- **The prior L4 iteration's contract is better than the one I started.** Typing capabilities as the real
  `router.Capability` closed set (not strings) closes the stringly-typed coupling `docs/01 §4 [MEASURED]`
  bled a month over; making `corpus:write` *unconstructable* rather than *checked* is the `docs/04`-shape
  "absence is the honest representation of absence" applied correctly. I adopted both wholesale.
- **The L3 deferral precedent** (Logic-only now / LIVE later, `gates/L3/CONTRACT.md`) is the right shape for
  L4.2's runtime half, and I copied a decision the loop already got right rather than inventing one — the same
  call `REVIEW-L5.md` made and was right about.
- **The out-of-loop audit was right about G2.1g**, and the reopen it forced now reds on the field-assignment
  path its self-authored predecessor could not see. The audit earned its keep; I recorded its close above.

## My own errors and limits, named

- **The compile-negative gates (G-L4.1b, G-L4.2c) cannot be fully proven correct without the built package,
  which I must not write.** I verified they fail today *only* on the missing `plugin` package and that their
  message-substring guards (`agent.Tool`, `CorpusWrite`) keep the missing-package error reading RED not vacuous
  — but the final proof that they go *green on the right build and red on the wrong one* is an acceptance-time
  check against the real `services/plugin`, and I state that rather than claim it now.
- **I inherited a contract I did not author and froze it by completing it.** If the builder's build exposes a
  flaw in a signature I merely adopted, that is on this gate, not on the prior iteration — I read it, I judged
  it sound, I own it now.
- **A03 red is a standing tension I can name but not close.** I am recording it for the third review in a row;
  it does not resolve until the wiring lands, and I want it on the record that a green `just gates` is *not*
  currently achievable and *should not be forced* by weakening A03.

## For the next round

- **If the builder builds L4** (`services/plugin`) → **Phase A**: read it *then*, write mutants under
  `gates/L4/l41/mutants/` and `gates/L4/l42/mutants/`, and run `--apply-all` on each. The adversarial mutant to
  invent (checklist the audit added): a `Load` that validates-then-registers vs. one that registers-then-
  validates — G-L4.1d guards it, but the acceptance mutant should reproduce the *partial-population* defect
  directly, not an adjacent one.
- **If gating further ahead is wanted first** → the remaining deferred surfaces (L3.3/L3.4/L3.5, L5.2–L5.5) are
  all blocked on unbuilt product API or LIVE harnesses, per their contracts. L4 is the buildable frontier.
