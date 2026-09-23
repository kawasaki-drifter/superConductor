# REVIEW-r222 — gate `24RETR-P23` (MED): `G-WVP-e`, the numeric-decrease boundary property per sub-pattern

## Phase and priority

Per `ADDENDUM.md` §4: re-checked severity order fresh, not taken from `REVIEW-r221`'s conclusion on its
word. No new HIGH landed since r221 (same HEAD, `3034dfb9a`) and its own investigation of every OPEN HIGH
(`24LINEAGE-P5`, `R3-1-LIVE`/`R3-2`/`R3-4`, `24COND-GATELIVE-1`) is unchanged this round — each remaining
step is still operator-blocked, re-confirmed by reading `AWAITING-OPERATOR.md`/`DECISIONS-PENDING.md`
fresh rather than assumed stale. Two new MED findings exist since r221, both filed by prover pass 197 and
both `OPEN`, `Not yet reviewer-adjudicated`: `24RETR-P23` (`eval/wrongvalue_perturb/perturb.py`, a real
gateable code property) and `24SEAL-P6` (`justfile`'s tripwire selector set / `services/seal/profile.go`'s
missing `obs` lines — a process/wiring gap, not a new assertable Go property; its own "shape of fix" names
either editing `justfile`'s selector list or adding `obs` lines, neither of which is "author a gate" in the
sense this unit's discipline means, since `G-L23k` already exists and is correctly RED). Picked `24RETR-P23`
first: it is the one with an actual gate to author this round.

## What I did

Read `gates/wrongvalue-perturb/CONTRACT.md`, all four existing gate files, and `helpers_test.go` before
touching anything, then read `eval/wrongvalue_perturb/perturb.py` itself — legitimate at this point because
the unit's four original gates are already accepted/frozen (`r219`/`r220`) and reading the implementation
now cannot shape THOSE; the new gate below was designed from the CONTRACT's own stated property
("strictly LESS than the original", `CONTRACT.md:72`, generic across "the same three sub-patterns") and
prover pass 197's independently-reproduced control sweep (`year`/`count` safe, `section` not), not from
reading the buggy line and reverse-engineering a check that merely matches its shape.

Added `gates/wrongvalue-perturb/g_wvp_e_decrease_boundary_test.go` (`G-WVP-e`, `TestGWVPe_
DecreaseStrictlyLessAtBoundaryPerSubPattern`, four subtests: `section` at matched-value 1, `section` at
matched-value 0, `year` at 1900 as a CONTROL, `count` at 10 as a CONTROL). Observes the EFFECT — the
returned `text`'s own number, compared against the original — never the `tag` string or source text.
Amended `CONTRACT.md` with a new `§8` describing the gate and a `§7` change-log row recording the reason
this is a legitimate frozen-gate addition (the acceptance pass's own mutants each targeted a *labelled*
defect the CONTRACT already named; none could have caught an *existing* implementation's untested boundary
— `docs/03` §4's stated exception: a genuine coverage hole the acceptance itself exposed, not the gate
changing shape).

**Result, run twice (once with a bug in my own gate's number-extraction regex, once fixed — recorded
below, not hidden):**

```
CGO_ENABLED=1 go test -tags gate -v ./gates/wrongvalue-perturb/...
  TestGWVPa_AllThreeClassesReachable                                                  PASS  (unchanged)
  TestGWVPb_DecreaseIsActuallyLess                                                    PASS  (unchanged)
  TestGWVPc_EntitySwapsTokenLeavesNumbers                                             PASS  (unchanged)
  TestGWVPd_RepeatedCallsAgree                                                        PASS  (unchanged)
  TestGWVPe_DecreaseStrictlyLessAtBoundaryPerSubPattern/section-at-floor-1             FAIL  (real defect)
  TestGWVPe_DecreaseStrictlyLessAtBoundaryPerSubPattern/section-at-floor-0             FAIL  (real defect)
  TestGWVPe_DecreaseStrictlyLessAtBoundaryPerSubPattern/year-near-minimum              PASS  (control holds)
  TestGWVPe_DecreaseStrictlyLessAtBoundaryPerSubPattern/count-at-minimum-representable  PASS  (control holds)
```

`section-at-floor-1`: `dec.Text` byte-identical to the input claim, tag self-admits `"section 1->1"`.
`section-at-floor-0`: `dec` value `1 >= original 0`, tag self-admits `"section 0->1"` (arithmetically an
*increase*, labelled decrease). Both match `AUDIT-FINDINGS-2026-09-23-PROVER197.md` Finding 1's measured
Python-console output exactly — this is the same property, re-derived mechanically at the exam layer
rather than taken on the prover's word. The two controls (`year`, `count`) stay GREEN, confirming the
defect is specific to `section`'s floor choice, not a shared design flaw across all three sub-patterns —
same conclusion the prover's own control sweep reached, independently re-derived here rather than copied.

**This is NOT an acceptance mutant pass — no mutant is owed for `G-WVP-e` yet.** The gate is RED because
the underlying implementation defect is real and unfixed, the same posture a brand-new unit's gates start
in before the builder lands anything (`gates/README.md`, `docs/03` §2). A mutant pass only applies once a
gate is GREEN against real code; writing one against a RED gate would be asserting a bug fix I did not
make. Next step is builder-lane (fix `perturb.py`'s `section` floor/decrease logic so `G-WVP-e` goes green
without regressing `G-WVP-a`–`d`), then reviewer-lane acceptance mutants for `G-WVP-e` alone, same as any
other gate's first acceptance.

## My own errors, named

My first draft of `G-WVP-e`'s number-extraction helper used `\b\d{2,4}\b` to pull the comparison number out
of both the original and decreased text. That silently failed the `count` control row (`"10"` → `"0"`,
a single digit after the floor-clip) with a `t.Fatalf` naming a helper bug, not a product defect — caught
immediately by actually running the gate before writing anything up, not assumed correct from reading it.
Widened to `\b\d{1,4}\b` and reran; the control row now passes for the right reason (the defect genuinely
does not reach `count`), not because the check couldn't see it.

## Standing checks, this round

```
CGO_ENABLED=1 go test -tags gate -v ./gates/wrongvalue-perturb/...    -> a/b/c/d PASS, e 2/4 FAIL (expected)
sh scripts/citations.sh --check                                        -> violations=0 (cited=376 resolving=371)
sh scripts/lineage.sh --check                                          -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    -> ok
```

## `24SEAL-P6` — not gated this round, reason recorded

`24SEAL-P6`'s own "shape of fix" is either (a) add `TestG_L23k` to `just tripwire`'s `--run` selector set,
or (b) add the three missing `obs` lines for `ClassifyProfileExpiry`/`ParseProfileExpiry`/
`ProvisioningProfileExpiry` (or an honest `UNREACHABLE-PER-ROUND` declaration). `G-L23k` itself already
exists, is correctly written, and is correctly RED — there is no coverage hole in the exam to close here,
the hole is in what the routine `just tripwire` recipe runs and in the seal round's own `obs` bookkeeping.
Neither is "author a new gate" in this unit's sense; (a) is exam-infrastructure (`justfile`) and arguably
reviewer-lane, (b) is `services/seal`-adjacent bookkeeping and likely builder-lane once a lane decides which
of (a)/(b) (or both) is the fix. Left as the next open MED for whichever lane picks it up — naming the
choice rather than picking one myself, since `24SEAL-P6`'s filing explicitly frames (a) as "the structural
fix" and (b) as only "clears the current instance," and choosing between them changes what future
`G-SEPROF`-successor functions must do, which is closer to a CONTRACT decision than a mechanical one.

## Landing this round

Same `D-24` wall every round this cycle has hit: staged just my own new/changed paths
(`gates/wrongvalue-perturb/g_wvp_e_decrease_boundary_test.go`, `gates/wrongvalue-perturb/CONTRACT.md`, this
file) and ran `git commit --` scoped to exactly those three — `guard-bash.sh` refused, verbatim: "this
commit would land a change role reviewer may not make: `ops/conductor/DECISIONS-LOG.md` (decisions-log)",
because the full staged index (not the commit's own pathspec) still carries that file, staged since before
this round started. Identical mechanism to `REVIEW-r220`/`r221`/round 5/round 6. Tried the documented
recovery once (`git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`) to check whether this session's
interactivity changed the outcome — it did not: refused with `"This command requires approval"`, same as
every prior account, before any repo-level rail ran. Did not retry further or route around it (no
`--no-verify`, no hand-editing the index). Left my three paths staged; harmless, byte-identical to the
working tree; waits on `D-24` to land as a real commit like the rest of this cycle's backlog.

## Next

- Builder lane: fix `perturb.py`'s `section` sub-pattern so `numeric-decrease` is strictly less than the
  original at realistic boundary values (`G-WVP-e` names the property; the specific fix — raise the floor,
  change the clipping strategy, or omit the decrease member entirely when no valid decrease exists — is the
  builder's call per `CONTRACT.md`'s own "property, not code" framing).
- `24SEAL-P6`: needs a lane to choose (a) vs (b) before either is buildable/gateable further; not this
  round's call, named above.
- `D-24` still needs the operator's interactive unstage (or the standing allow-list fix) before any of this
  cycle's growing staged backlog — now four rounds deep — lands as real commits.
