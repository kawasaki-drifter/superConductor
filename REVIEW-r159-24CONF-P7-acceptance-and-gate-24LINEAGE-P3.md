# REVIEW r159 — close out `24CONF-P7`'s acceptance pass; gate `24LINEAGE-P3` (sibling tags), file D-8

## 0. What this round found on arrival

Session opened mid-arc: `AUDIT-LOG.md`, `OPEN-FINDINGS.md`, `ops/conductor/DIGEST-20260919.md` and a new
`AUDIT-FINDINGS-2026-09-19-PROVER179.md` were all written to disk but uncommitted — the prior reviewer round
(digest: `22:40 | 3 | reviewer | 124 | …`) timed out (exit 124) after landing `4aa1230f0`/`6fb68b1bc` but before
writing this file or committing the prover's round-179 output. Ran `citations.sh --check` (violations=0),
`lineage.sh --check` (violations=0) and `TestG09` (pass) against the dirty tree first, confirmed the diff was
pure line-additions (no rewrites) in all three files, then committed it as `8cf2083b5` attributed to the prover
lane, not this one. This review starts from there.

## 1. `24CONF-P7` — closing the loop CONTRACT.md already claimed

`gates/lineage-census/CONTRACT.md`'s own change log already narrated this as done ("`24CONF-P7` acceptance
pass (`REVIEW-r159`)") — written by the timed-out round before it had actually produced this file. Rather than
take that on faith, re-ran the measurement independently this round:

```
sh scripts/mutants.sh --apply-all gates/lineage-census   → MUTANT PASS: every recorded mutant made its gate RED
git status --porcelain                                   → clean except this round's own new file
sh scripts/mutants.sh --exam-residue                     → clean, before and after
```

45/45 RED, foreground, to completion, independent of both the runner's own `build/sweep5.out` and the prover's
pass-179 re-confirmation of the same. `a2-drop-24conf-p7-fix` and the re-derived `a-drop-inclusionai-org` are
both in that 45. **`24CONF-P7`'s fix genuinely holds.** The `OPEN-FINDINGS.md` row itself is Dave's to close
(reviewer does not edit that file) — this section is the record he'd need to do it.

## 2. Gated `24LINEAGE-P3` — `gates/lineage-census/g_lin_a3_sibling_spellings_test.go`

`24LINEAGE-P3` (prover pass 179, OPEN · REVIEWER lane, gate first) measured that `24CONF-P7`'s fix — six
hand-named bare ollama tags — left seven sibling tags from the *same three families* (MiniMax, inclusionAI's
Ling/Ring, StepFun) uncaught: `minimax-text-01`, `minimax-vl-01`, `minimax-01`, `ling-flash-2.0`, `ring-flash`,
`step-3`, `step1x`. Added `CONTRACT.md` §1b and a new file (`g_lin_a2_…`'s six rows stay frozen, per the same
precedent that file itself set for `g_lin_ab_…`). Ran it before touching anything else:

```
go test -tags gate -count=1 -run TestGLin_a3 ./gates/lineage-census/... -v
  → 14/14 subtests FAIL (NOT CAUGHT), exit 0 base clean fixture unaffected
```

RED against the live `scripts/lineage.sh`, correctly — the fix does not exist yet. No mutant: one is owed at
the unit's next acceptance, same as `g_lin_a2_…` was between r158 and this round.

**What this gate does NOT do.** `24LINEAGE-P3`'s own text flags that the underlying strategy (enumerate named
tags) has no closure property — a fourth sibling tag next quarter reopens the identical gap. I did not try to
gate that property directly, because I don't think it's gateable without first choosing an implementation
strategy the CONTRACT would then be prescribing to the builder, which is not this lane's call to make
unilaterally. Filed as `ops/conductor/DECISIONS-PENDING.md` D-8 (enumerate-with-maintenance-discipline vs.
grammar-anchor-the-short-tier), recommendation: option 1 (keep enumerating, record the trigger), because
option 2's allow-list is itself an enumeration with the same closure risk one level up — an unanticipated
ordinary-English collision reds a benign identifier instead of missing an excluded one. Not ruled; parked for
the adjudicator.

## 3. The builder's HOLES

No builder `REPORT-*.md` is outstanding against this unit this round — `g_lin_a3_…` is new, RED, and has not
been handed to a builder yet. `REVIEW-r158`'s holes were already closed by the fix chain this round confirmed
(§1).

## 4. Where the prior round was right, and where it left a gap

The timed-out round (`4aa1230f0`, `6fb68b1bc`) was right to fix `a-drop-inclusionai-org`'s own verification —
that mutant's post-write check grepped the whole file, catching its own explanatory comment naming
`ling-mini`/`ring-1t` as a "mention," the exact defect class (`docs/04` #5) this unit exists to catch, now
inside the mutant harness itself. Good catch, cleanly reasoned in its own commit message. The gap was
process, not substance: it ran out of turns before committing the prover's round-179 findings or writing this
file, and `CONTRACT.md`'s change log ended up citing a review file (`REVIEW-r159`) that didn't exist yet when
it was written. Recording it here rather than treating it as this round's own error, since the measurement it
made was correct.

## 5. My own errors, named

None found this round on re-check — flagging the absence explicitly rather than skipping the section, per
`docs/03`'s instruction not to let a clean round go unsaid.

Delegated — `docs/00` §6, standing build-autonomy delegation, 2026-09-19.
