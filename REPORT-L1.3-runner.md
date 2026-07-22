# REPORT — the mutant runner now runs `livegate` mutants (hand-back resolved)

*Builder pass. Fixes `scripts/mutants.sh` per `REVIEW-L1.3-runner-livegate.md`. This is scripts/ infrastructure
(D0.3, mine), not a gate — I touched no `gates/` file and no Go source. Commit `9ba8369` on `main`.*

## The bug (reviewer's diagnosis, confirmed)

`apply_one` ran every gate under a hardcoded `-tags gate`. A `//go:build livegate` gate is not compiled under
`-tags gate`, so its `-run` pattern matched **zero tests**, `go test` exited 0 ("no tests to run"), and the
runner read that exit-0 as *"the gate stayed green ⇒ VACUOUS."* g13b/g13c reported false-VACUOUS under
`--apply-all`; only g13d (a `//go:build gate` static scan) bit.

## The fix

1. **Classify, then run under the right tags.** Before mutating (clean tree), `count_matches` asks
   `go test -list <pattern>` how many tests the gate's `-run` pattern matches under `-tags gate` vs
   `-tags "gate livegate"`. `-list` compiles but does not run, so it needs no Ollama and is CI-safe.
   - matches under `gate` → run under `-tags gate` (CI-runnable).
   - matches only under `gate livegate` → it's a livegate gate; run under `-tags "gate livegate"`.
   - matches under neither → **runner error** (below).

2. **Zero tests matched is a runner error, never green — the load-bearing part.** If the pattern matches no
   test under any tag set, `apply_one` returns 4 and prints `GATE DID NOT EXECUTE … NOT a passing mutant`; the
   pass fails. A run-time backstop also counts `=== RUN` lines from the actual mutated run and fails the same
   way if zero tests executed (e.g. a compile break under the mutation). A gate that never ran is never read as
   passing.

3. **Livegate is a box-only pass.** `--apply-all` is the CI pass: gate-tagged mutants run; livegate mutants are
   **DEFERRED visibly** (`return 5`, counted separately) and the summary says
   `MUTANT PASS (CI): … N livegate mutant(s) DEFERRED to the box — NOT certified here`. It never silently skips
   them and never claims they passed. `--apply-live <dir>` runs everything under the tags each gate needs, for
   the operator to invoke on the hardware.

## Commands I ran (verbatim results)

```
$ sh scripts/mutants.sh --apply-all gates/L1.3          # CI mode
  g13b-neuter-digest.sh: DEFERRED to the box (livegate …)
  g13c-refuse-all.sh:    DEFERRED to the box (livegate …)
  g13d-engine-branch.sh: RED  (gate TestG13d_EngineIsNotAControl caught it, -tags 'gate')
  MUTANT PASS (CI): every gate-tagged mutant made its gate RED; 2 livegate mutant(s) DEFERRED …   exit 0

$ sh scripts/mutants.sh --apply-live gates/L1.3         # box mode (Ollama + provisioning/loadout.json present)
  g13b-neuter-digest.sh: RED  (… -tags 'gate livegate')
  g13c-refuse-all.sh:    RED  (… -tags 'gate livegate')
  g13d-engine-branch.sh: RED  (… -tags 'gate')
  MUTANT PASS: every recorded mutant made its gate RED.                                          exit 0
  # tree clean afterward; router.go:280 restored to `if got != e.Digest {`; HEAD unchanged.

# Calibration (the reviewer's acceptance case): a mutant whose -run pattern matches no test must FAIL.
$ sh scripts/mutants.sh --apply <bogus>.sh   # .gate = TestThisMatchesNothingAtAll
  bogus.sh: GATE DID NOT EXECUTE — … matches no test … Runner/gate error, NOT a passing mutant.   exit 4

# Backward-compat: an all-gate-tagged unit is unchanged.
$ sh scripts/mutants.sh --apply-all gates/L5
  5/5 RED → MUTANT PASS.                                                                          exit 0
```

Baseline was GREEN first (`go test -tags livegate -count=1 -p 1 ./gates/L1.3/` → ok) — a RED means nothing
without it.

## Acceptance (from the hand-back) — met

- The three L1.3 mutants, run live on the box, are **g13b, g13c, g13d all RED**; g13d also RED under plain
  `-tags gate` in CI. ✅
- A mutant whose `-run` pattern matches no test makes the pass **FAIL** ("gate did not execute"), never VACUOUS
  or GREEN. ✅

## HOLES

1. **Mixed-kind `-run` patterns aren't split.** Classification treats a pattern as CI-runnable if *any* matching
   test compiles under `-tags gate`. A pattern that matched both a `gate` and a `livegate` test would run only
   its gate-tagged subset in CI and never defer the livegate subset. No recorded mutant does this (patterns are
   per-test by construction), and `--apply-live` covers everything anyway — parked, not fixed.
2. **A compile break under a mutant is reported as "GATE DID NOT EXECUTE", not RED.** If a mutation makes the
   gate package fail to compile, 0 tests run and I fail the pass loudly rather than counting the compile break
   as a catch. That is the honest call (it surfaces to a human), but a reviewer who *intends* a
   compile-breaking mutant to count as RED would see it flagged instead. None of the current mutants rely on
   this; flagged so the semantics are explicit.
3. **`--apply` (single) runs in `live` mode.** Running `--apply` on a livegate mutant off-box (no Ollama) will
   fail at run time. `--apply` is a targeted manual tool; the mechanical pass uses `--apply-all`/`--apply-live`.
   Noted, not gated.
4. **The pass reverts every dirty non-gates file to HEAD.** `changed` is all dirty non-gates files, so an
   operator's own uncommitted edits get swept into the temp-commit/restore and reverted (it cost me one re-do
   of this very script). Pre-existing behaviour; I added an in-script note ("commit your work before running a
   pass") rather than change the restore scope, since narrowing it risks the safety property it exists for.

## On `GATES.md`/`CONTRACT.md`

Nothing here touches a gate contract — this is the runner. The L1.3 gate/contract observations remain as filed
in `REPORT-L1.3.md`; the reviewer already ruled on them (`REVIEW-L1.3-livemutants-verified.md`). L1.3 is now
certifiable by the mechanical live pass; formal acceptance is the reviewer's.
