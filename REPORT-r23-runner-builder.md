# REPORT — builder r23: `24MUT-P14` arm A built, `G0.3p` 2/2

*Every figure below was produced by a command in §7, on a COMMITTED tree. Where a number is a delta, both
sides were measured — the pre side is a clone at `6d1d8fcc`, not a memory of the last round's report.*

---

## 1. What I built

**One function, `run_pattern_heads`, and one line of `verify_coverage` composed through it.**

`run_pattern_heads` rewrites a `go test -run` pattern as **the set of top-level test names it selects**:
every top-level alternative reduced to its own first `/`-segment, the segments re-joined with `|`.

```
A/whole|B -> A|B      B|A/whole -> B|A      A/whole -> A      A|B -> A|B      A(x|y)/z|B -> A(x|y)|B
```

It is the decomposition `alternatives_resolve_to_one` was already performing one alternative at a time; it is
now named once and both halves of the rule use it. The per-gate loop's pattern is composed through it:

```sh
p="$(run_pattern_heads "$(head -1 "${gf}")")"
printf '%s\n' "${t}" | grep -Eq "${p%%/*}" || continue      # ← byte-identical, deliberately
```

**The deciding line is untouched, to the byte.** It is the verbatim anchor of
`gates/D0/mutants/g03i2-any-mutant-covers-any-gate.sh` (a whole-file `grep -cF … -ne 1`, eight-space indent
included), and `REVIEW-r22-accept.md` §8 offered to pay for its rot. It costs nothing, because the
decomposition belongs one line UP: this is r21's accepted shape — **guard beside the line, not instead of
it** — applied a second time and for the second reason r21 gave, which is that a rule that REPLACES a
mutated line makes that line's mutant vacuous rather than rotted, and a vacuous mutant is silent.

## 2. `${p%%/*}` on that line is now the identity, and I did not leave a reader to discover it

Every head is `${alternative%%/*}`, so no head can contain a `/`, so the cut is inert. **That is a claim, so
it was measured rather than argued** — over every `.gate` file in the tree:

```
446 patterns · run_pattern_heads output where ${p%%/*} != p:  0
```

The comment on the line says the operator is inert, says why it is still written there (the anchor), and says
what to do if a later round touches the line anyway: **delete the cut with it — an operator kept only for an
anchor must not outlive the anchor.** `docs/04`: a line that reads as if it were still deciding something is
the defect, and I would rather ship an inert operator with a note than a rotted mutant.

`run_pattern_heads` was **proven to bite before it was trusted** (the standing rule), eleven inputs, each read:

```
A/whole|B -> <A|B>        B|A/whole -> <B|A>          A/whole -> <A>          A|B -> <A|B>
A -> <A>                  A/b/c|D/e -> <A|D>          A(x|y)/z|B -> <A(x|y)|B>
A[b|c]/d -> <A[b|c]>      "" -> <>                    Top/sub|Other/sub -> <Top|Other>
A\|B/c -> <A\|B>
```

— so the group, the bracket expression and the escaped `|` all survive the split, because the split is
`top_alternatives` and nothing new.

## 3. The gate, before and after

Reproduced verbatim before touching anything, which is the only reason the green below means something:

| | before | after |
|---|---|---|
| `G0.3p` arm 1 (`A/whole\|B`, one mutant reddening both) | `MISSING mutants for: TestG95_LeftGreenByTheMutant`, no covered line | PASS |
| `G0.3p` arm 1, the `--apply-all` half | already GREEN | still GREEN |
| `G0.3p` arm 2 (order control) | `A/whole\|B` → MISSING · `B\|A/whole` → **covered** | PASS, both spellings identical |

Arm 2's *before* is the sharp one and it is worth restating: the two spellings of one claim reached opposite
verdicts, and the covered one was the one the pattern's leading alternative made accidentally right.

## 4. Predicted mutant casualties, written in `TODO-r23` §3 BEFORE the fix, measured after

