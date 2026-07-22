# Builder task — the mutant runner cannot run `livegate` mutants

*Reviewer hand-back. This is scripts/ infrastructure (yours), not a gate. It blocks the acceptance of every
LIVE unit, not just L1.3.*

## The bug

`scripts/mutants.sh` `apply_one` runs the gate under test with a **hardcoded build tag** (~line 151):

```sh
go test -tags gate "${gate_pkg}/" -run "${pattern}"
```

A `//go:build livegate` gate is **not compiled** under `-tags gate`, so `-run <pattern>` matches **zero
tests**, `go test` exits 0 ("no tests to run"), and `apply_one` reads that exit-0 as *"the gate stayed green ⇒
VACUOUS."*

**Proof (from the box):** of the three L1.3 mutants, only `g13d` (which is `//go:build gate`) bit correctly;
`g13b`/`g13c` (`//go:build livegate`) both reported vacuous. And a **manual** run confirmed the gate is sound —
`go test -tags livegate ./gates/L1.3/ -run TestG13b_SwapOnRealModelRefused` under the neutered digest check
goes **RED**. So the gate works; the runner never ran it.

**This is the runner's own anticipated trap, one case short.** The comment near line 113 already reasons about
"a non-matching `-run` pattern matches zero tests and `go test` exits 0" — but the guard covers the
wrong-*package* case, not the wrong-*build-tag* case. Same family; close the gap.

## The fix

**1. Run each gate under the build tags it actually needs.** Simplest robust form: run mutants with **both**
tags so a gate of either kind compiles —

```sh
go test -tags "gate livegate" "${gate_pkg}/" -run "${pattern}"
```

(A `//go:build gate` file still compiles under `gate,livegate`; a `//go:build livegate` file now compiles too.
Targeting a single test via `-run` means only that one runs — a `gate`-tagged mutant won't accidentally trigger
a `livegate` test.)

**2. Close the zero-tests-is-not-green hole — this is the load-bearing part.** `go test` exiting 0 must NOT be
read as "gate green" unless the gate **actually ran**. Add `-run` **coverage detection**: if the run matched
zero tests, that is a **runner error**, not a passing mutant. Concretely — `go test -run <pattern> -v` prints
`=== RUN <name>` for each test it runs; assert at least one `=== RUN` line matches, or treat it as
"gate did not execute — FAIL the mutant pass loudly," never as vacuous-or-green. A mutant whose gate never ran
is the exact false-green the whole regime exists to prevent.

**3. Livegate mutants are a box-only pass.** `-tags livegate` gates need Ollama + `provisioning/loadout.json`,
so they cannot run in CI. Keep `--apply-all` for the `gate`-tagged mutants (CI), and make the `livegate`
mutants run in a mode the operator invokes on the box — e.g. `--apply-live <dir>` (or `SC_LIVEGATE=1`), which
uses `-tags "gate livegate"` and is expected to be run by hand where the hardware is. Do **not** let a CI
`--apply-all` silently skip livegate mutants and report a clean pass — a skipped mutant must be visibly
*deferred to the box*, not counted as passed.

## Acceptance

- The three L1.3 mutants, run in the live mode on the box, must show **g13b, g13c, g13d all RED** (g13d also
  red under plain `-tags gate` in CI).
- A deliberately-broken calibration: a mutant whose `-run` pattern matches **no test** must make the pass
  **FAIL** ("gate did not execute"), never report VACUOUS or GREEN. That is the fix for the hole that let this
  through.

Then L1.3's mutant pass is real, and L1.3 is **done** — the first product capability done for a reason, on real
weights, with the §2.3 guarantee mutation-proven on live Ollama.
