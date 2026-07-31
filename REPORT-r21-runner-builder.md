# REPORT — r21, the `24MUT-P12` fix: the coverage route credits the gates a mutant NAMES

*Written at `0b82c593`. Every figure below was produced by a command in §5, on a COMMITTED tree.*

---

## 1. What I built

One change, in `scripts/mutants.sh`, against `gates/D0/g03m_coverage_names_the_gate_test.go` (`G0.3m`,
reviewer-gated at `dd06e642`). r20 refused this work because the gate did not exist; it exists, so this pass
built it and built nothing else.

**The property, in the gate's words:** *the route that decides coverage must credit the gates a mutant
NAMES, not the gates its `-run` pattern happens to select.*

Three pieces:

| | | |
|---|---|---|
| `top_alternatives` | new fn | splits a `-run` pattern on its **top-level** `\|` — paren-depth, bracket-expression and backslash aware |
| `alternatives_resolve_to_one` | new fn | every top-level alternative's top-level segment must match, as an ERE, **exactly one** gate the unit declares |
| the pre-pass + guard | in `verify_coverage` | computed once per unit; a mutant that names no single gate is credited to **no** gate |

## 2. The one design decision, and it was forced twice over

**The new rule REMOVES credit; it does not replace the selection line the per-gate loop turns on.** That
line — `printf '%s\n' "${t}" | grep -Eq "${p%%/*}" || continue` — is byte-identical and still the only
occurrence in the file (verified: `grep -cF` → 1).

Two reasons, and the second is the one that could not be read off the reviewer's `H-r20-1` ruling:

1. **The text anchor.** `gates/D0/mutants/g03i2-any-mutant-covers-any-gate.sh` is a whole-file
   `grep -cF … -ne 1` census on that exact string, eight-space indent included. Rewriting the line **rots**
   it. This is the constraint the reviewer's existence proof identified, and it is satisfied.
2. **Vacuity, which `--verify-applies` cannot see and which nobody had named.** Had the new rule *replaced*
   that line, deleting the line would have become a **no-op**: `g03i2` would apply cleanly, leave
   `TestG03i2_…` green, and certify nothing. *A rotted mutant is loud; a vacuous one is silent until the
   next `--apply-all`.* Under a pre-pass it stays live — a well-declared mutant passes the pre-pass and is
   then credited to **every** gate in the file once the selection is gone, which is exactly the defect
   `G0.3i` arm 2 asserts against.

**That was a prediction in the PLAN (`TODO-r21` §1) and it was measured after (§3.4): `g03i2` is RED,
GREEN before its mutation.** r19's lesson, applied in the direction it was given.

Two smaller decisions, both recorded rather than assumed:

- **Resolution is against the UNION of the unit's gate names**, not the current gate FILE's. A `.gate` lives
  in `mutants/` and belongs to the unit; `gates/L2.3` has twelve gate files, and per-file would call a
  pattern naming a sibling file's gate under-declared — a false accusation against a fixture that is fine.
  It is also the granularity the reviewer's own census used.
- **`grep -E`, not awk's regex engine.** A pre-pass that decides what a pattern matches with a *different*
  engine than the line it guards can disagree with it. One engine, one answer.

## 3. The measurements

### 3.1 The gate — arm 1 RED → GREEN, arms 2 and 3 unmoved

```
$ go test -tags gate -count=1 -run 'TestG03m' ./gates/D0/ -v
--- PASS: TestG03m_AGateSweptUpByAPrefixIsNotCovered (0.23s)
--- PASS: TestG03m2_PerGatePatternsThatAreNotBareNamesStillReadCovered (0.36s)
--- PASS: TestG03m3_ADeclaredMultiGateMutantCoversEveryGateItNames (0.24s)
```

### 3.2 It went green for the RIGHT reason — the finding's own one-byte control, re-run by hand

Two runs of the fixed runner over one scratch unit, differing by nothing but the contents of one `.gate`:

