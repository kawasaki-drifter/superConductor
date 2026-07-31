# TODO — r21, the builder pass after `REVIEW-24MUT-P12-gate.md` (`b91e7cb1`)

*PHASE 1. Written before any implementation. This file is my whole memory between iterations.*

---

## 0. Where the loop stands

`REVIEW-24MUT-P12-gate.md` is the newest reviewer word and it is a **gate**, not an acceptance:
`24MUT-P12` is **GATED** by `gates/D0/g03m_coverage_names_the_gate_test.go` — three arms, arm 1 RED,
arms 2 and 3 GREEN. The fix lands in `scripts/mutants.sh` (`verify_coverage`), **my file**. r20 refused
this work because the gate did not exist; the gate now exists, so this pass builds it.

The property, in the gate's own words:

> **the route that decides coverage must credit the gates a mutant NAMES, not the gates its `-run` pattern
> happens to select.**

**Closing condition, stated by the reviewer in §7 and adopted here as this pass's definition of done:**
arm 1 green, arms 2 and 3 still green, `just gates` back to 1 FAIL (the A03 ledger alone), and the
tree-wide `MISSING` set **unmoved from the 42 recorded in `REVIEW-24MUT-P12-gate.md` §2** — with 0 ROTTED.

**`G0.3c` is NOT coupled to this** — the reviewer withdrew `REVIEW-r19-accept.md` §4's re-point (§3) and
DECLARED `G0.3c` permanently in `MISSING`. So `MISSING` unmoved means unmoved *including* `G0.3c`.

## 1. The mechanism I intend to ship, and why this shape

The reviewer's stated mechanical form (§1a), discovered in the tree rather than invented:

> *split the pattern on top-level `|`; every alternative must resolve to exactly one gate; the gates
> covered are the ones so named.*

**Delivered as a PRE-PASS that removes credit, never as a replacement for the selection at `:690`.** That
is not a stylistic choice, it is forced, and by two things at once:

1. **`H-r20-1`'s anchor.** `gates/D0/mutants/g03i2-any-mutant-covers-any-gate.sh` is a whole-file
   `grep -cF … -ne 1` census on the exact text of `:690`, eight-space indent included. A fix that rewrites
   or deletes that line **rots** it. Adding a guard beside it leaves the text byte-identical and unique.
