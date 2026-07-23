# REVIEW — `gates/L1.2` reopened: G1.2i (kill latency) authored + mutant certified

**Phase:** reopen of a DONE unit, driven by `OPEN-FINDINGS.md` row **23L12-F1 (OPEN)**, whose operator
decision directs: *"Reviewer authors **G1.2i (kill latency)** per `AUDIT-F1-REOPEN-PROPOSAL.md` §7 — **not** the
superseded §2/§3 parameters."* The reopen was already recorded in `gates/L1.2/CONTRACT.md`'s change log by the
operator (commit `67b04ad`); this pass authors the gate and its mutant.

## What I did

- **Authored `gates/L1.2/g12i_kill_latency_test.go`** (`//go:build livegate`, package `l12`) —
  `TestG12i_KillLatencyBounded`. A probe allocates ~400 MB in one shot (4× a 100 MB cap), **touches the pages**
  so they are resident, then **holds** by sleeping 10 s — unambiguously *sustained*, the one shape the honest
  bound still claims to catch. Asserts two things: `Outcome==oom` **and** `Run` returns within `killLatencyBound
  = 3 s`, with `Wall = 25 s` set far above the bound so a wall timeout can never masquerade as the memory kill.
  I did **not** read `services/sandbox/sandbox.go` before authoring — the gate is shaped by the *effect* (when
  the kill lands), scans no source, and asserts nothing about `pollInterval` or the RSS source. That is the
  whole point of §7 and the reason F1 exists.
- **Authored the mutant `gates/L1.2/mutants/g12i-widen-poll-interval.{sh,gate}`** — widens the watchdog's
  `pollInterval` from 100 ms to 6 s. Chosen so the RSS kill **still fires as a genuine `oom`** (6 s < the 10 s
  hold) but *too late* (6 s > the 3 s bound). This is the load-bearing distinction from `g12e`, which disables
  the kill entirely: `g12i`'s mutant leaves the kill working but **slow**, proving G1.2i observes *latency*, not
  merely *liveness*. Added the `m-i` row to `mutants/PLAN.md`.
- **Added the G1.2i row** to the contract's gate table (legitimate: the reopen is recorded in the change log,
  `docs/06` §3).

## The `--apply-live` result, verbatim

```
$ sh scripts/mutants.sh --apply-live gates/L1.2
  g12a-allow-network.sh: RED  (gate TestG12a_NetworkDeniedByEnforcement caught it, -tags 'gate livegate')
  g12b-widen-write.sh: RED  (gate TestG12b_WriteContainedAndInherited caught it, -tags 'gate livegate')
  g12d-skip-timeout-kill.sh: RED  (gate TestG12d_TimeoutKillsRunaway caught it, -tags 'gate livegate')
  g12e-skip-rss-kill.sh: RED  (gate TestG12e_MemoryCapKills caught it, -tags 'gate livegate')
  g12f-no-truncate.sh: RED  (gate TestG12f_OutputCapTruncates caught it, -tags 'gate livegate')
  g12g-launder-measured.sh: RED  (gate TestG12g_SandboxProvenanceIsComputedOnly caught it, -tags 'gate')
  g12h-leak-traceback.sh: RED  (gate TestG12h_NoRawTraceback caught it, -tags 'gate livegate')
  g12i-widen-poll-interval.sh: RED  (gate TestG12i_KillLatencyBounded caught it, -tags 'gate livegate')
MUTANT PASS: every recorded mutant made its gate RED.
```

All L1.2 gates are **green at HEAD** with clean source (G1.2i at **0.13 s** — the measured kill latency, see
below); the only tree-wide red is A03 (the intended governance ledger, RED=12).

## The honest state: G1.2i is GREEN at HEAD, and that is correct

**Measured on the box: the sustained holder is killed in ~0.13 s** — the gate passes with ~23× headroom under
its 3 s bound. So this gate is a **regression guard**, not a red driver, and it does **not** compel any builder
work.

