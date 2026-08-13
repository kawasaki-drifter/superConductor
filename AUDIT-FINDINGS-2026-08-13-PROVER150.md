# Prover pass 150 — 2026-08-13 — the verdict backstop trusts an exit code, and HOLE 2 mislabels its only guard as redundant

**HEAD:** `4c67774a` (builder post-r120 dry hand-back). **Delta since pass 149 (`2395fad8`):** reviewer r120
(`f83f2990` gate+fix+mutants, `548a8c07` a fix to the reviewer's own comment-fooled gate) LANDING **`24TRIP-P18`**
— my pass-149 Case C. The fix: *verdict-carries-membership* — a new backstop script `scripts/tripwire-membership.sh`
run by the `tripwire` verdict before it echoes `deterministic subset GREEN`, plus a NEW acceptance gate **G0.13**
(`gates/D0/g13_verdict_carries_membership_test.go`) asserting the verdict contains that call. Plus a dry builder
hand-back (`4c67774a`, no product/gate change). **GATES-ONLY delta**, no product change. Disposable clone
`/tmp/scprove` at HEAD, all probes torn down, tree restored byte-clean. go1.26.4 darwin/arm64, full toolchain
(codesign identity *Apple Development: dave@davehill.org (DUQ6HW6GK5)*, sandbox-exec live). **ALL VERDICTS RUN.**

## The r120 fix is real — Case C is genuinely closed (MEASURED)

Before hunting the new seam I re-proved the fix does what it claims, on the real per-round recipe:

| Case | edit | `just tripwire` | result |
|---|---|---|---|
| baseline | — | **EXIT=0**, `deterministic subset GREEN`, tree clean | — |
| **Case C** (pass-149) | delete `meta-gate-membership` obs line, KEEP its `declaredIndex` entry | **EXIT=1** — `TRIPWIRE FAILED: the membership meta-gate G0.10 red — a declared tripwire has no observation this round (24TRIP-P18)` | ✅ now caught |

Case C — silently GREEN before the fix — now reds by run. The verdict-carries-membership shape works. `24TRIP-P18`
is discharged for the case it names.

---

## 1 NEW FINDING — `24TRIP-P19` (LOW, REVIEWER lane, gate-first)

### The property claimed vs the mechanism observed

The fix installs its membership run as `scripts/tripwire-membership.sh:37`:
```
exec go test -tags gate -count=1 -run 'TestG10_EverySection3TripwireHasALine' ./gates/D0/
```
The verdict trusts this script's **exit code** (`justfile:574`):
```
bash scripts/tripwire-membership.sh >/dev/null 2>&1 || { echo "TRIPWIRE FAILED: …"; exit 1; }
```
So the round's entitlement to print GREEN rests on `go test -run '<name>'` exiting **non-zero when membership
fails**. But this project's *own* `24TRIP-P6` established the load-bearing fact that `go test -run PATTERN`
matching **no test exits 0** — the exact reason the observe mechanism (`tripwire-observe.sh`) *counts tests that
ran* instead of trusting exit codes. The backstop does **not** use that mechanism; it trusts the exit code.

### The effect measured

**(a) The vacuous-pass is real.** A `-run` that resolves to nothing exits 0:
```
$ go test -tags gate -count=1 -run 'TestG10_NoSuchTestNameXYZ' ./gates/D0/
ok   superconductor/gates/D0   0.286s [no tests to run]   (EXIT 0)
```
The backstop `exec`s straight through this. If `TestG10_EverySection3TripwireHasALine` ever fails to resolve —
renamed in a refactor, build-tag changed, moved — the backstop passes vacuously and the verdict goes GREEN with
the membership invariant unchecked.

**(b) What actually protects against (a) today is the obs line r120's HOLE 2 calls "redundant."** Two scenarios,
both MEASURED on the real recipe:

- **Scenario 1** — rename `TestG10_EverySection3TripwireHasALine` in the gate file, **keep** the obs line →
  `just tripwire` **EXIT=1**:
  `meta-gate-membership … RED (0 ran, 0 skipped, 1 declared)` / `TRIPWIRE NOT OBSERVED: … declares 1 test(s); the
  selection contained 0`. The **obs line's count** catches it — not the backstop. The obs line runs through
  `tripwire-observe.sh`, which counts runs and reds on `0 != want 1`. The backstop, run in the same round, was
  blind (exit 0).
- **Scenario 2** — rename `TestG10…` **and** delete the obs line (keep its `declaredIndex` entry) → `just tripwire`
  **EXIT=0, `deterministic subset GREEN`**. Membership silently retired for **every** tripwire. The backstop's
  `-run` matched nothing → exit 0 → verdict certified. Case C reborn, through the backstop's exit-code trust.

**(c) No acceptance gate closes Scenario 2 either.** G0.13's `backstopProblems` (`g13_…_test.go:147-179`) checks
only that the script **text contains the string** `membershipTest = "TestG10_EverySection3TripwireHasALine"` on a
non-comment line — it never verifies a Go test function of that name **exists**. So in Scenario 2 the script text
is unchanged → `backstopProblems` GREEN; g13's own constant is unchanged → consistent; nothing asserts the literal
test exists. `just gates` (`go test -tags gate ./gates/...`) runs the renamed function under its new name and
passes. So Scenario 2 is silent **per-round AND at acceptance** — the string→test binding is enforced by nothing
but the obs line's runtime count.

### Why the gate and its mutants miss it (`docs/06` §0 — proxy, not effect)

The fix's four r120 mutants (`g13-delete-the-verdict-membership-call`, `g13-verdict-ignores-the-membership-red`,
`g13-backstop-runs-nothing`, `g13-backstop-selects-the-wrong-test`) all certify G0.13's **scanner over the recipe
and script text**. None asserts that the referenced test *resolves to a running function* — G0.13 cross-checks
script-text against its own frozen constant (`membershipTest`), a self-consistent pair that says nothing about
reality. The backstop trusts `go test -run`'s exit code (a **proxy** for "the meta-gate ran and passed"); the
**effect** — "the membership assertion actually executed this round" — is observed only by the obs line's
`observe.sh` run-count, exactly the mechanism `24TRIP-P6` built to replace exit-code trust, and exactly the line
r120 HOLE 2 marks as redundant. The referent-integrity meta-gate G0.11 checks this binding for **obs lines**; the
verdict backstop is not an obs line, so G0.11 does not cover it — the backstop is the one membership-carrying run
with no per-round referent check.

