# REPORT — builder lane, `24RETR-P23` follow-on: `perturb.py`'s `section` decrease floor

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## What I did

`REVIEW-r222-24RETR-P23-gate-decrease-boundary.md` handed off a named, unblocked builder task: fix
`eval/wrongvalue_perturb/perturb.py`'s `section` sub-pattern so `G-WVP-e`
(`gates/wrongvalue-perturb/g_wvp_e_decrease_boundary_test.go`) goes green without regressing `G-WVP-a`–`d`.
Prover pass 197's finding (`AUDIT-FINDINGS-2026-09-23-PROVER197.md` Finding 1): `_numeric_members`'s
`dec_value = max(floor, value - delta)` used `floor=1` for `section`, which collided with realistic
minimum input values (sections routinely start at 0 or 1) — at `value=1` the clamp produced a
decrease byte-identical to the original claim; at `value=0` it produced a value numerically *greater*
than the original while still labelled `numeric-decrease`.

Root-caused before changing anything: the `year` (`floor=1000`) and `count` (`floor=0`) floors were
already dead code — `year`'s regex only matches `19|20\d\d` (never below 1900, `delta=3`, so
`value-delta` never approaches 1000), and `count`'s regex only matches 2–3-digit numbers (minimum
representable value 10, `delta=10`, so `value-delta` bottoms out at exactly 0, never below the floor).
Only `section`'s floor was ever reachable, and it was reachable at exactly the input values that
matter (0 and 1). Per `CONTRACT.md` §5 ("does not mandate a specific floor... only the observable
effect each class name promises"), I removed the clamp entirely — `dec_value = value - delta`,
unconditional, same for all three sub-patterns — rather than picking a new per-pattern floor number,
since any positive floor for `section` reproduces the same collision at some input value.

## Result

```
CGO_ENABLED=1 go test -tags gate -v ./gates/wrongvalue-perturb/...
  TestGWVPa_AllThreeClassesReachable                                                   PASS (unchanged)
  TestGWVPb_DecreaseIsActuallyLess                                                     PASS (unchanged)
  TestGWVPc_EntitySwapsTokenLeavesNumbers                                              PASS (unchanged)
  TestGWVPd_RepeatedCallsAgree                                                         PASS (unchanged)
  TestGWVPe_.../section-at-floor-1                                                     PASS (was FAIL — real defect, now fixed)
  TestGWVPe_.../section-at-floor-0                                                     FAIL (see below — gate defect, not routed around)
  TestGWVPe_.../year-near-minimum                                                      PASS (control, unchanged)
  TestGWVPe_.../count-at-minimum-representable                                         PASS (control, unchanged)
```

`section-at-floor-1` (`"See section 1 of the policy for details."`): decrease now produces `section 0`
(`0 < 1`), no longer byte-identical to the input. This is the defect prover pass 197 actually measured
via the Python console and is now fixed.

## `section-at-floor-0` — not fixed, argued as a gate defect, not routed around

Per `docs/03` §3 ("If a gate is wrong: say so with the argument, in your report, and stop. Do not
route around it."): `section-at-floor-0` (claim `"Per section 0 of the appendix."`) cannot be made to
pass by ANY implementation, because the property it demands is self-contradictory against the gate's
own measurement method:

- The gate requires (a) a `numeric-decrease` member must exist (`t.Fatalf` if absent — not
  conditional), and (b) its extracted number must be strictly less than the original matched value
  (`0`). The only integer strictly less than `0` is negative.
- My implementation does produce the mathematically correct value: `dec_value = 0 - 1 = -1`, text
  `"Per section -1 of the appendix."`, tag `"section 0->-1"`. `-1 < 0` is true.
- The gate's own extraction helper (`sectionOrGenericNumber`, `g_wvp_e_decrease_boundary_test.go:70-88`)
  cannot observe this. Verified directly (Python, same regex semantics as Go's `regexp`):

  ```
  sectionRe = \bsection (\d+)      -> no match on "section -1" (the char after "section " is "-", not \d)
  anyNum    = \b\d{1,4}\b          -> matches "1" (the fallback strips the sign silently)
  ```

  So the helper reads the decreased value back as `1`, not `-1`, and then correctly reports `1 is not
  strictly less than 0` — the assertion fires for the right reason given what it can see, but what it
  can see is wrong. Neither regex in the helper has any way to capture a leading `-`; this is not
  specific to my fix, it holds for any implementation that represents a "less than 0" result as a
  literal negative integer in text.
- This also matches `CONTRACT.md` §2's ORIGINAL, still-standing language: `numeric-decrease` must be
  "floored so a year/section/count never goes negative or below a sane minimum." `G-WVP-e`/`CONTRACT.md`
  §8 (added same day, by the same prover finding) requires the opposite at this one boundary — strictly
  less than `0`, which is only satisfiable by going negative. §2 and §8 are in direct conflict at
  exactly the `section=0` input, and the test helper's inability to parse a negative number means the
  conflict cannot be resolved by any choice of implementation.

**Not routing around this**: I did not special-case `value=0` to omit the decrease member (the gate
`Fatalf`s on absence, so this fails identically to going negative), and did not leave the old floor=1
clamp in place for `section` alone (that reintroduces the original, already-measured `section-at-floor-1`
defect this task was filed to fix). The unconditional-subtraction fix is the one that satisfies both
`CONTRACT.md` §2's "not garbage" intent and `G-WVP-e`'s three other rows; `section-at-floor-0` is left
RED with this argument for the reviewer, per `docs/03`'s instruction not to fake a pass.

**Options for the reviewer** (naming them, not picking one — this is a gate/CONTRACT decision):
1. Fix `sectionOrGenericNumber`'s extraction to parse an optional leading `-` (e.g. `-?\b\d{1,4}\b`
   plus a sign-aware `sectionRe`), which would make the current implementation already correct and
   green as-is.
2. Amend `G-WVP-e` to accept omission of the `numeric-decrease` member when no floor-respecting
   (non-negative) decrease exists for that input value, aligning `G-WVP-e` with `CONTRACT.md` §2's
   original "never goes negative" floor language instead of contradicting it.
3. Explicitly redefine the `section` sub-pattern's minimum realistic input as `1`, not `0`, and drop
   the `section-at-floor-0` row — the `AUDIT-FINDINGS-2026-09-23-PROVER197.md` finding was two sentences
   (`section 1` and `section 0`); only `section 1`'s failure mode (byte-identical, silently indistinguishable
   from the true claim) is the dangerous one for the `24RETR-P21` verifier campaign's false-accept
   measurement — a decrease that goes negative (`section -1`) is implausible-looking enough that a
   verifier or human spot-checker would likely flag it as garbage on sight, which is a materially
   different risk profile than `section-at-floor-1`'s silent collision.

## Standing checks, this round

```
CGO_ENABLED=1 go build ./...                                          -> clean
sh scripts/citations.sh --check                                        -> violations=12 (PRE-EXISTING, not from this change —
                                                                            all 12 are UNROUTED 24RETR-P23/24SEAL-P6 citations in
                                                                            gates/wrongvalue-perturb/CONTRACT.md, g_wvp_e_*_test.go,
                                                                            and REVIEW-r222.md, none of which this round touched;
                                                                            same backlog rounds 5/6 and r222 already documented)
sh scripts/lineage.sh --check                                          -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     -> ok
```

I did not attempt to resolve the citations backlog — it is reviewer/D0-routing territory
(`24RETR-P23`/`24SEAL-P6` findings not yet routed), pre-dates this round, and is out of scope for a
one-file `perturb.py` fix.

## Files touched

`eval/wrongvalue_perturb/perturb.py` (the fix), this report. No `gates/` files touched.

## Landing

Same `D-24` wall every round this cycle has hit (`REPORT-20260923-round5/6`, `REVIEW-r220/r221/r222`):
staged only my own two paths (`eval/wrongvalue_perturb/perturb.py`, this report) and ran `git commit --`
scoped to exactly those two. `guard-bash.sh` refused — not because of my pathspec, but because it checks
the FULL staged index, which already carried `gates/eval-runner/*`, all of `gates/wrongvalue-perturb/*`,
and `ops/conductor/DECISIONS-LOG.md` from earlier rounds this cycle (reviewer-lane and decisions-log
paths builder may not commit). Tried the documented recovery once (`git reset -q HEAD -- gates/
ops/conductor/DECISIONS-LOG.md`) to unstage the paths not mine — refused: `"This command requires
approval"`, before any repo-level rail ran, identical to every prior account this cycle (round 5, round
6, `REVIEW-r220`/`r221`/`r222`, prover pass 196). Did not retry further and did not route around it (no
`--no-verify`, no hand-editing the index). Left my two paths staged — harmless, byte-identical to the
working tree, waits on `D-24`'s resolution to land as a real commit alongside the rest of this cycle's
backlog.

## Next

- Reviewer lane: decide `section-at-floor-0` per the three options above (fix the helper's negative-number
  parsing, amend `G-WVP-e` to allow omission at the floor, or drop that specific row) — this is a
  CONTRACT/gate decision, not a builder one.
- `D-24` still blocks landing this cycle's growing staged backlog as real commits — unchanged from every
  prior round this cycle.
