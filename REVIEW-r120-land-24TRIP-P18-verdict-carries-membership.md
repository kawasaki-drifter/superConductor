# REVIEW r120 — land `24TRIP-P18`: the verdict carries membership (new gate G0.13)

**Phase:** an `OPEN`, REVIEWER-lane, gate-first row (`24TRIP-P18`, prover pass 149) — treated as a frontier
unit per PROMPT-REVIEW §1. Gate authored first (RED at HEAD), then the fix landed, then the mutant pass.

**HEAD before:** `eeb782b4` (builder post-r119 dry hand-back). **This pass:** `f83f2990` (gate + fix +
mutants + CONTRACT/GATES) then `548a8c07` (a fix to my own gate the mutant pass exposed).

---

## 1. What I did — gate, fix, mutants, and the `--apply` result verbatim

**The finding.** r119 put the membership meta-gate **G0.10** (`TestG10_EverySection3TripwireHasALine`) on the
per-round wire as its own `meta-gate-membership` obs line, and claimed a fixed point: *"removing any of the
three new lines is caught by the run that still happens."* The prover measured that FALSE for one of the
three (Case C): G0.10 runs per round **only** via `meta-gate-membership`, and nothing else in the recipe
invokes it. Delete that one obs line while keeping its `declaredIndex` entry (an *asymmetric* deletion) and
G0.10 never runs — the membership invariant is unchecked, `just tripwire` still exits 0 and prints
`deterministic subset GREEN`, and the disappearance is silent. A set-membership checker cannot assert its own
presence in the set that runs it. r119's certifying mutants missed it because each hand-ran G0.10 *directly*
(`go test -run TestG10 …`), measuring "does G0.10 when run notice the deletion", never "does the per-round
recipe still run G0.10 after it."

**The gate (authored FIRST, RED at HEAD).** `gates/D0/g13_verdict_carries_membership_test.go`,
`TestG13_VerdictCarriesMembership` — a NEW gate. It asserts a structural property of the round's **verdict**:
the terminal step that emits `deterministic subset GREEN` must first run the membership meta-gate and refuse
GREEN if it reds. Two mechanisms, each with its own controls:
- `verdictProblems(recipe)` — the `tripwire` verdict must contain an **unconditional** call to the membership
  backstop, at base indentation, coupled to `exit 1`, **before** the GREEN echo. Half-one runs seven
  synthesized verdicts through the scanner (the legit shape accepted; six defect shapes — absent, commented,
  no-`exit 1`, `if false`-neutered on one line, nested/indented, after-GREEN — each rejected), so the scanner
  is neither vacuous nor over-eager.
- `backstopProblems(root)` — `scripts/tripwire-membership.sh` must actually run
  `go test … TestG10_EverySection3TripwireHasALine … ./gates/D0/`.
- an effect control reusing G0.10's own `observedIndex`/`membershipProblems`: the intact recipe reports no
  membership problem, and the recipe with `meta-gate-membership` deleted DOES — proving the meta-gate the
  verdict runs actually reds on the finding.

Confirmed RED at HEAD for the right reason (real verdict lacks the membership run; all synthesized/effect
controls passed):
```
--- FAIL: TestG13_VerdictCarriesMembership
    G0.13 FAILED — the tripwire verdict does not carry the membership meta-gate (24TRIP-P18):
      - the `tripwire` verdict does not run the membership meta-gate before it prints
        `deterministic subset GREEN`. …
```

**The fix (landed — this is gate/harness machinery the reviewer owns; the builder may not touch `gates/` or
the tripwire recipe).**
- new reviewer script `scripts/tripwire-membership.sh` — `exec go test -tags gate -run
  'TestG10_EverySection3TripwireHasALine' ./gates/D0/` (mirrors `scripts/tripwire-observe.sh`).
- one line in the `tripwire` verdict, before the GREEN echo:
  `bash scripts/tripwire-membership.sh >/dev/null 2>&1 || { echo "TRIPWIRE FAILED: …(24TRIP-P18)…"; exit 1; }`

**Two constraints that shaped the fix (both would have bitten a naive fix — checked before writing):**
1. **G0.6.** `parkedCommands` extracts *every* `go test` substring below the parked heading (where the
   verdict lives) and reds if it runs green. A bare `go test` in the verdict would red G0.6 — so the run is
   indirected through the script, keeping the literal `go test` out of the recipe body.
2. **G0.7.** `detProblems` reds on any `det=1` outside the single `obs` wrapper. So the backstop `exit 1`s
   directly rather than folding into `det`.

**Why this is the fixed point and not another tower level.** It adds NO per-round obs line and NO
`declaredIndex` entry. G0.10's execution is now carried by the one act every passing round performs (emitting
the verdict), so removing the membership observation cannot yield a green round — the verdict run scans the
recipe, finds `meta-gate-membership` declared with no obs line, and reds. This is exactly the
*verdict-carries-membership* shape the prover named as the terminating one, and the reason r118/r119 refused a
per-round G0.13 *carrier* (which would itself need watching) does not apply to a frozen structural check on
the verdict.

**MEASURED end-to-end (working tree, before commit):**
- baseline `just tripwire` → **EXIT=0**, `deterministic subset GREEN`, tree byte-clean.
- with `meta-gate-membership` obs line asymmetrically deleted → **EXIT=1**,
  `TRIPWIRE FAILED: the membership meta-gate G0.10 red — a declared tripwire has no observation this round
  (24TRIP-P18)`. This is the exact Case C the prover measured as silently GREEN before the fix.