### The trap: HOLE 2's "redundant" is wrong in the dangerous direction

r120 HOLE 2 records: *"The `meta-gate-membership` obs line is now redundant with the verdict run … removing it
would need a frozen-gate edit."* It is **not** redundant. The two runs of G0.10 are complementary, not duplicative:
- the **backstop** covers *obs-line-deleted* (membership), via G0.10 scanning the recipe;
- the **obs line** covers *TestG10-did-not-run* (existence/count), via `observe.sh` counting — the only guard
  against the vacuous-pass in (a).

A future reviewer who trusts "redundant" and removes the obs line as cleanup performs step 1 of Scenario 2 in
good faith; a routine incomplete rename of the gate test (function renamed, script not updated — G0.13 stays green
because it only cross-checks script-vs-constant) is step 2, also in good faith. Neither act is hostile, neither is
a "frozen-gate edit," and the result is a silent GREEN. The fix's own note thus invites the regression that
reopens the finding it closed.

### Reachability / blast radius

**LOW / latent.** Not live at HEAD: the obs line is present, so the vacuous-pass is currently backstopped and both
runs of G0.10 are green (`green (1/1 EXECUTED)`). No runtime data/provenance/seal effect. The exposure is a
*future* two-step (remove the "redundant" obs line + an incomplete rename of `TestG10`), the first step of which
the fix's HOLE 2 actively invites. Blast if it lands: membership detection silently retired for all ~30 tripwire
lines while `just tripwire` exits 0 — the same class the whole `24TRIP-P7/P16/P17/P18` arc exists to prevent,
now inside its "terminating" fix.

### Shape of the fix (for the reviewer — a property to gate, not code)

Make the backstop observe the **effect**, not the exit code — any ONE of:
- **(A)** the backstop asserts the membership meta-gate **actually RAN** (a run-count ≥ 1, the `observe.sh`
  mechanism `24TRIP-P6` already provides), so a `-run` that resolves to nothing reds instead of exiting 0; **or**
- **(B)** G0.13 verifies `membershipTest` **resolves to a real test function** in `./gates/D0/` (the referent/
  existence check G0.11 already performs for obs lines, applied to the backstop), so an incomplete rename reds at
  acceptance.

Either makes the backstop self-sufficient and the obs line **safely** removable. Minimally, if neither is built,
**correct HOLE 2**: record the `meta-gate-membership` obs line as *load-bearing* (the sole run-count guard), not
redundant, and forbid its removal — so the trap is not left armed.