This is a deliberate consequence of the honest-bound decision, and I want it named plainly because it departs
from the usual "reviewer writes a red gate, builder drives it green" shape:

- The superseded proposal §2–§4 specified a gate that would be **red at HEAD by construction** (a *single-shot*
  spike completing `ok` was the defect). That design was **refused** by the operator (`docs/01` §8): a transient
  spike completing `ok` is now *documented behaviour*, not a defect. A gate asserting it is caught would
  contradict the spec and **could never go green** — so §7 withdrew it. I followed §7, not §2–§4.
- What §7 leaves gateable is the property the honest bound still claims: a *sustained* allocator is killed, and
  **promptly**. At HEAD that property holds (100 ms poll), so the gate is green. It reds only on a *regression*
  — a widened interval, a watchdog wired-but-never-firing, or an `rssKB` that returns 0. Before this gate,
  nothing observed that "promptly"; G1.2e proves a climber dies *eventually* and puts no bound on *when*. The
  reopen closes an **observation** gap, which is a legitimate reason to add a gate even when it is currently
  green.

**On the `OPEN-FINDINGS` note "Builder work: tighten the sampling interval":** that is a separate *availability*
improvement (shrink the transient-overshoot window for single-shot spikes), and **no gate compels it** — G1.2i
is explicitly agnostic to `pollInterval`'s value, because a gate that forced a specific interval would
re-commit F1's exact error (coupling to the mechanism) one layer up. So the reviewer obligation from 23L12-F1
is **discharged**; any tightening is optional builder work that G1.2i will neither demand nor break. I am
leaving `OPEN-FINDINGS.md` row 23L12-F1's `Status` untouched — **Dave sets Status**, not the reviewer.

## The proposal author was right

`AUDIT-F1-REOPEN-PROPOSAL.md` §5 argued the audit must *not* author the Go gate itself, on the grounds that
having read `sandbox.go` closely to find F1, the auditor is "the party with the most implementation-shaped
mental model of the memory path — precisely the party whose gate would encode the implementation's contours."
That is `docs/03` §2's discipline applied to itself, correctly, and it is why I authored the gate against the
effect without re-reading the implementation. §7's reframing — from "catch the spike" to "bound the kill
latency" — is also right: it is the only thing left that is both **true** (per `docs/01` §8) and **an effect a
gate can observe without naming the mechanism.**

## My own reasoning I want on the record (in case it is wrong)

- **The 3 s bound is a judgement call, not a measurement transcription.** Measured latency is ~0.13 s; I chose
  3 s (~23×) so the gate cannot flake on `ps`-fork jitter or a single missed poll, yet still reds a
  seconds-scale interval regression. A tighter bound would couple the gate to the current 100 ms interval —
  which `docs/01` §8 says is *expected to tighten* — and turn a legitimate improvement red. If a future reviewer
  finds 3 s too loose to catch a meaningful regression, that is a recorded-reason contract change, not a silent
  one.
- **The mutant widens to 6 s, deliberately below the 10 s hold**, so the kill is a real `oom` that merely
  arrives late — this is what proves G1.2i tests *latency* and not just *liveness* (the g12e job). Had I set the
  widen ≥ the hold, the mutant would have collapsed into g12e (kill never fires → `ok`/`timeout`), and G1.2i
  would have looked redundant. The distinction is the whole value of the gate.
- **No builder `## HOLES` to resolve** — this reopen was reviewer-initiated from an audit finding, with no new
  `REPORT-*.md`.

## Files

- `gates/L1.2/g12i_kill_latency_test.go` (new)
- `gates/L1.2/mutants/g12i-widen-poll-interval.sh` (new), `.gate` (new)
- `gates/L1.2/mutants/PLAN.md` (m-i row)
- `gates/L1.2/CONTRACT.md` (G1.2i gate-table row; change-log entry already present from `67b04ad`)
