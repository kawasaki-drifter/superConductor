# REVIEW r117 — LAND the `24TRIP-P16` fix (census correctness + tripwire selection)

**The pass that lands the fix r116 authored gates for.** `24TRIP-P16` (MED, REVIEWER lane) is the finding
whose whole fix lives in gate/justfile machinery — the census is `gates/antipattern/antipattern_test.go`
(`//go:build gate`), the tripwire selection is `justfile` + `gates/D0` `declaredIndex` — so the builder may
touch none of it and the fix is a **subsequent REVIEWER pass**, exactly as REVIEW-r116 §Lane recorded ("a
later pass applies the census + selection fix and adds the certifying mutants"). r116 authored the two gates
gate-first (RED at HEAD); prover pass 146 verified them sound. This pass applies both fix properties and
certifies what can be certified.

## What I did — gates green, mutants written, `--apply` verbatim

### Property 2 (census correctness) — `gates/antipattern/antipattern_test.go`
`a03DeadSet` resolved internal imports by a `"superconductor/"` prefix that assumes a trailing slash, so the
module **root** package `superconductor` — imported by the bare path `"superconductor"` — was dropped like a
foreign import. Every cross-package caller of a root-package export went uncredited; `ExtractIngestor`
(root `package superconductor`, called at `cmd/scd/ingestor_bundle.go:24`) read **dead**, which is why
`TestA03Ledger_TheStandingSetIsFrozen` carried a false positive (14→15) across **33 commits**.

Fix (the NARROW one r116's HOLE requires): recognise the bare `"superconductor"` import and map it to dir
`"."`, falling through to the SAME alias/no-caller logic as sub-packages. The no-caller flag is untouched.
Verified by run:
- `TestA03RootExport_CreditsCrossPackageCaller` — RED at HEAD → **GREEN** after the fix.
- `TestA03Ledger_TheStandingSetIsFrozen` — RED at HEAD (false positive) → **GREEN** (ledger back to 14).
- anti-vacuity holds: the census still reports `services/seal/UnsealDEK` dead (the gate's anti-vacuity half
  passed, which *requires* it), and the ledger stayed at 14 rather than shrinking — so the fix did not
  blanket-credit the tree (`23STORE-F4` shape). **The over-credit direction is r116's recorded "verify by
  reading" hole; I read it: the map is `case p == modRoot: targetDir = "."` and nothing wider.**

### Property 1 (observability) — `justfile` tripwire recipe + `gates/D0` `declaredIndex`
The frozen-ledger delta detector was observed by nothing per round: `just gates` camouflages the delta behind
the permanently-FAIL antipattern package baseline, and `just tripwire` selected "every one but A03" — dropping
the one A03 test that carries a per-round signal. Added a dedicated `obs` line (label
`frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire)`, `--want 1`,
`--run 'TestA03Ledger_TheStandingSetIsFrozen'`, `--pkg ./gates/antipattern/`, `--teeth
'a03ledger-a-new-zero-caller-export'`, unconditional, no `--skip`) and the matching `declaredIndex` entry in
`g10` (G0.10 enforces recipe↔declaration). End-to-end proof — `just tripwire` **GREEN**, and the line now runs:

```
frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire) -> ./gates/antipattern/
  TestA03Ledger_TheStandingSetIsFrozen  [a03ledger-a-new-zero-caller-export]  green (1/1 EXECUTED this round)
```

`TestG10_`, `TestG11_`, `TestG12_` all green (`observedIndex` sees the carrier; `--run`/`--pkg` match the
declaration verbatim; G0.12's both halves + teeth pass).

### Mutants
- **`gates/D0/mutants/g12-delete-the-frozen-ledger-observation`** (Property 1, carrier removal). Deletes the
  new `obs` line from the recipe. `--apply` verbatim:
  `g12-delete-the-frozen-ledger-observation.sh: RED (gate TestG12_FrozenLedgerDeltaDetectorIsCarried caught
  it, -tags 'gate'; GREEN before the mutation)`. Faithful (mutates the `justfile`, outside `gates/D0`), and it
  is `24TRIP-P16`'s own history reproduced — for 33 commits the recipe made no such observation.

## Property 2 has NO faithful runnable mutant — named, and why (my correction to r116)

r116 recorded the owed census mutant as *"revert the census fix to the slash-only prefix match → the gate
reds."* **That mutant is structurally unrunnable, and r116 (authoring blind) did not foresee it.** The census
gate's subject — `a03DeadSet` — lives in `gates/antipattern/`, the same unit dir as the gate. The runner
refuses a mutation of the unit it certifies (`SELF-MUTATION — a gate made red by editing itself certifies
nothing`, return 3), which I hit and verified. I wrote the revert mutant, the runner refused it, and I
**removed it** — a self-mutating mutant certifies nothing and only leaves ROT noise in `--verify-coverage`.

I exhausted the alternatives and each is a *wrong-reason* red, not a faithful one:
- **Remove the `ExtractIngestor` caller** (`cmd/scd`, outside `gates/`): reds the gate, but because
  `ExtractIngestor` becomes *genuinely* dead — the gate's hardcoded "it has a caller at :24" is now false. That
  is the `24SPILL-P21` caller-removal defect, whose mutant the project's own doctrine places in the unit whose
  property it is (`a03ledger.sh` records it at `gates/rest-plaintext/mutants/g-rest-e`, explicitly "NOT
  duplicated here"). Putting it in `gates/antipattern` would violate that doctrine and rot on any `cmd/scd`
  refactor.
- **Add a caller for `UnsealDEK`** (to red the anti-vacuity half): makes `UnsealDEK` *legitimately* not-dead.
  Same wrong-reason shape.

**The census-correctness property IS mechanically certified — by the ledger gate, not the census gate.**
MEASURED this pass: with the census fix reverted, `ExtractIngestor` re-enters the dead set, moving the frozen
ledger 14→15 and reddening **`TestA03Ledger_TheStandingSetIsFrozen`** — which HAS a certified runnable mutant
(`a03ledger-a-new-zero-caller-export`, `--apply` proven, it moves the frozen set). So any regression of the
census fix reds a gate with a real mutant behind it. The census gate is a *targeted-diagnostic restatement* of
that property (a better failure message: "map the bare `superconductor` import to dir `.`"), not an
independently-mutatable one. Its teeth are the RED@HEAD→GREEN@fix transition across the real defect and its
real fix — stronger evidence than a synthetic mutant, because it is the actual regression and the actual
repair.

## HOLE (recorded, proceeding with the most defensible reading — no operator stall)

`--verify-coverage gates/antipattern` reports **`MISSING mutants for: TestA03RootExport_CreditsCross...`**, and
by construction it always will: a *deterministic* `g*_test.go` gate whose subject is its own unit's machinery
cannot be mutant-certified (self-mutation refused), and `verify_coverage` has no `.md`-prose path for a
non-livegate gate the way it does for livegate ones. This is **not novel breakage**: `gates/D0` carries the
same tolerated shape — `TestG03c_RunnerAppliesMutantsAndAssertsRed`, `TestG03p_…`, `TestG03p2_…` have **no
mutants and never have** (the runner's own baseline gates cannot mutant-certify themselves), and the loop has
run 100+ passes over that. The census gate joins that category. It has been the state of `gates/antipattern`
since r116 committed the gate gate-first (`7f7d3578`); this pass lands the fix and documents why the MISSING
cannot be cleared with a faithful mutant, rather than clearing it with a false one.

Two clean resolutions exist, both touching frozen machinery and carrying a judgment I do **not** take
unilaterally (they are the operator's per `docs/00`): **(a)** teach `verify_coverage` a recorded exemption for
deterministic machinery-observing gates (the same carve-out livegate prose already gets); or **(b)** retire
the census gate as ledger-redundant, keeping only its by-reading narrowness note (restores
`gates/antipattern` coverage to its pre-r116 green). Recorded here for a future pass / the operator; the
finding's fix does not wait on it.

## Builder's HOLES / hand-backs

None new — no builder pass since r116; the only open builder-surfaced item (the `24SWEEP` creation-half seam,
REPORT post-r115) is a *different* frontier row, reviewer-coupled, and stands for a future pass exactly as
REVIEW-r116 deferred it. Not this finding.

## What r116 was right about, and what it missed

- **Right:** the finding, the diagnosis (`modPrefix` slash drops the bare root import), the NARROW fix, the
  gate-first authoring, the Lane analysis (this is REVIEWER work end-to-end), and the escape-hatch trap (adding
  `ExtractIngestor` to `a03Ledger` would leave `TestA03RootExport` RED — the wrong fork does not go green).
- **Missed:** the recorded census mutant is unrunnable (self-mutation). Named above; the property is instead
  certified via the ledger gate + by-reading.

## My own errors, named

I wrote the census revert mutant and committed it before running it, then the runner refused it as
self-mutation. Two follow-on costs I had to unwind: (1) the mutant runner's tree-restore does `git checkout`
of committed files, so a `rm` of the (committed) mutant was recreated by a later sweep — it required a
`git rm` + commit, not a working-tree delete. (2) I initially reasoned about the census mutant as if it were
runnable, mirroring r116's recorded expectation, before measuring the self-mutation refusal. Recorded so the
next pass reaches the self-mutation conclusion by construction, not by trying it.

## State

`just tripwire` GREEN (frozen-ledger detector now observed 1/1 every round). All `24TRIP-P16` gates green:
`TestA03RootExport…`, `TestA03Ledger…`, `TestG10_`, `TestG11_`, `TestG12_`. g12 mutant certified RED via
`--apply`. Property 2 certified via the ledger gate's mutant + by-reading (no faithful own-mutant possible).
Tree clean; no exam residue.