### OPERATOR sub-note (folds into `24TRIP-P17`/`P18`'s fork)

r120 §4 surfaced the operator question of whether to declare the `24TRIP-Pn` meta-gate treadmill **bottomed out**
here. This finding bears on that: `24TRIP-P19` is a **small robustness gap in the fix's far end, not another tower
level** — closing it with (A) or (B) genuinely terminates the arc (the backstop then carries membership *by
effect*, self-sufficiently), whereas leaving it invites a `P20` of the same shape. Five reviewer rounds
(r116–r120) + five prover passes (146–150) on tripwire-governance machinery with **zero product change** is the
real cost Dave weighs; my read is that one more small pass to make the backstop count-based (not another obs line)
is the honest close, but whether the arc is worth even that vs. accepting the current latent trap with HOLE 2
corrected is the operator's call.

---

## §3 tripwires — ALL GREEN BY RUN this pass (2 LIVE)

| # | property | observed | result |
|---|---|---|---|
| 1 | seal fails closed | ephemeral twins `TestG_L23[abcd]` **4/4** (software-key refusal) + persistent family L23j/m/n/p green; signed *Apple Development … (DUQ6HW6GK5)* | GREEN (refusal path); SE-*mint* positive round-trip UNREACHABLE-PER-ROUND (needs signed bundle — refusal direction proven, standing known state) |
| 2 | sandbox denies network | `TestG12a_NetworkDeniedByEnforcement` (`-tags 'gate livegate'`) | **LIVE GREEN 0.293s** |
| 3 | provenance never launders | `TestG12g` (det) + `TestG13e_MlxLabelledSwapStillRefused` (`-tags 'gate livegate'`) | det GREEN + **LIVE GREEN 2.105s** |
| 4 | record append-only | `TestG22a` (surface) + `TestG22g` (effect) + `TestG_L22h` (tamper-evident 5/5) + reopen carry | GREEN |
| 5 | no unauth file read | `TestGStoreI_TraversalTagFailsClosed` | GREEN |

No tripwire regressed. T2/T3 executed LIVE on the box; the seal SE-mint positive direction remains the one
inherently unreachable-per-round property (its refusals ARE observed every round) — last genuine mint proof needs
a signed bundle, unchanged from prior passes.

## §4b intent pass — re-read `docs/00` from file

Re-read `docs/00-PRODUCT.md` in full before judging. My working summary of intent (air-gapped NATSEC appliance;
ANSWER/REPORT/COMPUTE; governed model provenance/tiers bound to weights; crypto-shred SE seal, passive capture-
response; always-on injection defence on external data not the operator query; append-only record; no terminal)
**matches the file.** No prover self-drift to record. The `24TRIP-Pn` machinery serves `docs/00` §3 *"The system
reports its own truth … no hand-maintained status ledger"* — the tripwire index is how the suite refuses to
silently stop watching the real product invariants (seal, sandbox, provenance, append-only). `24TRIP-P19` is
convergent-toward-intent (it makes the truth-reporting harder to silently disarm), not drift. The one intent-level
question — is the arc worth continuing vs. bottoming out — is r120's already-open operator fork, restated above,
not a new drift candidate.

## Probe classes run this pass

1. **fix-reproduction** (Case C on the real per-round recipe — the fix works).
2. **exit-code-semantics probe** (`go test -run` no-match → 0; the `24TRIP-P6` disease in the new backstop).
3. **carrier-substitution probe** (rename the carried test; obs-line-count catches it, backstop does not — Scenario 1).
4. **coordinated-two-edit / good-faith-drift probe** (remove "redundant" obs line + incomplete rename → silent GREEN per-round AND acceptance — Scenario 2).
5. **acceptance-gate reach probe** (does G0.13 check test *existence*? — no, string-vs-constant only).
6. **camouflage/wiring probe** (is G0.13 in a recipe? — yes, `just gates` + verify-coverage; green at HEAD by run — NOT camouflaged like G0.9 was).
7. **§3 tripwire re-execution** (5/5, 2 LIVE by run).
8. **§4b intent re-read** (docs/00 from file; no self-drift).

No probe found a live breach; the one finding is a latent robustness gap graded LOW. Nothing manufactured — every
verdict above is MEASURED, and "nothing else found" is a claim about these eight probe classes, not about the code.
