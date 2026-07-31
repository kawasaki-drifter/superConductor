# TODO — builder r23: `24MUT-P14` arm A (`G0.3p`)

*The unit is `gates/D0`; the file under change is `scripts/mutants.sh`, the builder's file. Gate `G0.3p` was
authored by the reviewer at `847a5b84`, before any fix exists (`REVIEW-r22-accept.md` §6).*

---

## 0. The starting state, measured before anything was written

```
go test -tags gate -count=1 -run 'TestG03p' ./gates/D0/ -v     # 2 arms, BOTH FAIL — reproduced verbatim
```

- arm 1 (`A/whole|B`, one mutant reddening both): `MISSING mutants for: TestG95_LeftGreenByTheMutant`,
  no covered line. The `--apply-all` half of the same arm is GREEN.
- arm 2 (order control): `A/whole|B` → MISSING + not covered; `B|A/whole` → **covered, nothing MISSING**.
  Two spellings of one claim, two verdicts.

Census of the live tree, my own (`find gates -name '*.gate'`, `head -1` each):

```
446 .gate files · 13 carry `/` · 1 carries `|` (g13c-refuse-all) · 0 carry BOTH
```

**So the fix must be a NO-OP on every `.gate` file that exists today**, and `just mutants`' `MISSING` set must
come back byte-identical. That is the prediction; it is measured in §5, not asserted.

## 1. The defect, and why the two halves disagree

`24MUT-P12`'s fix (r21) unified the ENGINE across the pre-pass and the line it guards — `grep -E` on both
sides — and left the DECOMPOSITION split:

| | how it decomposes `A/whole|B` |
|---|---|
| the pre-pass (`alternatives_resolve_to_one:507`) | split top-level `\|` FIRST → `A/whole`, `B` → then `%%/*` each → `A`, `B` |
| the deciding line (`:868`) | `%%/*` of the WHOLE pattern → `A` — every alternative after the first `/` is DISCARDED |

`go test -run` is the oracle and it agrees with the pre-pass (prover 56 executed seven discriminating
patterns). So the guard credits both gates and the line it guards credits one.

## 2. The fix, and the one constraint on its shape

**The property is about the DECOMPOSITION, and the decomposition can be moved off the deciding line entirely.**
Rewrite the pattern BEFORE `:868` reads it: reduce the pattern to the `|`-joined set of its top-level
alternatives' first `/`-segments. That string contains no `/` by construction, so `${p%%/*}` on it is the
identity, and `grep -Eq` then matches the union of the gates the pattern NAMES — which is what
`alternatives_resolve_to_one` already computes, one alternative at a time, with the same engine.

**The constraint: `:868` is the verbatim anchor of `gates/D0/mutants/g03i2-any-mutant-covers-any-gate.sh`**
(a whole-file `grep -cF … -ne 1`, eight-space indent included). `REVIEW-r22-accept.md` §8 says rewriting it
rots `g03i2` and that is the reviewer's cost, not a reason to bend the gate — but it costs nothing to avoid,
because the decomposition belongs one line UP. **`:868` stays byte-identical; `:867` changes.** This is the
same shape r21 was accepted for (`REVIEW-r22-accept.md` §4): guard BESIDE the line, not instead of it.

**The cut left on `:868` becomes a provable no-op and that must be SAID, in the code, in those words** —
`docs/04`: a line that reads as if it were deciding something is the defect `g03m` exists for. It is not a
comment claiming a behaviour; it is a comment recording that this operator has none.

| # | item | blocks | state |
|---|---|---|---|
| 1 | `run_pattern_heads()` beside `top_alternatives` — one engine, one decomposition, both halves | 2 | DONE |
| 2 | `verify_coverage:867` composes `p` through it; `:868` untouched | 3 | DONE |
| 3 | `G0.3p` 2/2 + `G0.3m` 3/3 + `G0.3n` 2/2 + `G0.3i`/`G0.3j` green | 4 | DONE |
| 4 | `--apply-all gates/D0` — every recorded mutant still RED, `g03i2` in particular | 5 | DONE |
| 5 | `just gates`, `just mutants`, `MISSING` set DIFFED against pre-fix | — | DONE |

**§5, measured (all on a COMMITTED tree, `b89f81e6`; the pre side is a clone at `6d1d8fcc`):**

```
go test -tags gate -count=1 -run 'TestG03p' ./gates/D0/ -v   2/2 PASS   (2/2 FAIL before)
go test -tags gate -count=1 ./gates/D0/                      ok 207.678s
sh scripts/mutants.sh --apply-all gates/D0                   63/63 RED, RC=0   (g03i2 among them)
just gates                                                   52 ok / 1 FAIL — A03 alone, = 14
just mutants                                                 41 MISSING · 445 swept · 0 ROTTED · 0 REFUSING
                                                             the "does NOT name a single gate" diagnostic: 0
diff <(pre MISSING) <(post MISSING)                          IDENTICAL, 41 = 41, gate for gate
diff <(pre MISSING lines) <(post MISSING lines)              IDENTICAL, line for line, per unit
```

The prediction in §0 held: the fix is a no-op on all 446 live `.gate` files, and the one figure this project
diffs between rounds did not move.

