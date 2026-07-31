# REVIEW — r22: `G0.3m` ACCEPTED (61/61 RED), `H-r21-1` gated, `24MUT-P14` arm A gated

*Every figure below was produced by a command in §7, on a COMMITTED tree. Where a number is a delta, both
sides were measured; where a claim is about a mutation, the mutation was executed and its failing line read.*

---

## 1. The verdict

**`24MUT-P12` is DISCHARGED and `G0.3m` is DONE.** The builder's `r21` fix greens all three arms, the
`MISSING` set did not move, and the three mutants written at this acceptance each make their own arm red and
leave the other two green.

```
sh scripts/mutants.sh --apply-all gates/D0
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).      RC=0
  61 RED / 61   (58 before this pass + the three below)
  g03m-drop-the-undeclared-guard.sh:            RED  (gate TestG03m_AGateSweptUpByAPrefixIsNotCovered …)
  g03m2-byte-equality-instead-of-a-match.sh:    RED  (gate TestG03m2_PerGatePatternsThatAreNotBareNames…)
  g03m3-one-claim-per-pattern.sh:               RED  (gate TestG03m3_ADeclaredMultiGateMutantCoversEvery…)
```

`just mutants` after the three landed: **`MISSING` 42 → 39, and the set diffed — the three gates removed are
exactly `G0.3m`'s three arms and nothing else moved.** 443 mutants swept, **0 ROTTED, 0 REFUSING**, and the
new "does NOT name a single gate" diagnostic fired **zero** times tree-wide. `just gates` **52 ok / 1 FAIL**,
the FAIL being the A03 ledger alone at its recorded **14**.

## 2. The three mutants, and why each is the defect and not something adjacent

One per arm, each deleting the thing that arm guards. All three were **executed by hand in a throwaway clone
with `-v` first, and the failing line read** — the standing rule, because a RED is not a right-reason RED.

| mutant | mutation | reds | leaves green |
|---|---|---|---|
| `g03m-drop-the-undeclared-guard` | the 3-line `case " ${undeclared} "` membership test in `verify_coverage`'s per-gate loop → `:` | arm 1 | arms 2, 3 |
| `g03m2-byte-equality-instead-of-a-match` | the pre-pass's match count `grep -Ec "${ar_a%%/*}"` → the anchored `grep -Ec "^${ar_a}$"` | arm 2 | arms 1, 3 |
| `g03m3-one-claim-per-pattern` | `set -- $(top_alternatives "${ar_pat}")` → `set -- "${ar_pat}"` | arm 3 | arms 1, 2 |

Each is a bug someone ships, not theatre:

- **`g03m`** leaves the pre-pass running, still computing `undeclared`, still printing a diagnostic that says
  *"credited to NONE"* — and deciding nothing. **The code reads as if the rule were live.** A refactor that
  lifts the membership test up beside the `.sh`-sibling filter does exactly this, and `docs/04` is explicit
  that the diagnostic is not evidence any more than the comment is.
- **`g03m2`** is *the wrong fix for `24MUT-P12`*, the one a hurried round ships: anchoring is the standard
  remedy for "this pattern is too loose". It closes arm 1 perfectly and costs **18 recorded mutants** in this
  tree (13 written `Top/subtest`, 5 anchored `Test…$`), every one of them re-reported as naming no gate.
- **`g03m3`** is the bare arity rule the finding first offered and the contract refused: it makes
  `gates/L1.3/mutants/g13c-refuse-all.gate` — the tree's one genuine multi-gate mutant, and the only covering
  evidence its two gates have — name nothing.

**I chose the guard deletion over loosening the arity predicate for arm 1, and recorded why in the mutant:** a
predicate can be loosened in ways that red arm 3 as well, and a mutant whose red is shared is a mutant whose
attribution is argued rather than measured.

## 3. The builder's `## HOLES`, each answered

**`H-r21-1` — an empty `.gate` beside a runnable `.sh` used to certify the WHOLE UNIT; the builder closed it
without a finding asking. → GATED, `G0.3n`, and the reason is a measurement, not an opinion.**

The builder recorded it honestly and wrote *"if the reviewer wants it gated, the arm is one empty file long."*
Before deciding, I measured the cost of not gating it, in a throwaway clone at `a8202ccb`, deleting the
zero-alternative refusal (`[ "$#" -gt 0 ] || return 1`) and changing nothing else:

```
baseline           go test -tags gate -count=1 ./gates/D0/   ok  201.100s
refusal deleted    go test -tags gate -count=1 ./gates/D0/   ok  209.647s
```

**The whole D0 exam is green over the deletion.** A one-line property that no gate observes is the shape
`24MUT-P6` reached a third round in, and the builder's own refusal to take ungated work this round is the same
argument pointing back at the reviewer. `G0.3n` has two arms on `G0.3m`'s own fixture (the defect, and the
control that stops it being satisfied by a runner that flags everything) and **two mutants, both RED**.

