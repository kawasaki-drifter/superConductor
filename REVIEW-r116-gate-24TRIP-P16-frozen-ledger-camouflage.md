# REVIEW r116 — GATE `24TRIP-P16` (the frozen-ledger delta detector is camouflaged)

**Phase C (gate a live OPEN·REVIEWER row).** `OPEN-FINDINGS` `24TRIP-P16` (MED, REVIEWER lane, gate-first)
was the only live frontier item: the A03 frozen-ledger delta detector — the meta-tripwire that guards every
OTHER tripwire against a silently-removed caller (`24SPILL-P21`) — has been RED-and-INVISIBLE for 33 commits,
and the remedy the gate's own text prompts would launder a census bug into the permanent ledger.

I authored **two RED gates, gate-first**, one per fix property. I wrote **no fix and no mutants** — those are
a subsequent pass (see "Lane" below). No product code touched. Tree clean but for the two new gate files.

## What the finding is (re-measured this pass, RUN)

- `TestA03Ledger_TheStandingSetIsFrozen` is **RED at HEAD** — `ADDED ./ExtractIngestor`, ledger 14→15.
- The redness is a **false positive**: `ExtractIngestor` (`embedded_ingestor.go:37`, root `package
  superconductor`) has a live production caller `cmd/scd/ingestor_bundle.go:24`
  (`superconductor.ExtractIngestor(dir)`); `go build ./cmd/scd` exits 0.
- Root cause: `a03DeadSet` matches internal imports by `strings.HasPrefix(p, "superconductor/")` — a
  **trailing slash**. The root package is imported as the bare `"superconductor"`, so `antipattern_test.go:127`
  `!HasPrefix("superconductor","superconductor/")` drops it; every cross-package caller of a root-package
  export is uncredited. Structural, not one-off.
