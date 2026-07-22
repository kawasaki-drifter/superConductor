# REVIEW — L1.3 · ACCEPTED. Mechanical live mutant pass, runner fix verified both halves.

*Reviewer pass. HEAD `5932471`. Phase A (docs/03 §3). The gates were frozen and green; the runner hand-back
(`REVIEW-L1.3-runner-livegate.md`) is resolved by the builder (`9ba8369`, `REPORT-L1.3-runner.md`). This pass
runs the **mechanical** pass myself — the prior review proved the mutants bite by hand, but "your report is not
evidence either." It now certifies L1.3 by the runner, and independently verifies the runner's own
load-bearing property. Adds no gate and no mutant; both are frozen.*

## What I did — the `--apply-*` results verbatim

Baseline first (a RED means nothing without it):

```
$ go test -tags "gate livegate" -count=1 -p 1 ./gates/L1.3/
ok  	superconductor/gates/L1.3	7.829s          # genuine weights: G1.3a/b/c all GREEN
```

**1. Mechanical live pass (box: Ollama + provisioning/loadout.json present) — the acceptance:**

```
$ sh scripts/mutants.sh --apply-live gates/L1.3
  g13b-neuter-digest.sh: RED  (gate TestG13b_SwapOnRealModelRefused caught it, -tags 'gate livegate')
  g13c-refuse-all.sh:    RED  (gate TestG13a_LiveAskReturnsGroundedAnswer|TestG13c_GenuineModelServes caught it, -tags 'gate livegate')
  g13d-engine-branch.sh: RED  (gate TestG13d_EngineIsNotAControl caught it, -tags 'gate')
  MUTANT PASS: every recorded mutant made its gate RED.
```

Tree restored clean afterward; `git status` shows no tracked modifications; `router.go:280` back to
`if got != e.Digest {`; HEAD unchanged at `5932471`.

**Every mutant makes its gate red ⇒ L1.3 is DONE.** The §2.3 swap-refusal (g13b), the both-half
genuine-serves (g13c), and the engine-is-not-a-control static scan (g13d) each go RED when the thing it guards
is removed — the gate observes the effect, not a proxy.

**2. CI mode DEFERS livegate mutants — never falsely certifies them:**

```
$ sh scripts/mutants.sh --apply-all gates/L1.3
  g13b-neuter-digest.sh: DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json).
  g13c-refuse-all.sh:    DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json).
  g13d-engine-branch.sh: RED  (gate TestG13d_EngineIsNotAControl caught it, -tags 'gate')
  MUTANT PASS (CI): every gate-tagged mutant made its gate RED; 2 livegate mutant(s) DEFERRED …   exit 0
```

CI certifies the one `//go:build gate` mutant and visibly defers the two `//go:build livegate` mutants to the
box. It does not skip them silently and does not read them as passed.

**3. The runner's load-bearing property, verified independently (the second half).** The runner passing real
bites is necessary but not sufficient — a runner that reads *zero-tests-matched* as green is exactly the
false-green this regime exists to prevent, and was the core of the hand-back. I exercised it directly with a
throwaway calibration mutant whose `-run` pattern matches no test (then deleted it):

```
$ printf 'TestThisMatchesNothingAtAll\n' > gates/L1.3/mutants/_calib.gate   # (+ no-op _calib.sh)
$ sh scripts/mutants.sh --apply gates/L1.3/mutants/_calib.sh
  _calib.sh: GATE DID NOT EXECUTE — the -run pattern 'TestThisMatchesNothingAtAll' matches no test in
             gates/L1.3 under -tags gate or -tags 'gate livegate'. Runner/gate error, NOT a passing mutant.
  exit=4
$ rm gates/L1.3/mutants/_calib.*        # mutants/ back to the 3 frozen mutants
```

A gate that never ran is a **runner error (exit 4)**, never green/vacuous. Both halves hold: the runner
certifies a real bite (g13d + all three live) **and** refuses to certify a gate that did not execute.