This is r19's rule and it is the reason the section exists. I predicted **zero** casualties: `g03i2` anchors
the deciding line (byte-identical), `g03m2` anchors the pre-pass's `grep -Ec`, and `g03m`/`g03m3`/`g03n`/
`g03n2` all anchor `alternatives_resolve_to_one` or the pre-pass — none of which this fix touches.

**Measured: `sh scripts/mutants.sh --apply-all gates/D0` → 63/63 RED, RC=0**, `g03i2` among them:

```
g03i2-any-mutant-covers-any-gate.sh:  RED  (gate TestG03i2_AGateNamedByNoMutantReachesMissingOnThePerGateRoute …)
g03m-drop-the-undeclared-guard.sh:    RED       g03m2-byte-equality-instead-of-a-match.sh:  RED
g03m3-one-claim-per-pattern.sh:       RED       g03n-empty-gate-certifies-the-unit.sh:      RED
g03n2-refuse-every-declared-pattern.sh: RED
```

Prediction and measurement agree. **`g03i2` in particular is not merely applying — it is RED**, which is the
distinction `--verify-applies` cannot make and the reason the whole pass was run rather than the sweep.

## 5. The one figure this project diffs between rounds did not move, and the set was diffed

My own census first, because the prediction depends on it:

```
find gates -name '*.gate' | head -1 each:   446 total · 13 carry `/` · 1 carries `|` · 0 carry BOTH
```

**Zero live `.gate` files have both features, so the fix is a no-op on the entire tree as it stands** — that
was the prediction. Measured on both sides:

```
just mutants (post, b89f81e6)   41 MISSING · 445 swept · 0 ROTTED · 0 REFUSING
just mutants (pre,  6d1d8fcc)   41 MISSING · 445 swept
diff  pre-MISSING  post-MISSING            → IDENTICAL, gate for gate
diff  pre-MISSING-LINES  post-MISSING-LINES → IDENTICAL, line for line, per unit
```

The `does NOT name a single gate` diagnostic fires **zero** times tree-wide, unchanged.

`just gates`: **52 ok / 1 FAIL** — the A03 ledger alone, at its recorded **14**, listed symbol for symbol in
`/tmp/r23-just-gates.txt` and unchanged. The `gates/D0` package is green (`ok 207.678s`, the full exam).

## 6. What I did not do, and why — read this before the mutant pass

- **`apply_one:1193` is a THIRD site with the same split decomposition and I left it.** See `## HOLES`
  `H-r23-1` — measured, `--apply` calls a pattern `go test -run` resolves perfectly well a runner error
  (rc 4). It is not named by `24MUT-P14`, `G0.3p` does not observe it, and a behaviour change to the tier
  classifier with no gate on it is the thing `REVIEW-r22-accept.md` §4 credited me for refusing last round.
  **The consequence I first reasoned for it was wrong and the measurement said so** — the pre-pass refuses
  that input by name before any verdict — and the hole's honest residual is smaller and different.
- **Arm B (`A/nosuchsubtest`) is untouched**, as the reviewer's gate header requires. `run_pattern_heads`
  discards the `/`-tail exactly as both sites already discarded it — but it now discards it in ONE place, so
  whoever takes arm B narrows one function instead of two. `H-r23-2`.
- **I did not hoist the new `awk` fork out of the inner loop**, and it costs ~40% of the coverage step
  (`H-r23-3` has the four timings and the tree-wide bound: ≈16s). The hoist is real and I say what it is;
  what it buys is not worth putting a temp-dir lifetime across `verify_coverage`'s three return paths.

## For the mutant pass — the shapes I believe are the honest ones

Not gate-writing, and not a request: the reviewer chooses. Recording them because I know what I predicted.

1. **`run_pattern_heads` returns its argument unchanged** (`printf '%s\n' "${rph_pat}"`). That is the pre-fix
   behaviour exactly, and it must red `G0.3p` **both arms** and leave `G0.3m` 3/3 green — the "reconciliation
   downwards" control is arm 1's `--apply-all` half, which stays green under it.