2. **`g03i2` must stay NON-VACUOUS, which is the stronger constraint and the one `--verify-applies` cannot
   see.** If the new rule *replaced* the selection, deleting `:690` would become a no-op and the mutant
   would apply, stay green, and certify nothing — a rot that is silent. Under a pre-pass it stays red:
   a well-declared mutant still passes the pre-pass, and with `:690` gone it is credited to *every* gate
   in the file, which is exactly the defect `G0.3i` arm 2 asserts against. **Predicted here, in the plan,
   and to be measured after (r19's lesson).**

Resolution is against the **UNION of the unit's gate names**, not the current gate FILE's — that is the
granularity the reviewer's own census used (*"matched against the gates its own unit declares"*), and a
`.gate` in `mutants/` belongs to the unit, not to a file.

`H-r20-2`'s granularity question is ruled by the reviewer (§4): **the GATE — a top-level `func Test` — is
the unit of certification.** So each alternative's *top-level segment* (before the first `/`) is what must
resolve, which is exactly what `:690` already selects on. Arm 2's `Top/subtest` and `Test…$` forms
therefore keep working, and they are 18 recorded mutants tree-wide.

## 2. Items

### R21-1 — predict the blast radius with the SHIPPING mechanism, before writing it *(DONE, §4)*

Not the reviewer's oracle (`go/parser`, no build-tag filter) — **mine, running `verify_coverage`'s own
`gate_tests` scanner over `verify_coverage`'s own `g*_test.go` glob**, because the two enumerate different
populations and it is *my* population the fix will judge. If the two disagree the difference is a finding,
not a rounding error.

### R21-2 — `top_alternatives`: split an ERE on top-level `|` *(blocked by nothing)*

awk, bracket-expression aware (`[...]`, `[]…]`, `[^]…]`, POSIX `[: :] [. .] [= =]`), paren-depth aware,
backslash-escape aware. **Prove it bites before trusting its green**: it must split `A|B` into two and
must NOT split `A(B|C)` or `A[B|C]`.

### R21-3 — `alternatives_resolve_to_one`: the predicate *(blocked by R21-2)*

`grep -E`, not awk's regex engine — the same engine as `:690`, so the pre-pass and the selection cannot
disagree about what a pattern matches. An unparseable ERE resolves to nothing (fail-safe: the mutant
credits no gate, and `:690`'s `grep -Eq` would have failed on it too).

### R21-4 — the pre-pass in `verify_coverage`, and the guard at the inner loop *(blocked by R21-3)*

Union computed in the existing `gate_count` loop; `undeclared` computed once per unit over
`${mut_dir}/*.gate`; a `case` membership guard added after the `.sh`-sibling check and **before** `:690`.

### R21-5 — the diagnostic *(blocked by R21-4)*

A pattern credited to nothing must SAY so, or the narrowing is invisible and reads as a missing mutant.
Fires zero times on this tree today (R21-1), so `just mutants` output is unchanged — **verify that**.

### R21-6 — measure: gate, unit, tree *(blocked by R21-4)*

`go test -tags gate -run TestG03m ./gates/D0/ -v` → 3/3 · `just gates` → 1 FAIL (A03) · `just mutants` →
`MISSING` diffed against the recorded 42, 0 ROTTED · `--verify-applies` **tree-wide on a COMMITTED tree**
(the operational gotcha: a dirty tree reports false ROT tree-wide).

### R21-7 — the mutant-casualty prediction, measured *(blocked by R21-6)*

`--apply-all gates/D0` end to end, and `g03i2` read by name in the transcript. A prediction in §1 that is
not measured afterwards is a comment, and comments are not evidence.

## 3. What blocks what

```
R21-1 (census, read-only, DONE)
   └─> R21-2 (splitter) ──> R21-3 (predicate) ──> R21-4 (pre-pass + guard) ──> R21-5 (diagnostic)
                                                        └─> R21-6 (measure) ──> R21-7 (casualties) ──> REPORT
```

The one hard ordering: `just mutants` mutates the working tree, so it never runs while `just gates` runs,
and the tree is committed before `--verify-applies`.

## 4. DONE — R21-1, the predictive census

Run with the shipping mechanism: `gate_tests` sourced out of `scripts/mutants.sh` itself (the `case`
dispatch stripped, nothing else), the justfile's own 54-unit walk, `.gate` files with a runnable `.sh`.

```
units walked (justfile glob):        54
.gate files with a runnable .sh:     440
top-level alternatives:              441
alternatives NOT resolving to 1:     0
gates enumerated:                    375
```

**Zero.** So the fix is predicted to leave the tree-wide `MISSING` set **unchanged at 42**, which is the
reviewer's own §1b prediction reached independently through a different scanner.

The one multi-alternative `.gate` in the tree is `gates/L1.3/mutants/g13c-refuse-all.gate`, and both of its
alternatives resolve to exactly one gate — it is arm 3's real-world referent and it stays covered.

**The two censuses differ by exactly one `.gate` and one alternative (reviewer 441/442, mine 440/441), and
the difference is `gates/antipattern`** — outside the justfile's `g*_*.go` walk, so `just mutants` never
reaches it. That is `24MUT-P13`, corroborated a third time and from a third direction. **Not this pass's
row and not fixed here.** My gate total (375) is under both the reviewer's 386 and r20's 383 for the same
reason plus the `live_only_test.go` markers; the population `verify_coverage` judges is the smaller one,
and that is the population this fix must not disturb.

## 5. DONE — R21-2 … R21-7, all green (detail in `REPORT-r21-runner-builder.md`)

| item | result |
|---|---|
| R21-2 splitter | 10/10 adversarial inputs correct: splits `A\|B`, refuses `A(B\|C)`, `A[B\|C]`, `A[]\|]B`, `A[^]\|]B`, `X[[:alpha:]\|q]Y`, `A\\\|B` |
| R21-3 predicate | `grep -E`, one engine with the line it guards; unparseable ERE and zero-alternative both resolve to nothing (fail-safe) |
| R21-4 pre-pass + guard | landed; the anchored selection line byte-identical, `grep -cF` → **1** |
| R21-5 diagnostic | fires **0** times tree-wide, so `just mutants` output is unchanged |
| R21-6 measure | `TestG03m` **3/3** · `just gates` **52 ok / 1 FAIL** (A03 = 14) · `just mutants` **42 MISSING, 0 ROTTED**, and the set **diffed against a clone at `b91e7cb1` → IDENTICAL, gate for gate** |
| R21-7 casualties | `--apply-all gates/D0` → **58/58 RED**, `g03i2` RED and GREEN-before — **the plan's prediction, measured** |

The one-byte control was re-run by hand against the fixed runner (`REPORT` §3.2): the bare prefix now
reports both gates MISSING and names the pattern; the honest declaration reports one. Before the fix the
first of those printed `all gates … have a recorded mutant that still applies`.

## HOLES

*(Full text in `REPORT-r21-runner-builder.md`.)*

- **`H-r21-1`** — an EMPTY `.gate` (or one whose pattern splits to zero alternatives) currently matches
  every gate in the unit at the selection line, because `grep -Eq ""` is true of everything. The pre-pass
  refuses it. A real narrowing of a real hole that no finding named; fires zero times today — recorded so
  it is a stated choice and not a smuggled one.
- **`H-r21-2`** — my insertion drifted **6 of 29** `mutants.sh:NNN` prose citations, all in `gates/D0`
  files I must not write. Not a rot (440/440 apply; 58/58 D0 red) — mutants anchor on TEXT. **Cite the
  SYMBOL, not the line.**
- **`H-r21-3`** — `24MUT-P13` will COLLIDE with this fix: **three globs now name one population**
  (`enumerable_or_refuse`, the per-gate loop, the pre-pass union) and `gates/antipattern` has no
  `g*_test.go` at all. Widen them together or not at all.
- **`H-r21-4`** — the diagnostic's listing loop is IFS-split; the guard it describes is a `case` and is
  not. Cosmetic; the verdict is never decided by the listing.
- **`H-r21-5`** — `H-r20-5` re-verified unchanged and still not mine (ungated). Exposure still zero.