- Why invisible: `just gates` runs the whole `./gates/antipattern/` package, which is **permanently FAIL by
  design** (`TestA03_NoTestOnlyExports`), so a delta hides behind the baseline red. And `just tripwire`
  selects *"every one but A03"* — `grep -c A03Ledger scripts/tripwire-observe.sh justfile` = **0, 0**;
  `just tripwire` = exit 0 GREEN while the ledger test is RED. A03 has two tests of opposite polarity and the
  name-prefix exclusion dropped the one that carries a per-round signal (`24TRIP-P2`'s own defect, one test over).

## Gates added (both RED at HEAD, both verified greenable by the intended fix)

### 1. `gates/D0/g12_frozen_ledger_carried_test.go` — Property 1 (observability). `package d0`.
`TestG12_FrozenLedgerDeltaDetectorIsCarried`. The load-bearing half: the delta detector must be a per-round
tripwire, independent of the permanently-red census. Placed in `gates/D0` because it reuses that unit's own
recipe scanner (`observedIndex`, `justRecipe`) — the same mechanism `G0.10` uses — and D0 is where the
tripwire-honesty family (g06–g11) already lives. **Both halves:**
- **Half A (registration, RED at HEAD):** the executed `tripwire` block must make an observation whose
  `--run` is exactly `TestA03Ledger_TheStandingSetIsFrozen` on `./gates/antipattern/`, `--want 1`,
  **unconditional**, and **not `--skip unreachable`** (the two escape hatches that would turn the delta into
  an exit-0 non-observation are closed). Read with `observedIndex`, not a grep — the obs call's *presence is
  the round observing the detector*.
- **Half B (teeth, RUN):** proves the requirement is meaningful, not a magic string — (1) `A04` selected
  alone greens through the baseline-FAIL package (the `-run` de-camouflage works); (2) the whole package is
  genuinely FAIL (the camouflage Half A works around is real); (3) the observer script, given the ledger
  selection, **tracks the ledger test's own verdict** rather than masking it behind the baseline.

### 2. `gates/antipattern/g_a03_root_export_credited_test.go` — Property 2 (census correctness). `package antipattern`.
`TestA03RootExport_CreditsCrossPackageCaller`. Placed in `gates/antipattern` because it calls the census
(`a03DeadSet`) directly and observes its **own output** — not a proxy. **Both halves:**
- **RED half:** a root-package export with a live cross-package caller (`./ExtractIngestor`) must NOT be in
  the dead set. RED at HEAD.
- **anti-vacuity half:** the census must STILL report a genuinely uncalled export dead
  (`services/seal/UnsealDEK`, a frozen ledger entry). A fix that blanket-credited the tree — the `23STORE-F4`
  shape, the correction that turns the detector off — greens the RED half; this half forbids exactly that.

## `--apply-all` result

**None run — this is a gate-first authoring pass, no mutants written.** Gate-first (`docs/03`, this prompt §4)
authors the exam RED *before* any fix; the certifying-mutant pass is at acceptance, after the fix lands. In
its place I verified each gate is **RED at HEAD for the right reason** and **greenable by the intended fix**,
by simulation (applied temporarily, then reverted — tree confirmed clean after each):

| gate | RED at HEAD (run) | GREEN under simulated intended fix (run) |
|---|---|---|
| `TestG12_FrozenLedgerDeltaDetectorIsCarried` | rc=1, "recipe makes NO observation of TestA03Ledger…" | rc=0 (added the `obs` line → both halves + teeth pass) |
| `TestA03RootExport_CreditsCrossPackageCaller` | rc=1, "census lists `./ExtractIngestor` as having no caller" | rc=0 (bare `"superconductor"`→dir `.`; anti-vacuity held) |

Corroborating runs: `TestA03Ledger_TheStandingSetIsFrozen` itself goes back to GREEN (ledger unchanged at 14)
under the simulated census fix — confirming ExtractIngestor was a false positive. `A04`-selected rc=0 through
the FAIL package; whole-package rc=1; observer over the ledger selection rc=1 (tracks the RED ledger).

## The certifying mutants OWED AT ACCEPTANCE (recorded now, for the pass that lands the fix)

- **g12 (Property 1):** revert the new `obs` line out of the `tripwire` recipe → `TestG12…` reds (no carrier).
  The teeth-half is already exercised by the fixed state; the covering mutant is the carrier-removal.
- **census (Property 2):** revert the census fix to the slash-only prefix match (`if !HasPrefix(p,
  "superconductor/") { continue }`) → `./ExtractIngestor` is listed dead → `TestA03RootExport…` reds. This is
  the finding's exact regression, reproduced.
- **HOLE, recorded in the gate header:** the OVER-credit direction specific to the root package (a broken fix
  that credits EVERY root-`superconductor` export regardless of caller) is **not gateable on this tree** —
  `ExtractIngestor` is the only root-package export today and it HAS a caller, so there is no uncalled root
  export to plant, and `a03DeadSet` scans the real tree not a fixture. The acceptance reviewer **must verify
  by reading** that the fix is NARROW (map the bare `"superconductor"` import to dir `.` ONLY, leaving the
  no-caller flag intact) and record it. The anti-vacuity half catches a blanket-credit over the *whole* tree;
  it cannot catch a blanket-credit scoped to *only* the root package.

## Lane — this is REVIEWER work end-to-end, NOT a builder handoff

The `OPEN-FINDINGS` note reads *"the census fix is builder work."* **That is not right, and it matters.** Both
fix properties live in files the builder may not touch: the census is `gates/antipattern/antipattern_test.go`
(`//go:build gate`), and the tripwire selection is `justfile` + `gates/D0` `declaredIndex` — reviewer/gate
machinery. The **builder never writes `gates/`** (`docs/03`, this prompt §0), so the fix + mutant pass is a
**subsequent REVIEWER pass**, not a build-to-green. The gate-first separation still holds across passes: these
gates were authored blind to any fix (there was none), verified RED, and are frozen; a later pass applies the
census + selection fix and adds the certifying mutants above. When it lands the `obs` line it must also add
the `declaredIndex` entry in `gates/D0/g10` (G0.10 enforces recipe↔declaration) — G0.10 stays green today
because I changed neither.

The governance fork the finding flags for Dave — **fix the census vs. add `ExtractIngestor` to `a03Ledger`** —
is foreclosed correctly by these gates: the census gate's own failure text and the ledger's escape-hatch trap
both point at the census fix, and adding the symbol to `a03Ledger` would leave `TestA03RootExport…` RED (it
observes the census, not the ledger), so the wrong fork does not go green.

## Builder's HOLES / hand-backs (from REPORT post-r115, `f45b4469`)

- **Hand-back 2 (A03 census RED at HEAD, false positive): CONFIRMED, and it is exactly `24TRIP-P16`.** The
  builder was **right** — `ExtractIngestor` has a live caller and the census is blind to the bare root import.
  I re-ran the whole chain (build + call site + census output) and it holds. Credit where due: the builder
  found a red gate on a false positive, diagnosed the `modPrefix` slash cause, and **handed it back rather
  than silencing it by editing a03Ledger** — the correct refusal. This pass turns that hand-back into gates.
- **Hand-back 1 (the `24SWEEP` creation-half seam is reviewer-coupled): DEFERRED this pass, acknowledged.**
  It is a *different* frontier item (creation-half RAM-scratch pins), not `24TRIP-P16`, and it was correctly
  identified as reviewer-coupled (a new exported seam moves the frozen a03 ledger, a gate file the builder
  can't edit; and building the seam before its gate inverts gate-first). I took the higher-priority live
  OPEN·REVIEWER row instead. The builder's proposed flow (reviewer authors the creation-half gate + gives the
  seam CONTRACT + adds the ledger entry, builder implements to it) is sound and stands for a future pass; the
  builder was also right that `scratchIsRAMBacked` as-is would only support a VACUOUS gate (`23STORE-F4`
  shape) — do not adopt it. **Note:** once the Property-2 census fix lands, a new root-package export added
  ahead of its consumer would correctly appear in the ledger again — the census fix does not weaken A03's
  governance function, it only stops crediting-blindness on the *cross-package-called* root exports.

## My own errors, named

**I polluted the working repo and had to recover.** Running `go test -tags gate ./gates/D0/` (the *whole*
package) executes `TestG03c_RunnerAppliesMutantsAndAssertsRed`, which invokes the **mutant runner** — and the
runner makes real `git` temp-commits. I ran several `go test` jobs in the background concurrently, which
tripped the runner's "A COMMIT LANDED DURING THIS APPLY" safety (the `24RUN-P4` lost-source guard): it
refused to reset and **left 15 `temp-mutant` commits stacked on HEAD plus a mutated `scripts/tripwire-observe.sh`
in the tree.** I verified every stray commit was a `temp-mutant` and the dirty file was a mutant leftover
(the g07 skip-anchor mutation), then `git reset --hard 7f7d3578` back to the original clean HEAD. From then on
I ran every gate with a targeted `-run` pattern and never the D0 package whole. Recorded so the next pass does
not repeat it: **never run `./gates/D0/` (or `just mutants`) whole while other git-touching work is in
flight, and prefer `-run` for spot checks.**

## Tripwires / state

I did not run `just tripwire` whole this pass (its green verdict is itself subject to this finding — it
excludes the very detector at issue). The two new gates make `gates/antipattern` (already RED by design) and
`gates/D0` RED — the expected gate-first state; both are covered-by-mutant at acceptance, not now. No other
gate touched; `declaredIndex`/G0.10 unchanged and green.
