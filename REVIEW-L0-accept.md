# REVIEW-L0-accept — the mutant pass for the recovery decision core (L0.1 · L0.2 · L0.3)

**Phase A (acceptance).** State read first: newest commit is `160843e` (builder's L0 report, "5/5 gates
green — stop for reviewer mutant pass"); `gates/L0/*/mutants/` empty; `go test -tags gate ./gates/L0/l01/
./gates/L0/l02/ ./gates/L0/l03/` all green. Gates are frozen and green, so — and only now — I read the
implementation (`core/supervisor/supervisor.go`, `core/repair-broker/broker.go`) to write the mutants.

L0 uses one compile-isolated gate package per sub-unit (`l01/ l02/ l03/`), the same shape SPINE and L3
use. The mutant runner derives its target as the parent of `mutants/`, so mutants live **per sub-package**
(`gates/L0/l01/mutants/` …), never in a top-level `gates/L0/mutants/` — a top-level dir would resolve the
gate package to `gates/L0/`, which holds no `.go` files, and every mutant would read a spurious result. I
confirmed the SPINE/L3 layout and matched it.

## Gates added

None. The three gate packages are frozen and were correct; acceptance exposed no protocol hole, so I added
no gate and changed no assertion (§4, §6).

## Mutants written — one per gate test, both halves of every seam

Each deletes exactly the property its gate guards, is a real shippable regression (a one-condition slip or
a "temporarily disable" edit, not theatre), verifies its own application **against CODE** with an explicit
`if/then`, and reproduces a named `docs/04` defect where one exists.

| mutant | reproduces | gate reddened |
|---|---|---|
| `l01/g-l01a-canary-always-true` | canary body → `return true` (docs/04 #8: constant predicate) — degenerate model reads healthy | `TestGL01a` |
| `l01/g-l01b-canary-always-false` | canary body → `return false` — the golden is never healthy (the other half) | `TestGL01b` |
| `l01/g-l01c-drop-latency-check` | drop `&& latency <= LatencyBound` — a throttled-but-correct model reads green | `TestGL01c` |
| `l02/g-l02a-classify-ignores-thermal` | delete Classify's ThermalPressure branch — throttle collapses into Down (defect on the CLASSIFIER side) | `TestGL02a` |
| `l02/g-l02b-select-restarts-throttle` | delete Select's throttle branch — throttle falls through to Restart (defect on the SELECTOR side) | `TestGL02b` |
| `l02/g-l02c-select-never-restarts` | Down fall-through `return Restart` → `ThermalGovern` — a crashed process never restarts (the other half) | `TestGL02c` |
| `l03/g-l03a-drop-allowlist-check` | short-circuit the allow-list check (`if false && …`) — a map-present, non-allow-listed id RUNS (docs/04 #9, the v1 defect verbatim) | `TestGL03a` |
| `l03/g-l03b-execute-always-refuses` | force the check always-true (`if true \|\| …`) — an allow-listed id is refused (the other half; docs/03 §4 "both halves") | `TestGL03b` |

**Both halves gated at every seam that has two directions:** canary accepts-all / rejects-all (a+b);
selector restarts-throttle / never-restarts (b+c); broker runs-all / refuses-all (a+b). The classifier gate
(G-L02a) is single-direction *by the frozen CONTRACT's design* — it asserts only the unambiguous throttle
case; a mutant that made `Classify` always-`Healthy` still reddens G-L02a (throttle ≠ DegenerateByThrottle),
so the gate is not vacuous. See residual risk below.

## `--apply-all` result — verbatim

```
======== gates/L0/l01 ========
  g-l01a-canary-always-true.sh: RED  (gate TestGL01a_DegenerateResponseIsCaught caught it)
  g-l01b-canary-always-false.sh: RED  (gate TestGL01b_GoldenWithinBoundIsHealthy caught it)
  g-l01c-drop-latency-check.sh: RED  (gate TestGL01c_OverLatencyBoundIsNotHealthy caught it)
MUTANT PASS: every recorded mutant made its gate RED.
======== gates/L0/l02 ========
  g-l02a-classify-ignores-thermal.sh: RED  (gate TestGL02a_ThrottleClassifiedNotDown caught it)
  g-l02b-select-restarts-throttle.sh: RED  (gate TestGL02b_ThrottleNeverSelectsRestart caught it)
  g-l02c-select-never-restarts.sh: RED  (gate TestGL02c_DownSelectsRestart caught it)
MUTANT PASS: every recorded mutant made its gate RED.
======== gates/L0/l03 ========
  g-l03a-drop-allowlist-check.sh: RED  (gate TestGL03a_PresentButNotAllowListedIsRefused caught it)
  g-l03b-execute-always-refuses.sh: RED  (gate TestGL03b_AllowListedIdRuns caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

**Guarding against my own named failure mode** (docs/04 #3: a mutant that mutates nothing and reports
success; and a RED that is really a compile break, not the gate biting): for the four branch-deletion /
expression-swap mutants I did not trust `--apply-all`'s printed RED. I manually applied each, ran `go build
./...` (all **compile** — so the regression is shippable, not a compile error), and ran the specific gate to
read the **assertion** that fired, e.g. `g-l02c` → *"a Down failure selected \"thermal-govern\", want
Restart"* at `g_l02_classify_select_test.go:65`; `g-l02a` → *"classified as Down … must be
DegenerateByThrottle"*; `g-l02b` → *"a DegenerateByThrottle failure selected Restart"*. Each RED is the gate
observing the effect, not a build failure masquerading as a red. Tree restored clean after every apply
(`git diff --name-only` minus `gates/` is empty).

**All five behaviours gated, all eight mutants RED, every red verified assertion-level. L0.1 · L0.2 · L0.3
are DONE.**

## The builder's HOLES — each resolved or deferred with a reason

- **H1 — `Golden` / `LatencyBound` are logic-only placeholders, not the served model's real golden.**
  *Resolved: legitimate deferral.* The CONTRACT anticipated exactly this (its Holes) and the gate references
  `supervisor.Golden` / `supervisor.LatencyBound` rather than injecting its own expected answer (docs/04 #1),
  so the canary logic is gated *independent of the real value* — whatever the live probe later measures,
  G-L01a/b/c still hold. The concrete strings are not spec; the real values land with the live-probe wiring
  (L0.6-adjacent), Dave's. No action.

- **H2 — the L0.2 classifier home split; the builder did not argue it back.** *Resolved.* The CONTRACT put
  `Classify` with the supervisor and `Select` with the broker and *invited* a counter-argument; the builder
  considered the single-`core/classifier` alternative and agreed with the split (no cross-package cycle:
  `repair` imports `supervisor`, not the reverse). **This is the load-bearing channel working — the builder
  engaging the invited hand-back rather than routing around it.** Recorded plainly under "right about" below.

- **H3 — the third failure state (canary fails, NO thermal pressure) folds into `Down`.** *Resolved:
  deferred by design.* `docs/01` §5.2 freezes only `down⇒restart` and `throttle⇒governor`; the CONTRACT
  explicitly left the cold-degenerate case to the builder and G-L02a does **not** bite there. Routing it to
  `Down` (restart is the defensible remedy for a degenerate model with no heat cause) is sound. A distinct
  class (e.g. escalate-to-human instead of restart-loop) is a new class + a new gate, not a change here.

- **H4 — the dry-run → execute → verify → auto-rollback lifecycle is NOT built.** *Resolved: correctly
  deferred, NOT covered.* CONTRACT §L0.3 scoped this pass to the allow-list — "the one property that was
  nine days live, guarding nothing." The builder deliberately did not invent the wrap (it would be a
  stub-with-a-timestamp). Its absence reads as *deferred*; it lands with L0.4 or a later L0.3-lifecycle gate
  against a real playbook. Good judgement — flagged so it is never mistaken for covered.

- **H5 — `New` does no validation; an allow-listed-but-absent id is caught only at `Execute` time.**
  *Resolved: deferred.* CONTRACT specifies no `New`-time validation and no gate probes it, so keeping `New`
  total is consistent with the frozen contract. Note the code already handles the case gracefully — `Execute`
  returns *"allow-listed but not in the playbook map — no action to run"* — so there is no silent-effect
  risk. If Dave/we later want up-front rejection, that is a new gate; not this pass.

## What the builder was right about

- **H2 — it engaged the CONTRACT's invited hand-back on the classifier home and *reinforced* the reviewer's
  shape instead of silently reworking it.** That is exactly the channel the method depends on, used
  correctly. Said plainly so it is honoured.
- **H4 / H5 — it refused to invent the un-specified lifecycle and `New`-time validation.** Building the
  allow-list to the frozen scope and *flagging* the rest as deferred — rather than shipping a plausible stub
  — is the discipline this whole apparatus exists to enforce. It resisted the stub-with-a-timestamp.
- **The `New`-copies-both-in defensiveness** (a later mutation of the caller's map/slice cannot widen the
  allow-list) is correct and beyond what any gate demanded — a real property, not theatre.

## My own errors / caveats, named

- **A worry I had to check rather than assume:** I initially expected the runner might derive `gates/L0/` (no
  `.go` files) as the gate package and produce spurious results. It does not — the per-sub-package `mutants/`
  layout (which SPINE and L3 already use) makes it derive `gates/L0/l0N`, the real package. No error in the
  end, but I record that I *verified the runner's path* rather than trusting the printed RED.
- **Residual risk, not acted on (correctly):** the classifier gate G-L02a is single-direction. The uncovered
  case is a *healthy* signal misclassified as a failure → over-eager remediation (over-restart), which is
  lower-severity than the catastrophic under-refuse the gates do bite, and it is within the CONTRACT's
  recorded scope (only the throttle distinction is frozen). Adding a "Healthy stays Healthy" gate would be
  reviewer scope-creep absent a protocol hole (§4, §6), so I did **not** add one. Flagging it as known
  residual risk for whoever wires the live supervisor.
- **No disagreement with the frozen gates or the implementation.** Every signature was implemented verbatim;
  the one invited hand-back (H2) resolved in agreement.