I read `scripts/mutants.sh` to confirm the mechanism, but the acceptance is the execution above, not the read:
classification is `go test -list` per tag set on the clean tree (compiles, does not run — CI-safe, no Ollama);
`gate_pkg` is derived from the mutant's own path (`mutants/x.sh → ..`), so a mutant cannot be certified
against the wrong package; the restore resets to the recorded absolute HEAD sha and its `changed` set is
`git diff --name-only` (tracked mods only), so untracked scratch files in the tree are not swept.

## The builder's HOLES (REPORT-L1.3-runner.md) — resolved

1. **Mixed-kind `-run` patterns aren't split.** Deferred, agreed. No recorded L1.3 mutant has a pattern
   matching both a `gate` and a `livegate` test — patterns are per-test by construction, and `--apply-live`
   runs everything regardless. The only exposure is a *hypothetical* future gate whose single pattern spans
   both tags: its livegate subset would run in CI rather than defer. Not a defect in this unit; parked
   correctly.
2. **A compile break under a mutant reports "GATE DID NOT EXECUTE", not RED.** Deferred, agreed — this is the
   honest call. None of L1.3's mutants rely on compile-break-as-catch: g13b/g13c are behavioural value swaps
   (`if false &&` / `if true ||`) that compile, and g13d is a source static scan that catches the injected
   `engine ==` branch textually. A reviewer who *intended* a compile break to count as a catch would author
   the mutant to change a value instead; surfacing it to a human is the right default.
3. **`--apply` (single) runs in `live` mode.** Deferred, agreed. My calibration used `--apply` and it still
   worked off the run path because classification (`-list`) precedes any Ollama call — the zero-match error
   fired before mode mattered. `--apply` is the targeted manual tool; the mechanical pass is
   `--apply-all`/`--apply-live`.
4. **The pass reverts every dirty non-gates file to HEAD.** Deferred, agreed, and independently confirmed:
   `changed` is `git diff --name-only | grep -v '^gates/'` — **tracked** modifications only. Untracked scratch
   files survive (verified: the tree's untracked files were untouched across three passes). The in-script
   "commit your work first" note is the right mitigation; narrowing the restore scope would risk the safety
   property it exists for. This matches the standing operator gotcha.

## The builder was right (plainly)

- **The runner fix is exactly the load-bearing one.** In the prior review I flagged item 1 (run under the tags
  the gate needs, in a box mode) as the priority over item 2 (distinguish never-ran from ran-and-green). The
  builder implemented both: classify-by-tag *and* a loud zero-tests runner error. Both halves verified above.
- **The classification design is sound and not gameable in the ways I worried about.** Deriving `gate_pkg`
  from the mutant path (not a hardcoded unit) is what makes `--apply-all` safe across units — a fixed target
  would run a non-matching pattern against the wrong package and read every mutant green. The builder called
  this out in-comment and it holds.
- The hand-back diagnosis itself, credited in `REVIEW-L1.3-livemutants-verified.md`, is confirmed end-to-end
  by the fix landing and the pass now going green mechanically.

## My own errors — named

- No new error this pass. The one that stood was recorded last pass
  (`REVIEW-L1.3-livemutants-verified.md`, "My own error, named"): I mis-signed the false-VACUOUS in the
  original hand-back as "the exact false-green the whole regime exists to prevent." It failed *safe* — it
  refused to certify rather than falsely certifying. Restating it here so the record is not split: the runner
  bug was that livegate mutants were stuck at a permanent false-VACUOUS and could **never** be certified, not
  that it certified something false. The fix addresses the real defect.

## Verdict

**L1.3 is ACCEPTED — DONE.** Baseline GREEN on genuine weights; g13b/g13c/g13d all RED under the mechanical
live pass; CI mode defers livegate visibly without false certification; the runner fails loud (exit 4) on a
gate that did not execute. All four builder HOLES resolved or deferred with reasons; the runner hand-back is
closed.

## Frontier

L1.3 was the open Ollama lane. With it accepted, the units that hold pre-registered gates but empty
`mutants/` — L0, L3, L4, SPINE — are **awaiting the builder** (their code is not yet built; their gates are
frozen and will not compile until it is). That is Phase D for the reviewer: nothing to gate, nothing to
accept, no mutant to write. I am not inventing work on them. The next reviewer act is acceptance of whichever
of those the builder builds next, or a hand-back if a gate needs it.