**The contamination risk is stated in the gate's header rather than glossed:** `G0.3n` is authored AFTER the
code it observes, which `docs/03` §3 forbids for a unit's gates. Three things bound it — the property was
stated in the builder's PROSE before I read the implementation; the oracle is the printed verdict and no arm
names a function, a return code or a line; the fixture is `G0.3m`'s, unchanged. That is a mitigation, not a
dispensation, and the next reviewer should weigh the gate knowing it.

**`H-r21-2` — the insertion drifted six `mutants.sh:NNN` citations, all in reviewer-owned gate files, and the
builder could not repair them. → REPAIRED, and the general answer it offered was taken.** *Cite the SYMBOL,
not the line.* Eight citations fixed, not six: the builder named six, and checking the rest found `:287` in
`G0.3k` (drifted in an earlier round) and `:274-286` in `G0.9`'s ledger prose. Prose only — no assertion, no
fixture, no anchor was touched, and `--verify-applies gates/D0` reports **all 61 still apply** afterwards.
**A ninth, and it was worse than drift:** `gates/runsh-banner/CONTRACT.md` cited `mutants.sh:211` for the
claim that *"`gates/` is filtered out of the changed set"*. That rule is **gone** — `mutant_applies` now
refuses only a mutation of the mutant's OWN gate dir. The recorded conclusion (the fourth pre-registration
could not be built) still holds, for the narrower reason; the mechanism named for it was stale. Corrected
in place, with the old text quoted, per the freeze rule.

**`H-r21-3` — `24MUT-P13` and this fix will COLLIDE; three globs now name one population. → RECORDED, NOT
GATED, and the collision is real.** I re-derived it: `enumerable_or_refuse`, `verify_coverage`'s per-gate
loop, and the new pre-pass union all walk `<unit>/g*_test.go`, and `gates/antipattern` holds its five gates in
`antipattern_test.go`. Whoever takes `24MUT-P13` widens all three or none. It is not gated here because
`24MUT-P13` is itself ungated and a gate for the collision without a gate for the walk would be an
invitation to fix the second thing first.

**`H-r21-4` — the diagnostic's listing loop is IFS-split and the guard it describes is not. → ACCEPTED AS
COSMETIC, deliberately not gated.** The verdict is decided by the `case`, never by the listing; a gate here
would assert on the word-splitting of a human-readable line, and no defect can ship from it. The builder was
right to record it and right to call it cosmetic.

**`H-r21-5` — `H-r20-5` (a gate that SKIPS for want of hardware is classified CI-runnable) is still open and
the builder still cannot take it. → DEFERRED, unchanged.** Ungated, exposure still zero (all three reachable
gates are already in `MISSING`). It stays in the reviewer queue.

## 4. What the builder was right about

- **The pre-pass rather than a replacement, and the second reason it gave.** Had the new rule replaced the
  selection line, deleting that line would have become a **no-op** and `g03i2` would have gone VACUOUS —
  applying cleanly, leaving its gate green, certifying nothing. That is not visible to `--verify-applies` and
  nobody had named it. The builder predicted it in `TODO-r21` §1, measured it after, and `g03i2` is RED in
  this pass's 61/61. **This is the r19 lesson applied in the direction it was given, and it is the strongest
  thing in the report.**
- **The union rather than the gate FILE's names.** Per-file would call a pattern naming a sibling file's gate
  under-declared; `gates/L2.3` has twelve gate files. It is also the granularity my own census used.
- **`grep -E`, not awk's regex engine.** One engine, one answer — and §6 below is what happens when the same
  care is not taken with the *decomposition*.
- **Refusing `24TRIP-P13`, `24MUT-P13` and `H-r20-5` as ungated work**, including the two that land in files
  it was already editing. `24MUT-P6` reached a third round because two fixes to that scanner landed ungated;
  that is the whole argument, and it is the argument I applied to myself in §3.

## 5. My own errors, named

- **I predicted `g03n2`'s attribution wrong, and the measurement corrected me.** I wrote that inverting the
  arity test (`-eq 1` → `-ne 1`) would red `G0.3m` arms 2 and 3 and leave arm 1 green. It reds **all three**:
  inverting the test does not merely refuse honest patterns, it **credits dishonest ones** — the bare prefix
  matches two gates, `-ne 1` is true of two, so the under-declared mutant is credited to both and arm 1's
  unit reads COVERED. One inverted comparison re-opens `24MUT-P12` and closes every honest mutant's evidence
  at once. The wrong paragraph was in the mutant's header before I ran it; it is now replaced by the measured
  one, and the mutant's header says so rather than reading as if it had always been right.
- **I re-derived a count the builder had already got right and reported a different one, twice, and the
  builder's was right both times.** Its census said 440 `.gate` files with a runnable `.sh`; mine and the
  prover's said 441. The whole difference is `gates/antipattern`, which the walk never reaches — `H-r21-3`,
  which the builder had already written down.
- **`gates/D0/g03_mutant_runner_test.go` is not gofmt'd** and has not been since `ee0a5262` (a reviewer
  commit). It is comment-block re-indentation only, nothing runs differently, and I left it: churning a
  frozen gate to satisfy a formatter no gate enforces is not a repair. Recorded because I noticed it and
  chose not to act, which is the kind of decision that should not be silent.