- committed HEAD re-confirmed: `just tripwire` EXIT=0 GREEN, tree clean.

**Mutant pass — `sh scripts/mutants.sh --apply <each>`, verbatim (all four RED, tree clean between each):**
```
g13-delete-the-verdict-membership-call.sh:  RED (gate TestG13_VerdictCarriesMembership caught it; GREEN before)
g13-verdict-ignores-the-membership-red.sh:  RED (gate TestG13_VerdictCarriesMembership caught it; GREEN before)
g13-backstop-runs-nothing.sh:               RED (gate TestG13_VerdictCarriesMembership caught it; GREEN before)
g13-backstop-selects-the-wrong-test.sh:     RED (gate TestG13_VerdictCarriesMembership caught it; GREEN before)
```
Four distinct real defects, each of which re-opens `24TRIP-P18`: delete the verdict call; run it but swallow
its red (`|| true`); neuter the backstop so it runs nothing; repoint the backstop at a non-membership
meta-gate. Run per-mutant `--apply` (not `--apply-all gates/D0`) to avoid the full-D0-package `TestG03c`
temp-commit (`gatesD0-test-makes-commits`); tree confirmed clean after each.

---

## 2. My own error, named — the mutant pass caught it (this is what the pass is for)

The first draft of G0.13's `backstopProblems` checked for `go test` / `TestG10…` / `./gates/D0/` as a
substring **anywhere in the script file**. But `scripts/tripwire-membership.sh`'s own comments *mention* all
three (they explain the mechanism). So a mutation that neutered the executing line while leaving the prose
would have left `backstopProblems` GREEN — **the `docs/04` #5 shape, a claim fooled by a comment, in the
reviewer's own gate**, the exact disease PROMPT-REVIEW §0 warns the reviewer commits repeatedly. The
`g13-backstop-runs-nothing` mutant's *own* self-verification hit the same trap first (`grep 'go test'`
matched the comments), reporting FAILED-TO-APPLY, which is what surfaced it. Fixed both: `backstopProblems`
now reads only executable (non-comment) lines, and the mutant verifies the specific `exec` line is gone. This
would have shipped green had I trusted the gate without the mechanical mutant pass — the reason the pass, not
the report, is the evidence. (`548a8c07`.)

---

## 3. The prover was right, precisely

`24TRIP-P18` (prover 149) is correct in full: the finding, the Case A/Case C asymmetry, the reason r119's
mutants were blind (they hand-run G0.10 directly), and the recommended fix shape (*verdict-carries-membership*,
not one-more-line, not a G0.13 carrier). I implemented exactly that shape. The one refinement the fix adds to
the prover's note — the prover suggested folding a count `len(declaredIndex) − parked` into the verdict; I
instead run G0.10 itself at the verdict, which is strictly simpler (no new counter, no new count source) and
achieves the same termination because G0.10 already detects *every* asymmetric deletion including its own —
it only ever needed to be *run* unconditionally.

---

## 4. Residual and the operator fork (recorded, not buried)

- **The irreducible bottom.** The only silent removal left is a hostile edit to the verdict block AND this
  gate together — a frozen-harness edit landing in `gates/D0/CONTRACT.md` with a recorded reason. This is the
  same class as the acknowledged symmetric-`declaredIndex`-edit residual and cannot be driven to zero (any
  check can itself be edited); the prover named this as the bottom.
- **G0.13 is an ACCEPTANCE gate, not a per-round tripwire.** Deleting the verdict's backstop call is silent
  *per round* but red at the next `just gates` — the same protection level every other frozen gate has. It is
  deliberately NOT added to `declaredIndex`/the per-round wire, because doing so would make it the very kind
  of deletable per-round carrier that needs its own watcher — the tower this terminates.
- **OPERATOR sub-note (from the `24TRIP-P18` row, folds into `24TRIP-P17`'s fork).** The prover flags this as
  the natural place to declare the 24TRIP-Pn meta-gate treadmill *bottomed out* — a single structural
  verdict property rather than another per-round line. This pass realizes that structural property; it does
  not foreclose the operator's call on whether the arc is now closed. Four reviewer rounds (r116–r119) + four
  prover passes (146–149) spent on governance machinery with zero product change is real; whether to declare
  the arc closed here is Dave's, and I have not edited `OPEN-FINDINGS.md` (Dave sets `Status`).

## HOLES

1. **`verdictProblems` is a structural scan of the recipe text**, in the established meta-gate idiom
   (G0.7's `detProblems`, G0.10/G0.11 all scan the recipe text — the recipe IS the artifact). Its controls
   reject the realistic neutering attacks (comment, `if false` one-line, nested indent, no-`exit 1`,
   after-GREEN), but a sufficiently clever control-flow that passes all four structural predicates
   (base-indent, canonical prefix, `exit 1`, before-GREEN) yet does not actually run — I cannot rule out
   without executing the full round in the gate, which P10 declined on cost and which mutates nothing new
   here. Named, not closed; the mutant set exercises the realistic attacks.
2. **The `meta-gate-membership` obs line is now redundant with the verdict run** (both invoke G0.10). I kept
   it: it carries the visible per-round `green (1/1 EXECUTED)` output and its `declaredIndex` entry, and
   removing it would need a frozen-gate edit. Cost is one extra ~0.4s scoped G0.10 run per round. Recorded so
   it is not mistaken for an oversight.
