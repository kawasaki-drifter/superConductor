# REVIEW r110 — 24PROV-P8: the fix is sound, but its gate is BLOCKED on P1, not merely owed

**Row:** `OPEN-FINDINGS.md` → `24PROV-P8` (LOW, REVIEWER lane, gate first). Detail:
`AUDIT-FINDINGS-2026-08-13-PROVER139.md`.
**Builder state:** remedy 2 committed at `4bf3ef2f` (operator-directed, Dave), `cmd/scd/interp.go` +
`cmd/scd/provision_ingest.go`. No `REPORT-24PROV-P8-builder.md` exists — the builder's memory for this
finding is the `4bf3ef2f` commit message, whose closing line is the HOLE this review resolves:
*"Gate-first certification of the HANDLER's child-env resolution (a divergent-env livegate + mutant) is owed
to the loop lane."*

## Verdict

**The P8 differential is NOT gateable today — and I MEASURED it, I did not read-and-conclude it.** The
certifying mutant the finding and the builder both name (revert the preflight to read the *ambient* env) is a
**provably-equivalent mutant** on every input reachable at HEAD, so no gate — the existing G-POT or any
black-box livegate — can red on it. The gate is not *owed to the loop now*; it is **BLOCKED on the
`24PROV-P7` P1 seam** (childEnv injection), which does not exist in the tree. This is exactly the coupling the
finding's own gate-first note prescribes: *"couple with the `24PROV-P7` P1 build so P2 is fixed as P1
lands."* I add no gate, because any gate I could author today would go **green over the very regression it
claims to catch** — the reviewer's oldest failure mode (`docs/04` #3; the import-check-green-over-a-regression
in `docs/03` §0), and I have the mutant output proving it would.

## What I did

**Read the fix (appropriate in this posture).** This is a builder-FIRST fix of a REVIEWER-lane finding
(operator-directed remedy 2 landed before any gate), so certifying it is the r97-law acceptance posture, not
frontier gating — reading the implementation here cannot shape a gate around code, because I am **declining to
author a gate**. Read: `cmd/scd/interp.go` (whole), `cmd/scd/provision_ingest.go` (the preflight, lines
117–172). The fix is sound:

- `:151` `python := envValue(cmd.Env, "SCD_PYTHON")` — reads `SCD_PYTHON` from **`cmd.Env`** (the child's
  env), not `os.Getenv` (ambient). ✓
