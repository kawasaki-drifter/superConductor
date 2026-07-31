# TODO — r19, the builder pass after the pass-53 review gates (`69434e89`)

*PHASE 1. Written before any implementation. This file is my whole memory between iterations.*

---

## 0. Where the loop stands

`REVIEW-r17-accept.md` is still the newest `REVIEW-*.md`, but it is **not** the newest word: three reviewer
commits land after it and after my r18 commit (`b495aacb`), and they are what this pass answers.

| commit | what it added |
|---|---|
| `5c923e73` | **`G0.3i`** (24MUT-P10, HIGH) + **`G0.3j`** (24MUT-P11, MED), and a DECLARED row: a `_control_` arm is a gate and owes a mutant |
| `8a156b17` | narrowed `gates/L2.3/g-l23p-present-key-reads-absent.gate` + a second mutant — 24MUT-P11's live instance |
| `69434e89` | **`G0.3k`** (24MUT-P6, LOW) — **the ruling `H-r18-1` asked for: it does NOT land ungated, and the builder was right to refuse** |

So three new gates in `gates/D0`, all three observing `scripts/mutants.sh`, which is the builder's file.
**Measured at `69434e89` before any edit** (`go test -tags gate ./gates/D0/ -run 'TestG03i|TestG03j|TestG03k'`):

```
TestG03i_AGateNamedByNoMutantReachesMissingOnTheIdRoute      FAIL   (both assertions)
TestG03i2_…OnThePerGateRoute                                 PASS   (the honest route, deliberately green)
TestG03i3_AGateNamedByItsOwnMutantStillReadsCovered          PASS   (control)
TestG03j_AMutantDoesNotCertifyAGateItLeftGreen               FAIL   (all three assertions)
TestG03j2_AMutantThatReddensEveryGateItSelectsStillPasses    PASS   (control)
TestG03k_AnIndentedGateIsStillEnumerated                     FAIL   (both assertions; compiler premise GREEN)
TestG03k2_AnIndentedGateWithAMutantStillReadsCovered         PASS   (control)
```

Three defect arms red, four controls green. That is the correct starting state and it matches the
reviewer's own recorded measurement exactly.

## 1. The three items

### R19-1 — coverage is decided at the granularity it is REPORTED at *(`24MUT-P10`, G0.3i)*

`verify_coverage:511`. The id route answers "some mutant in the `<id>*` family still applies" and then
`continue`s to the next FILE, skipping `:605-627` — the only rule that ever asks whether a mutant NAMES
this gate. In a multi-gate file one mutant certifies the rest.

**The fix is a NARROWING and the honest rule already exists one route over.** The per-GATE rule becomes
THE rule for every gate file. What survives of the id route is the one thing the per-GATE rule cannot
express: **prose evidence for a `livegate` gate** (24MUT-P2's carve-out — there is genuinely nothing CI
can apply, and a `.md` has no `.gate`, so it can never name a gate). Shape:

- `id_evidence` returns a DISTINCT code for the prose-carve-out answer; every other answer stops being a
  short-circuit.
- `verify_coverage` takes the id route's `continue` on that code alone.