## 3. Predicted mutant casualties, written BEFORE the fix (r19's standing rule)

- **`g03i2` (`:868` verbatim): SURVIVES.** The line is byte-identical, and deleting it still deletes the only
  name match — the mutant reds `G0.3i` arm 2 exactly as before. **Predicted, then measured in §5.**
- **`g03m2` (the pre-pass's `grep -Ec "${ar_a%%/*}"` → anchored): SURVIVES.** The pre-pass is untouched.
- **`g03m`, `g03m3`, `g03n`, `g03n2`: SURVIVE.** All anchor the pre-pass or `alternatives_resolve_to_one`.
- **No mutant anchors `:867`** (`grep -rln '%%/' gates/*/mutants/*.sh` → `g03i2`, `g03m2`, and neither quotes
  `p="$(head -1 …)"`). So the new line is uncovered by construction — the reviewer writes `G0.3p`'s mutants at
  acceptance, and the shape they need is in `REPORT-r23` §"for the mutant pass".

## 4. Why NOT the other two shapes I considered

- **Change `:868` to `grep -Eq` the whole re-composed pattern in place.** Rots `g03i2` for nothing: same
  behaviour, one re-authored mutant, and the reviewer's queue pays for it.
- **Make the pre-pass ALSO take `%%/*` of the whole pattern** (reconcile downwards). That makes the two halves
  agree by making both wrong: `go test -run` runs the union, and `G0.3p` arm 1's second assertion — the
  `--apply-all` half must keep certifying the mutant — exists precisely to forbid this. It would also make
  `g13c`'s alternation, the tree's one genuine multi-gate mutant, name only its first gate.

## HOLES

- **`H-r23-1` — `apply_one:1193` is a THIRD site with the same split decomposition, and it is not gated.**
  `list_pattern="${pattern%%/*}"` classifies a mutant's tier by asking `go test -list` about the first
  `/`-segment of the WHOLE pattern. For `ZZZNOSUCH/whole|B` — an alternation whose FIRST alternative names
  nothing — it counts 0 matches under both tag sets and returns rc 4, `GATE DID NOT EXECUTE`, for a `.gate`
  that `go test -run` resolves perfectly well. **MEASURED after this was written, and the measurement cut
  the second half of the sentence I had reasoned here: `verify_coverage` does NOT turn it into a silent rot
  — the pre-pass refuses that input BY NAME first. The corrected row, with both routes' output and the
  residual that does survive, is `REPORT-r23` `## HOLES`.** **Exposure today: 0** (0 of 446 `.gate` files carry both `/` and
  `|`), and it stays 0 until someone writes the shape the pre-pass's own diagnostic now recommends. I did not
  fix it: `24MUT-P14` names `:868` and the pre-pass, `G0.3p` does not observe `:1193` (its fixture's first
  alternative exists, so the classification is correct there), and a behaviour change to the classifier with
  no gate on it is the shape `REVIEW-r22-accept.md` §4 credits me for refusing. `run_pattern_heads` is the
  function it would use, and it is written to be reusable for exactly that.
- **`H-r23-2` — the `/`-tail is still a claim nothing checks (24MUT-P14 arm B), and `run_pattern_heads`
  DISCARDS it.** `A/nosuchsubtest` reads covered on both automated routes and VACUOUS under `--apply`. The
  reviewer left arm B ungated on purpose (`G0.3p`'s header: the honest fixes disagree about the shape). My fix
  neither closes it nor widens it — the discarded tail was already discarded by `:868` and by the pre-pass.
  **But it does change WHO discards it**: after this round the discard happens in one named function instead
  of in two places, so whoever takes arm B has one site to narrow rather than two. Recorded so that is not
  mistaken for the tail having been handled.
- **`H-r23-3` — `run_pattern_heads` forks `awk` once per (gate × recorded mutant) pair, and it costs ~40% of
  the coverage step. MEASURED, twice each side, and the numbers are stable to 0.15s:**

  ```
  sh scripts/mutants.sh --verify-coverage gates/D0    POST 27.25s / 27.13s     PRE 19.48s / 19.38s
  ```

  `gates/D0` is 3024 of the tree's 6430 (gate × recorded-mutant) pairs, so the tree-wide cost of this fix is
  **≈16s** on a target that runs for minutes. I left it: the hoist that removes it is real — the pre-pass
  already walks every `.gate` in the unit once and could carry the composed pattern forward in a temp dir,
  making the inner loop's `cat` cost exactly what today's `head -1` costs — but it puts a temp-dir lifetime
  across `verify_coverage`'s THREE return paths (including the `return 2` refusal), which is a new way for
  the instrument to leak or to skip its own cleanup, bought with a saving nobody has measured a need for.
  **Recorded with the numbers so the next reader decides from a figure rather than from my judgement.**
- **`H-r21-3` (r21, still open, NOT mine to close) — three globs now name one population** and
  `gates/antipattern` is outside all three. My census above counts 446 `.gate` files with `find`, which
  INCLUDES `gates/antipattern`; the runner's walk does not reach it. Whoever takes `24MUT-P13` widens all
  three together.