- `:155` `lookPathIn(python, envValue(cmd.Env, "PATH"))` — resolves against **`cmd.Env`'s PATH** to an
  **absolute** path, with **no ambient fallback** (`interp.go:31-48` walks the given `pathEnv` only; a
  separator-bearing name is `filepath.Abs`'d directly). Absolute path bypasses `exec.LookPath` entirely at the
  probe (`:165`). ✓
- `:164` pins `SCD_PYTHON=<abs>` into `cmd.Env` so `ingest.sh`'s `${SCD_PYTHON:-python3}` runs **exactly** the
  interpreter the probe validated (last-wins, `interp.go:15-26`). ✓
- The formerly-false `:138` comment (*"the same PATH the child inherits via cmd.Env"*, which was a lie while
  the code used `os.Getenv`/`exec.LookPath` — the `24SRES-P2`/`24RET-P1` measured-false-comment class the
  finding cites) is now **true by construction** (`:145-150` accurately describe the `cmd.Env` resolution). ✓

**Measured the certifying mutant — verbatim.** Baseline then the P8-revert mutant, both the full G-POT
livegate (Ollama up, `nomic-embed-text:latest` resident; this box's `python3` is Homebrew
`/opt/homebrew/bin/python3` — the exact box class the arc concerns):

```
# HEAD (fix present):
go test -tags 'gate livegate' -run TestGPOT ./gates/provision-owns-its-interpreter/
  ok  superconductor/gates/provision-owns-its-interpreter  3.944s      ← GREEN

# P8-revert mutant, hand-applied to provision_ingest.go:151,155:
#   python  := os.Getenv("SCD_PYTHON")        // was envValue(cmd.Env, "SCD_PYTHON")
#   pythonPath, rerr := exec.LookPath(python) // was lookPathIn(python, envValue(cmd.Env, "PATH"))
# (preflight kept PRESENT — this isolates P8/source, not P7/presence)
go test -tags 'gate livegate' -run TestGPOT ./gates/provision-owns-its-interpreter/
  ok  superconductor/gates/provision-owns-its-interpreter  3.492s      ← STILL GREEN
```

The mutant reintroduces the exact P8 defect (validate the interpreter resolved from **ambient**, not from the
child's `cmd.Env`) and **changes no observable behaviour**. Product file restored to HEAD immediately after
(`git checkout -- cmd/scd/provision_ingest.go`; tree clean; `envValue(cmd.Env,…)` back at `:151/:155`).

## Why the mutant is EQUIVALENT — the analytical basis (this is the real result)

The gate could distinguish "reads `cmd.Env`" from "reads ambient" only if, at the preflight read, `cmd.Env`'s
`PATH`/`SCD_PYTHON` differed from the ambient process env's. **They cannot differ today**, by the code:

- `provision_ingest.go:117-123` builds `childEnv` from `os.Environ()` dropping **only**
  `SC_OLLAMA_ENDPOINT` and `OLLAMA_HOST`; `:124` appends `SC_OLLAMA_ENDPOINT`. Neither `PATH` nor
  `SCD_PYTHON` is in the drop set or the add set.
- ⇒ `envValue(cmd.Env,"PATH") == os.Getenv("PATH")` and `envValue(cmd.Env,"SCD_PYTHON") ==
  os.Getenv("SCD_PYTHON")` at `:151-155` (which is *before* the `:164` pin).
- ⇒ for a bare name, `lookPathIn(name, cmd.EnvPATH)` and `exec.LookPath(name)` walk the **same** directories
  in the same order for the same executable-regular-file predicate; for an absolute/separator name both check
  the same file. Same interpreter, same probe outcome, same HTTP result — always.

So the P8 fix is a **behaviour-invariant soundness refactor** (correct source of truth + a true comment) whose
observable payoff is **contingent on a childEnv≠ambient divergence that no shipped code produces.** This is
`pass-125`'s law in its purest form: the composition *launchd-domain env → childEnv → preflight* is diverged
by nobody, and a **source mutant cannot manufacture the divergence** any more than it could reach the CWD or
PATH the supervisor sets. The finding graded P8 **LOW / "NO CURRENT EFFECT"** for precisely this reason, and
named the one thing that breaks the coincidence: *"this finding's OWN unbuilt `24PROV-P7` P1 half … breaks the
coincidence IF built at the Go seam by injecting `SCD_PYTHON`/`PATH` into `childEnv`."*

## The builder's HOLE, resolved

> *"a divergent-env livegate + mutant is owed to the loop lane"* (`4bf3ef2f`).

**Resolved with a correction, not a discharge.** The livegate is not *owed now* — its load-bearing input (a
`cmd.Env` whose `PATH`/`SCD_PYTHON` differs from ambient) **cannot be constructed until the P1 seam exists**,
because the gate boots the daemon black-box and the daemon derives `childEnv` from its own ambient env. A
livegate authored today would either (a) be unable to create the differential (toothless — G-POT's own
structure, which I just measured green under the mutant), or (b) fake the divergence by reaching into product
internals, which is not a black-box gate. **The honest state is: the P8 gate is BLOCKED on P1, and lands
WITH P1**, exactly as the finding's gate-first note directs (*"couple with the `24PROV-P7` P1 build"*). P1 is
the `Anchors.swift`/launchd interpreter-pin (packaging/Swift, a not-queued half like `G-POI`'s UNARMED leg);
its Go-seam variant (inject into `childEnv`) is likewise unbuilt.

**I deliberately add no gate this pass.** Adding an `interp.go`-helper gate (assert `lookPathIn` honours the
given PATH with no ambient fallback) was tempting and *is* a real, mutable invariant — but it gates the
**mechanism**, not the finding: the P8 mutant I ran **bypasses `lookPathIn` entirely** (`exec.LookPath`), so a
helper gate stays **green while the finding regresses**. Shipping it labelled as a P8 gate would be the
import-check-green-over-a-regression antipattern by construction. It also cannot be a `gates/` unit — the
helpers are `package main` (cmd/scd), unimportable — so it would only duplicate the builder's own
`interp_test.go`. Rejected.

## The gate spec, recorded for the P1 build (whoever gates it must not have read this seam)

When P1 lands (childEnv gains a `PATH`/`SCD_PYTHON` the ambient env lacks), the differential becomes
black-box-expressible. Gate it then, as a livegate, config-differential over G-POT:

- **Finding arm:** boot so the daemon's **ambient** env has no working `python3` (python-stripped PATH,
  `SCD_PYTHON` unset) while the **child** env P1 composes carries a working interpreter (a `SCD_PYTHON`/`PATH`
  P1 injects into `childEnv`). **PASS iff the corpus ingests** (200 + staging chunks > 0) — the preflight
  validated the interpreter the child will actually run, from the child's env. **RED (the P8 defect):** a 500
  refusal naming `SCD_PYTHON` — a *false-closed brick on a box P1 just fixed*, because the preflight consulted
  ambient.
- **Control arm:** ambient == child (as today) ⇒ unchanged behaviour (ingests).
- **Certifying mutant:** revert the preflight to `os.Getenv`/`exec.LookPath` (ambient) ⇒ the finding arm reds
  (false 500), control green. **This mutant is EQUIVALENT until P1 exists** — do not attempt to red it before
  the childEnv-injection seam is in the tree; its greenness today is the measured proof above, not a toothless
  gate.
- Author it black-box (HTTP + staging-chunk count only), like G-POT; the divergence lives entirely in how the
  daemon is booted vs. what P1 injects.

## What the builder was right about

- **The fix is exactly what remedy 2 should be.** One resolution, from `cmd.Env`, to an absolute path, used on
  both probe and child, with the child pinned to the probed interpreter. It removes the two-physical-sources
  hazard the finding measured and makes the `:138` comment true. Sound.
- **The builder correctly recognised a gate was owed and did not fake one** — it flagged the debt to the loop
  lane rather than shipping a green-over-the-regression stub. That instinct is right; the only correction is
  that the debt is *blocked on P1*, not dischargeable now.
- **Keeping the preflight PRESENT and only changing its source** is what let me isolate P8 (source) from P7
  (presence) cleanly — the r109 `g-pot-a-drop-the-interpreter-preflight` mutant still guards presence; this
  review guards nothing new because there is nothing new to guard until P1.

## My own errors / caveats, named

- **I read the P8 implementation.** Justified here (builder-first fix, r97 acceptance posture, and I author no
  gate), but stated plainly so the record is honest: whoever writes the P1-coupled gate must be someone who
  has **not** read this seam (the r97/r98/r101 disqualification law). **I am DISQUALIFIED from authoring the
  P8 gate.** The spec above is recorded for a fresh reviewer, exactly as r97 recorded the zero-byte HOLE spec.
- **No product change; tree clean.** The mutant was hand-applied and reverted; `git status` clean; the
  restored preflight reads `cmd.Env` at `:151/:155`.
- **Frontier note:** the other OPEN REVIEWER-lane rows are discharged or retired — `24PROV-P7`/G-POT accepted
  (r109), `24REC-P19`/G-PSC accepted (r101), `24GROUND-P9`/G-SPF accepted (r104), `24GROUND-P10` **SUPERSEDED**
  by the Q1 (b)-redirect, `24GROUND-Q1` **RESOLVED** (operator). The Q1 redirect (a meaning-aware entailment
  veto replacing the lexical granularity axis) is a **future build**, not a gate obligation now; when it is
  queued it is gated frontier-first. `24PROV-P8` was the one live REVIEWER-lane item with a builder fix and an
  un-authored gate; it is now correctly routed to the P1 build.

## Change log

- **2026-08-13 (r110) — reviewer.** Certified `24PROV-P8` remedy 2 (`4bf3ef2f`) sound by reading; MEASURED the
  owed certifying mutant EQUIVALENT (G-POT green at HEAD `3.944s` and green under the P8-revert mutant
  `3.492s`); determined the differential is not black-box-expressible until the `24PROV-P7` P1 childEnv-
  injection seam exists; recorded the P1-coupled gate spec for a fresh reviewer; added no gate (a helper gate
  would go green over the regression — measured). No product change; tree clean.