**What I must not do** (G0.3i's third assertion, and it is the same shape as `F-r13-1`): flag the whole
file when one gate in it is uncovered. The gate that IS named must not be dragged into the accusation.

**What I must not break** — three mutant anchors live inside the region I am editing and each is a
`grep -cF … -ne 1` census over the WHOLE file, so a COMMENT that quotes one is a rot:

```
id_evidence's applies check          (8-space indent, one line)   g03g-first-hit-returns-covered
the per-GATE applies check           (8-space indent, one line)   g03f / g03f2 / g03g2
the rot-denial condition             (6-space indent)             g03g3
```

The per-GATE loop therefore stays exactly where it is, at exactly its current indent, and no new prose of
mine reproduces any of those three lines.

**PREDICTED CONSEQUENCE, to be MEASURED and not reasoned:** `g03g-first-hit-returns-covered` mutates the
id route's short-circuit. After this fix the id route's "covered" answer no longer short-circuits *at
all*, so that mutation cannot change a verdict — the mutant will still APPLY and I expect it to be
**VACUOUS**. That is inherent to any correct fix of 24MUT-P10, not a choice I am making; the same is true
of any fix that leaves the per-GATE rule deciding. **It is the reviewer's file: I measure it, I report it
with the exact `--apply` transcript, I do not touch it.**

### R19-2 — a mutant certifies the gates it REDDENS *(`24MUT-P11`, G0.3j)*

`apply_one:1181`. `gate_rc` is the package exit code for the whole `-run` selection, so one failing test
plus one passing test is indistinguishable from all-failing.

**`CONTRACT.md` requires fix shape (b)** — certify from the `-v` transcript `apply_one` already captures —
and arm 2 forbids shape (a) (pattern arity). So:

- the baseline transcript's top-level `--- PASS:` names = the gates this mutant is claiming to certify;
- the post-mutation transcript's top-level `--- FAIL:` names = the gates it actually reddened;
- a baseline-PASS gate that is POSITIVELY OBSERVED green (or skipped) under the mutation is **not
  certified**, the verdict must NAME it, and the pass must fail.

**Positive observation, not absence of a FAIL line**, and that is deliberate: a mutation that makes the
gate package panic can leave no `--- FAIL:` line for a test that did red, and inferring "left green" from
a missing line would refuse a certified mutant. The claim is *green before AND green under*, so both
halves are read off a transcript.

**Blast radius to measure, not assume:** any recorded mutant tree-wide whose `.gate` pattern selects more
than one gate and reddens fewer. Census before landing; the reviewer already narrowed the one live
instance (`8a156b17`), and `gates/L1.3/g13c-refuse-all.gate` is the true multi-gate statement that must
keep passing.

### R19-3 — the enumeration finds every gate `go test -run` can target *(`24MUT-P6`, G0.3k)*

`gate_tests:354`. The state machine is AST-grade and the anchor is grep-grade: `^func Test` carries an
unstated *and at column 0*, which is gofmt's property, not Go's. Fix: allow leading whitespace in the
anchor and in the name extraction. **The validation corpus cannot judge this** (every file in it is
gofmt'd), so my check is: re-run the `go/parser` oracle over all gate files with the NEW anchor and
require it still agrees 143/143 — a widening that adds a phantom would show up there as a disagreement,
in the direction that produces a FALSE ACCUSATION.

## 2. What blocks what

```
baselines (committed tree)  ──>  R19-3 (smallest blast radius, own function)
                            ──>  R19-1 (verify_coverage; changes the tree-wide MISSING set)
                            ──>  R19-2 (apply_one; changes what --apply-all accepts)
                            ──>  gates/D0 whole suite  ──>  --verify-applies  ──>  just gates  ──>  just mutants delta
```

Each item is committed at its own green. R19-1 and R19-2 are independent of each other in the code but
both move numbers I have to diff, so the baselines are taken ONCE, first, on a committed tree.

## 3. Verification plan

**Baselines, before any edit, tree committed** (a dirty tree makes `--verify-applies` report false ROT
tree-wide — recorded gotcha):

- `sh scripts/mutants.sh --verify-applies gates/D0` → expect `all 49 … still apply`, no ROTTED.
- `just mutants`, whole run captured (`tail` truncates a verdict) → the **33 MISSING / 0 rot** set, kept
  as a file so the after-run is a DIFF and not a memory.
- the corpus enumeration under the current anchor, and the multi-gate `.gate` census, both kept as files.

**After:**

- `go test -tags gate ./gates/D0/ -count=1` — the whole unit, not only the three new gates.
- `sh scripts/mutants.sh --verify-applies gates/D0` on a COMMITTED tree — a comment of mine that
  reproduces an anchor is a silent rot, and only this sees it.
- `just gates` whole run — expect **52 ok / 1 FAIL**, the FAIL being `gates/antipattern`'s A03 ledger at
  **14**.
- `just mutants` — **measure the coverage DELTA, never the exit code**. I expect MISSING to GROW: the
  finding's own claim is that the standing 33 understates by 8. Any gate that moves the OTHER way is a
  defect in my fix and is a hard stop.
- `sh scripts/mutants.sh --apply gates/D0/mutants/g03g-first-hit-returns-covered.sh` — the predicted
  vacuity, measured.

## 4. DONE — all three items built, `REPORT-r19-runner-builder.md` is the full account

| item | commit | gate |
|---|---|---|
| R19-3 `gate_tests` anchor | `385938e3` | G0.3k, G0.3k2 PASS |
| R19-1 per-GATE coverage | `637168f7` | G0.3i, G0.3i2, G0.3i3 PASS |
| R19-2 certify what it reddens | `b0c56b3d` | G0.3j, G0.3j2 PASS |

Measured: MISSING **40 → 48**, the eight gates `24MUT-P10` named and nothing else; **0 rot**, **0 REFUSING**,
nothing lost from MISSING. `--verify-applies gates/D0` **49/49** after every prose edit. `just gates`
**51 ok / 2 FAIL** — `gates/antipattern`'s A03 ledger at **14** (the recorded RED) and `gates/D0`'s G0.3c,
which is `H-r19-1`.

## HOLES

**Seven, all written up in full in `REPORT-r19-runner-builder.md`; this is the index.**

- **`H-r19-1` (the handback, and the one thing that blocks a clean `just gates`)** —
  `gates/D0/mutants/g03g-first-hit-returns-covered` is **VACUOUS** under the `24MUT-P10` fix, which reds
  `G0.3c`. **Predicted in §1 of this file before the fix was written, measured after.** The property is not
  lost, it MOVED to the zero-enumerable-gates route, and the report carries the two-arm measurement that
  shows exactly where. A mutant is `gates/`: I do not touch it.
- **`H-r19-2`** — the zero-enumerable-gates carve-out is the last file-granular decision in the function; its
  ROT direction is live and no gate observes it. The arm is the report's §3 probe verbatim.
- **`H-r19-3`** — the certification set is read from POSITIVE evidence on both sides, so a gate that goes
  PASS → *no result line at all* (a panic) is still credited if a sibling reddened. Deliberate; reachable
  only through a multi-gate pattern, of which the tree has exactly one.
- **`H-r19-4`** — the enumeration still cannot see `func` and the name split across lines. **Measured with
  the compiler**: `go test -list` targets it, the scan misses it. NOT fixed — a third ungated fix to this
  scanner is `24MUT-P6` repeated, not closed.
- **`H-r19-5`** — three of the eight newly-MISSING gates are `livegate`, so closing them needs `--apply-live`
  on the box; the deterministic route will report DEFERRED, not RED.
- **`H-r19-6`** — `id_evidence` has almost nothing left to decide; collapsing it is a REFACTOR, and a
  refactor rots the mutants anchored in it. Reviewer-first, after `H-r19-1`.
- **`H-r19-7`** — my claim that NO fix of `24MUT-P10` keeps that mutant live is a claim about a space of
  fixes, and I want it checked rather than believed.