2. **The join drops every alternative but the first** (`rph_first` never cleared, so `rph_out` keeps the last
   head instead of accumulating, or the loop `break`s). Reds arm 1; arm 2 too. This is the mutation a reader
   reaches for when they think "a pattern names one gate", and it is the arity rule the contract refused.
3. **`%%/*` applied to the JOINED result instead of per alternative** (`rph_out="${rph_out%%/*}"` after the
   loop). Reds arm 1, leaves arm 2's second spelling green — the word-order defect, re-created exactly.
4. Careful with a mutant on the residual `${p%%/*}` at the deciding line: **after this fix it is provably a
   no-op** (§2, 446/446), so mutating it alone is VACUOUS, not RED — silent, and only `--apply` would see it.
   It is the one place in this change where a plausible mutant would certify nothing.

## 7. The exact commands

```sh
git symbolic-ref --short HEAD                                        # main
go test -tags gate -count=1 -run 'TestG03p' ./gates/D0/ -v           # BEFORE: 2/2 FAIL, output read
# the 11-input probe: the two functions extracted with sed, run standalone
sed -n '/^top_alternatives() {/,/^}/p'   scripts/mutants.sh > /tmp/rph-probe.sh
sed -n '/^run_pattern_heads() {/,/^}/p'  scripts/mutants.sh >> /tmp/rph-probe.sh
sh -n scripts/mutants.sh
go test -tags gate -count=1 -run 'TestG03p' ./gates/D0/ -v           # AFTER: 2/2 PASS
git commit                                                            # b89f81e6 — COMMIT BEFORE THE SWEEPS
go test -tags gate -count=1 ./gates/D0/                              # ok 207.678s
sh scripts/mutants.sh --apply-all gates/D0                           # 63/63 RED, RC=0
just gates                                                           # 52 ok / 1 FAIL (A03 = 14)
just mutants                                                         # 41 MISSING, 445 swept, 0 ROTTED
git clone -q . /tmp/scd-r23-pre && git -C /tmp/scd-r23-pre checkout -q 6d1d8fcc
(cd /tmp/scd-r23-pre && just mutants)                                # 41 MISSING, 445 swept
diff /tmp/r23-missing-pre.txt /tmp/r23-missing-post.txt              # IDENTICAL
time sh scripts/mutants.sh --verify-coverage gates/D0                # POST 27.25s / 27.13s
(cd /tmp/scd-r23-pre && time sh scripts/mutants.sh --verify-coverage gates/D0)   # PRE 19.48s / 19.38s
git status --short                                                   # clean of mine, before and after
```

## HOLES

**`H-r23-1` — `apply_one:1193` decomposes a `-run` pattern the old way. I wrote down a consequence I had
REASONED, then measured it, and the measurement cut it down; both halves are below because the surviving
half is still real and the dead half is how I got there.**

`list_pattern="${pattern%%/*}"` classifies a mutant's tier by asking `go test -list` about the first
`/`-segment of the WHOLE pattern — `:868`'s discarded decomposition, at a third site.

**What I measured** (a hand-built scratch unit mirroring `G0.3m`'s fixture, `/tmp/scd-h23-1`, tree clean
after; `.gate` = `ZZZNOSUCH/whole|TestG95_LeftGreenByTheMutant`, one mutant reddening both subjects):

```
go test -tags gate -run 'ZZZNOSUCH/whole|TestG95_LeftGreenByTheMutant'   --- PASS: TestG95_LeftGreenByTheMutant
sh scripts/mutants.sh --apply gates/alpha/mutants/g95-both.sh            GATE DID NOT EXECUTE — the -run
                                                                         pattern … matches no test    RC=4
```

**So `:1193` really does answer the opposite of `go test -run` about byte-identical input** — the pattern
selects a real, declared, top-level gate and the runner calls it a runner error. That is `24MUT-P14`'s own
shape at a site the finding does not name.

**What I had reasoned and what killed it:** I wrote in `TODO-r23` that `verify_coverage` would turn that rc 4
into a silent false rot and hence a MISSING line. It does not, and the reason is the pre-pass landed one
round ago:

```
sh scripts/mutants.sh --verify-coverage gates/alpha    RC=1
  mutants: … the following recorded mutant(s) do NOT name a single gate, so they were credited to NONE
      gates/alpha/mutants/g95-both.gate  ->  ZZZNOSUCH/whole|TestG95_LeftGreenByTheMutant
  MISSING mutants for: TestG95_ReddenedByTheMutant TestG95_LeftGreenByTheMutant
```

A leading alternative that names nothing is refused BY NAME, loudly, before the decision — `24MUT-P12`'s own
fix standing in front of this hole by accident. **And that is also the bound on `:1193`: to reach the rc 4
the whole-pattern head must name no test, and the pre-pass refuses every `.gate` whose alternatives do not
each resolve to exactly one DECLARED gate, so the input that triggers it is an input the coverage route has
already rejected out loud.**

**The residual that survives, and it is NOT the same thing — derived from the code, not measured, and
labelled so:** a mutant whose alternatives all resolve fine still has its TIER decided by the first
alternative alone. `A/whole|B` with `A` in a `livegate` file and `B` deterministic classifies as `livegate`
and is DEFERRED by `--apply-all` in CI mode, so the deterministic half is never certified. That needs a
livegate scratch to measure and I did not build one.

**Exposure today: 0 of 446** (no live `.gate` carries both `/` and `|`). Not fixed here: `24MUT-P14` names
`:868` and the pre-pass, `G0.3p` does not observe `:1193`, and I am not landing an unobserved behaviour
change in this scanner — `24MUT-P6` reached a third round because two fixes to it landed ungated.
`run_pattern_heads` is the function it would use and is written to be reused.

**`H-r23-2` — the `/`-tail is still a claim nothing checks (`24MUT-P14` arm B), and my fix discards it in one
place instead of two.** `A/nosuchsubtest` reads COVERED on both automated routes and VACUOUS under `--apply`.
The reviewer left arm B ungated deliberately (`G0.3p`'s header: the honest fixes disagree about the shape).
I neither closed nor widened it — the tail was already discarded by `:868` and by the pre-pass — but the
discard now happens inside `run_pattern_heads`, so the site to narrow is one function. Recorded so that
"the decomposition was unified" is not read as "the tail was handled".

**`H-r23-3` — the new fork costs ~40% of the coverage step, measured, and I left it.** Two runs each side,
stable to 0.15s: `--verify-coverage gates/D0` POST **27.25s / 27.13s**, PRE **19.48s / 19.38s**. `gates/D0`
is 3024 of the tree's 6430 (gate × recorded-mutant) pairs, so the tree-wide cost is **≈16s** on a target
that runs for minutes. The hoist that removes it entirely: the pre-pass already walks every `.gate` in the
unit once and could carry the composed pattern forward in a temp dir, making the inner loop's read cost
exactly what today's `head -1` costs. It puts a temp-dir lifetime across `verify_coverage`'s three return
paths — including the `return 2` refusal — which is a new way for the instrument to leak or skip its own
cleanup. **Recorded with the figures so the next reader decides from a number rather than from my judgement.**

**`H-r23-4` — the census disagreement from r21 is still live and my number is the third one.** `find gates
-name '*.gate'` gives me **446**; the runner's walk does not reach `gates/antipattern`, which holds five
gates in `antipattern_test.go` and is outside all three of the globs `H-r21-3` named. My 446 is the whole
tree including that orphan, and it is the right denominator for "could any live file hit this defect" — it
is not the runner's population. **`H-r21-3` (r21, still open, and not mine to close): whoever takes
`24MUT-P13` widens `enumerable_or_refuse`, `verify_coverage`'s per-gate loop and the pre-pass union
together or not at all.** I did not add a fourth glob: `run_pattern_heads` is called from inside the
existing loop and walks nothing.

**`H-r23-5` — `gates/D0/g03_mutant_runner_test.go` is still not gofmt'd** (`REVIEW-r22-accept.md` §5, the
reviewer's own recorded non-repair, since `ee0a5262`). It is a gate file, so it is not mine to touch, and I
did not. Restated only so it is not lost between two rounds that each decided not to act on it.