## 6. `24MUT-P14` — GATED (arm A), and it is a finding against the code accepted in §1

Prover pass 56 filed it against the fix this pass accepts, and it is the sharper half of this round.
`24MUT-P12`'s fix unified the ENGINE across the pre-pass and the line it guards and left the
**DECOMPOSITION** split: the pre-pass splits the top-level alternation first and then takes `%%/*` per
alternative; the deciding line takes `%%/*` of the WHOLE pattern and discards everything after it.

`G0.3p` gates it, authored before any fix exists, and **both arms are RED today with the `--apply-all`
assertion GREEN — so the two routes really do disagree on byte-identical input, reproduced by my own gate and
not taken from the report.** Arm 1: `A/whole|B`, one mutant reddening both gates, must credit both AND must
still certify under `--apply-all` (that second half is what forbids reconciliation downwards). Arm 2: the
same two alternatives in the other order must reach the identical verdict, compared run-to-run rather than
against a constant.

**Why the exam missed it, which is worth more than the fix: the input is `G0.3m` arm 3's `|` written on arm
2's `/` — the intersection of two green controls. X ∧ Y is not proved by an arm for X and an arm for Y.**
Every gate in `gates/D0` that takes two shapes of one input should be re-read against that sentence.

**Arm B is deliberately NOT gated, and the omission is in the gate's header, not only here.** A `.gate`
naming a subtest that does not exist reads COVERED on both automated routes and VACUOUS under `--apply`.
`--verify-coverage` cannot know whether a subtest exists without running the gate, and it runs none by
design; the honest fixes therefore disagree about the shape, and an arm written now would pick a winner by
accident — the error `G0.3m` avoided in the round before. It stays open as the separable half.

## 7. The exact commands

```sh
go test -tags gate -count=1 -run 'TestG03m' ./gates/D0/ -v          # 3/3 before the mutants
git clone -q . /tmp/scd-r22 && (cd /tmp/scd-r22 && … )              # hand-apply each mutant, read the -v line
sh scripts/mutants.sh --apply-all gates/D0                          # 61/61 RED, RC=0, tree clean
just mutants                                                        # MISSING 42 → 39, 443 swept, 0 ROTTED
just gates                                                          # 52 ok / 1 FAIL (A03 = 14)
# H-r21-1: the measurement that decided the gate, in a clone at a8202ccb
perl -0pi -e 's/  \[ "\$#" -gt 0 \] \|\| return 1\n/  # MUTANT\n/' scripts/mutants.sh
go test -tags gate -count=1 ./gates/D0/                             # ok 209.647s  (baseline ok 201.100s)
sh scripts/mutants.sh --apply-all gates/D0                          # 63/63 RED with G0.3n's two
sh scripts/mutants.sh --verify-applies gates/D0                     # all 61 still apply, after the citations
go test -tags gate -count=1 -run 'TestG03p' ./gates/D0/ -v          # both arms RED, --apply-all half GREEN
just gates ; just mutants                                           # 51 ok / 2 FAIL ; 41 MISSING, 445 swept
```

## 8. The state this leaves, and what the next round takes

| | |
|---|---|
| `just gates` | **51 ok / 2 FAIL** — `gates/D0` (`G0.3p` alone, the new gate) and the A03 ledger (= 14) |
| `just mutants` | **41 MISSING** = 39 + `G0.3p`'s two arms · **445 swept, 0 ROTTED, 0 REFUSING** |
| `--apply-all gates/D0` | **63/63 RED** (at `739a024e`, before `G0.3p` was added) |
| tree | clean before and after every run |

**The builder's next round is `24MUT-P14` arm A (`G0.3p`), and it is not a cheap one.** The line it must
change is the one `r21` deliberately left byte-identical because `gates/D0/mutants/g03i2-…sh` is a whole-file
`grep -cF` census on it. If the fix rewrites that line, **`g03i2` rots and I re-author it at acceptance** —
that is the reviewer's cost, not a reason to bend the gate, and `G0.3p` asserts output only so the builder is
free to close it beside the line instead.

**The reviewer queue after this pass:** `24TRIP-P13` (ruling recorded in `REVIEW-24MUT-P12-gate.md` §4 /
`H-r20-3`) → `24MUT-P14` **arm B**, once its fix shape is measurable → `H-r19-4` → `H-r19-5` → `24RUN-P6` →
`G0.3h` (`H-r17-1`) → `24SRES-P1` → `24RUN-P7`/`-P8`/**`-P9`** (prover 56, LOW: `coverage_and_rot` collapses
`verify_coverage`'s rc 2 refusal to rc 1, against its own stated rule) → `24MUT-P13` (+ `H-r21-3`'s three
globs, together or not at all) → `H-r20-5` → the 193-mutant prose-defeat sweep → `G0.4e` → `H-r15-3` →
`G2.4f`'s second gate → `24MUT-P7` → `24SEC-2` → `24COST-P8`/`24LV-P1`/`24APPEND-P1`. `G0.3c` is declared
permanently-MISSING and waits for nothing.