```
.gate = TestG95_                      (the bare prefix, SHORTER than a gate name)
  mutants: in gates/alpha, the following recorded mutant(s) do NOT name a single gate, so they were
    credited to NONE. …
      gates/alpha/mutants/g95-prefix.gate  ->  TestG95_
  MISSING mutants for: TestG95_ReddenedByTheMutant TestG95_LeftGreenByTheMutant

.gate = TestG95_ReddenedByTheMutant    (the honest declaration)
  MISSING mutants for: TestG95_LeftGreenByTheMutant
```

**Before the fix, the first of those two printed `all gates in gates/alpha have a recorded mutant that still
applies` and listed nothing.** Deleting characters from a `.gate` no longer moves a gate out of `MISSING`;
it moves more in, and the run says which pattern and why. The regression channel is closed in the
fail-safe direction, which is the direction `G0.3m` deliberately left open to either honest fix.

### 3.3 The tree — nothing moved, and that was predicted before the code existed

```
go test -tags gate -count=1 -p 1 ./gates/...   52 ok / 1 FAIL   (gates/antipattern, the A03 ledger = 14)
    gates/D0                                   ok  192.854s     (includes G0.3c's --apply-all)
just mutants                                   42 MISSING, 0 ROTTED, 0 REFUSING, 440 mutants swept
git status --porcelain -uno                    (empty, before and after every run)
```

`just gates` is back to **1 FAIL — the recorded A03 ledger alone**, from the reviewer's 2 FAIL.

**The `MISSING` set was diffed, not counted** (the standing instruction: measure the delta, never the exit
code). A clone at `b91e7cb1`, the pre-fix commit, swept the same way:

```
$ diff missing-before.txt missing-after.txt
IDENTICAL — the MISSING set did not move, gate for gate (42/42)
```

**And the new diagnostic fired ZERO times tree-wide**, which is the same fact stated from the other side and
is what makes the two runs comparable at all.

That number was predicted in `TODO-r21` §4 before the code was written, from my own census run with the
shipping mechanism: **440 `.gate` files with a runnable `.sh`, 441 top-level alternatives, 0 failing to
resolve to exactly one gate.** The tree-wide sweep then applied and restored **440** mutants — the same
population, independently arrived at.

### 3.4 The mutant casualties — the prediction in the plan, measured

```
$ sh scripts/mutants.sh --apply-all gates/D0
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      RC=0
  58 RED / 58        0 VACUOUS, 0 NOT CERTIFIED, 0 INCONCLUSIVE, 0 DEFERRED, 0 UNREACHABLE
  g03i2-any-mutant-covers-any-gate.sh: RED  (gate TestG03i2_… caught it; GREEN before the mutation)
```

Tree clean afterwards. **58/58, `g03i2` read by name, and no mutant anywhere in the tree rotted** — the
440-mutant apply sweep in §3.3 is that check, run on a committed tree as the operational rule requires.

## 4. What I did NOT do

- **I did not touch `gates/`** — not a test, not `CONTRACT.md`, not a change-log row, not a comment.
  `G0.3m`'s contract row and its mutants are the reviewer's at acceptance.
- **I did not take `24TRIP-P13`, `24MUT-P13`, or `H-r20-5`.** All three are ungated, and two of them land in
  files this pass was already editing. `24MUT-P6` reached a third round because two fixes to that scanner
  landed ungated; that is the whole argument.
- **I did not fix `gates/antipattern`'s invisibility to the walk** even though my census corroborated it for
  a third time (§H-r21-3). It is `24MUT-P13`, `OPEN · REVIEWER`, ungated.

## 5. The exact commands

```sh
sh -n scripts/mutants.sh
grep -cF -- '        printf '\''%s\n'\'' "${t}" | grep -Eq "${p%%/*}" || continue' scripts/mutants.sh   # 1
go test -tags gate -count=1 -run 'TestG03m' ./gates/D0/ -v
go test -tags gate -count=1 -p 1 ./gates/...
just mutants
git clone -q . /tmp/scd-before && (cd /tmp/scd-before && git checkout -q b91e7cb1 && just mutants)
diff <before MISSING> <after MISSING>
sh scripts/mutants.sh --apply-all gates/D0
```

---

## HOLES

**`H-r21-1` — an EMPTY `.gate` beside a runnable `.sh` currently certifies the WHOLE UNIT, and I closed it
without a finding asking me to.** `grep -Eq ""` is true of every gate name, so before this pass an empty
`.gate` was credited to every gate in the file. The pre-pass refuses a pattern that splits to zero
alternatives, so it now names nothing. **Nothing in the tree is in that state** (441 alternatives, 0
failures) and the `MISSING` diff confirms it changed no verdict. I am recording it rather than letting it
ride inside a fix for something else: it is a real narrowing of a real hole, and if the reviewer wants it
gated, the arm is one empty file long.

**`H-r21-2` — my insertion drifted SIX line-number citations, all of them in the reviewer's own gate
files, and I cannot repair them.** Measured: 29 `mutants.sh:NNN` citations exist tree-wide; 6 sit below my
insertion point (`:566`, `:570`, `:1061`, `:1196`, `:1305`, `:1338`) and now point at the wrong line. They
live in `gates/D0/g03m_…_test.go`, `g03j_…_test.go` and `g03k_…_test.go` — `gates/`, which I must not
write. **This is NOT a rot** and I checked rather than asserting it: all 440 mutants still apply and 58/58
D0 mutants still red, because mutants anchor on TEXT and only prose anchors on lines. It is navigation
decay, and it is the same `(file, line)` class the loop has already paid for twice
(`REVIEW-round12-accept`: *"an anchor is a (file, line) pair and only the line was ever checked"*). **The
cheap general answer, offered rather than taken: cite the SYMBOL, not the line** — `verify_coverage`'s
per-gate loop survives any insertion above it; `:690` did not survive one. Any pass that adds a line to
`scripts/mutants.sh` will do this again.

**`H-r21-3` — `24MUT-P13` and this fix will COLLIDE, and whoever takes `24MUT-P13` needs to know before
they start.** My pre-pass resolves alternatives against gates enumerated from `<unit>/g*_test.go` — the
same glob `verify_coverage` already walks. `gates/antipattern` holds its five gates in
`antipattern_test.go` and **no `g*_test.go` at all**, so if `24MUT-P13` is fixed by widening the
justfile's walk to reach that directory, `enumerable_or_refuse` refuses it (rc 2, "holds no gate files")
before anything else runs — and if the enumeration glob is *also* widened without widening the pre-pass's
union, `a04-fake-control-in-script.gate` → `TestA04_NoFakeControls` resolves to **zero** gates and is
reported as naming nothing: a false accusation against a mutant that is fine. **There are now THREE globs
naming one population** (`enumerable_or_refuse`, the per-gate loop, the pre-pass union) and they must be
widened together or not at all. Corroborated independently here for a third time: my census counts 440
`.gate` / 441 alternatives against the reviewer's 441 / 442, and **the entire difference is
`gates/antipattern`**.

**`H-r21-4` — the diagnostic's listing loop is IFS-split and the guard it describes is not.** The
membership guard is `case " ${undeclared} " in *" ${gf} "*)`, which matches a path containing a blank as
one word; the human-readable listing below it is `for ugf in ${undeclared}`, which would tear such a path
in half. **Cosmetic only** — the verdict is decided by the `case`, never by the listing — and no path in
this tree or in any gate's `t.TempDir()` holds a blank. Recorded because the two forms sit twenty lines
apart and read as if they were the same rule.

**`H-r21-5` — `H-r20-5` is still open and I still cannot take it.** The runner classifies a gate that SKIPS
for want of hardware as CI-runnable (`kind` keys on the BUILD TAG; the skip is a RUNTIME decision). The
reviewer accepted it as a real hole and did not gate it. Re-verified unchanged at this HEAD; exposure is
still zero, because all three reachable gates (`G-L23b/c/d`) are already in `MISSING`.

## Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing.** `G0.3m` is the sharpest gate this loop has handed me: it observes output and dictates no code
shape, its arm 2 and arm 3 controls between them ruled out the two wrong fixes (byte-equality, and bare
arity) before I could write either, and §1c's decision *not* to assert whether arm 1's reddened gate also
reaches `MISSING` is what let me ship the fail-safe direction without guessing at a winner. The one thing I
would have wanted and did not have — which granularity "exactly one gate" means — was already ruled in
`REVIEW-24MUT-P12-gate.md` §4 in answer to `H-r20-2`, and the ruling is what §2's `%%/*` implements.
