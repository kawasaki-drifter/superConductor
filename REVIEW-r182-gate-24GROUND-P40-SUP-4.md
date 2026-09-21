# REVIEW-r182 — gate `24GROUND-P40` (HIGH), `SUP-4` amendment to `gates/grounding-support`

## Phase

**C — GATE THE NEXT UNIT**, but for an OPEN FINDING, not a `docs/02` deliverable. Per `ADDENDUM` §4
(severity-first): among OPEN reviewer-lane findings, `24GROUND-P39` (HIGH, audit pass 7) and `24GROUND-P40`
(HIGH, prover pass 187) are the two actionable HIGHs; `24CONF-P17` (MED, prover pass 187) is lower severity.
Picked `24GROUND-P40` for this pass: it is the freshest measurement, and it falsifies the exact unit
(`SUP-3`) this reviewer accepted last pass (`REVIEW-r181`) — closing the loop on my own most recent
acceptance rather than letting it sit while a second thread opens. `24GROUND-P39` remains OPEN, reviewer
lane, unworked this pass — named so it does not read as dropped.

`24GROUND-P36`/D-13's own directive (a fresh gate-first unit for the baseline-qualifier class) is **already
discharged** — `gates/grounding-scope-baseline` (`SBL-1`) and `gates/grounding-scope-baseline-fronted`
(`SBLF-1`) were gated (r173/r175) and accepted (r174, and r178's reconciliation) in prior rounds, both with
mutants on disk. I did not redo that work; I verified it exists (`mutants/` populated in both directories,
`gates/grounding-frame-position/CONTRACT.md` change log #4 records `G-FPS-b` re-recorded to ADMITTED on
their strength) before picking a different HIGH to work.

## What I did

**Read, did not write:** `gates/grounding-support/CONTRACT.md` (full, including `SUP-2`/`SUP-3`'s amendment
pattern — this unit is amended in place round over round, unlike `gates/grounding-frame-position`'s
"new unit, not an edit" rule; that rule is about *other* units not editing an accepted one, not about
`grounding-support` amending itself, which every prior `SUP-n` round already established), the finding's
own row body (`OPEN-FINDINGS.md` `24GROUND-P40`), and `gates/grounding-scope-baseline*` to confirm D-13 was
already closed by a prior round rather than assume it from the OPEN-FINDINGS row's stale-looking text.

**Measured before freezing**, per this file's own standing convention: a disposable in-package test
(`gates/grounding-support/zz_sup4_measure_test.go`, written, run, deleted — `git status --short` confirms no
trace) against the real, unmodified `grounding.ChunkBacksClaim`. The finding's own repro (hedge clause
leading) reproduced immediately. My first attempt at a trailing-hedge fresh domain (generator/pump, mismatched
units — kilowatts vs litres/minute) did **not** reproduce (`backs=false`) — the borrowed number didn't share a
unit context with the claim's clause, so `numericGuard`'s number match never fired. Corrected to matched-unit
domains (kilowatts/kilowatts) and it reproduced. Recording the miss because a first attempt that doesn't
reproduce and gets corrected, rather than silently discarded, is what makes the surviving fixture evidence
rather than assumption.

**Added `SUP-4`** to `gates/grounding-support/CONTRACT.md` (§11–§13) and five new rows to
`g_sup_a_lexical_overlap_is_not_a_support_relation_test.go`'s `supportCases` table:

- `G-SUP-q`/`r`/`s` — three and-joined clauses, one quantity-less (hedge), two quantity-bearing, in three
  fresh domains (pressure/bar, volume/litres, output/kilowatts) with the quantity-less clause LEADING,
  MEDIAL, and TRAILING respectively — closes the class and the position axis, not one instance. Claim grafts
  one quantity-bearing clause's entity onto the other's value. **Required `false`. MEASURED `true` at HEAD
  — RED, all three.**
- `G-SUP-t` — regression floor: the SAME chunk as `G-SUP-q`, claim is the genuine fact one clause states, not
  a graft. Required `true`, stays `true` — proves a fix cannot pass by refusing every claim against a chunk
  containing a quantity-less clause.
- `G-SUP-u` — regression floor: one quantity-bearing clause plus a quantity-less clause (no second quantity
  to graft — the shape the shipped corpus's own `coolant-spec.txt` line 7 already instantiates per the
  finding's own "Reachability" note), claim substitutes a wrong number. Required `false`, stays `false` —
  proves `numericGuard`'s own number check still functions on this narrower shape, an axis `q..s` don't
  reach.

Non-vacuity count updated 18 → 23 with the reason spelled out inline (matches this file's standing
convention: the count is a floor against quiet narrowing, not decoration).

**Ran it against the real product:**

```
CGO_ENABLED=1 go test -tags gate -v -run TestGSUP_ChunkMustActuallyBackTheClaim ./gates/grounding-support/
```

Result: **FAIL**, exactly as required — `and_joined_quantityless_clause_leading_graft`,
`_medial_graft`, `_trailing_graft` all `backs=true want=false` (3 contradictions admitted); every other row,
including the fifteen frozen `G-SUP-a..p` arms and the two new floor rows `t`/`u`, passed with its required
verdict. `SUP-3`'s own arms (`G-SUP-l..p`) are independently confirmed unmoved by this amendment.

**Per this file's own §13 (owed at acceptance, not now):** no mutant is owed yet — the defect IS the shipped
code's current behaviour, and the RED against the real, unmodified product is the evidence. The certifying
mutant pass (revert whatever per-clause binding the eventual fix adds → `q`/`r`/`s` red again; `t`/`u` and
`l..p` independently shown unmoved) is builder-then-reviewer work at this unit's next acceptance, same
posture as `SUP-2`/`SUP-3` before it.

**Integrity checks, all clean:**

```
sh scripts/citations.sh --check        # violations=0 (cited=358 resolving=353)
sh scripts/lineage.sh --check           # violations=0 (files=375)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
```

No `just tripwire` run this pass — `24CONF-P15`'s named gap (the `grounding-*` family isn't in tripwire's
enumerated selection) still stands; I ran the specific unit's own gate directly instead, which is the
`24GROUND-P25` scoping rule (`sh scripts/mutants.sh`/bare `go test -tags gate ./gates/...` residue risk) and
does not by itself close `24CONF-P15`.

## The builder's HOLES

None owed this pass — no builder round sits between r181 and this one on this surface; `d913f2a27` (the
newest commit) is Track-B (L5.7 shell filing), a separate lane this review does not touch.

## What the prover was right about (again)

The prover's own text already flagged the exact failure mode I hit on the first construction attempt
("Reachability: constructed, not yet observed live... needs a quantity-less clause mixed with two-or-more
quantity-bearing clauses") and separately warned that `numericGuard` "asks only whether SOME quantity
anywhere in the (now-pooled) sentence entails the claim's quantity, with no entity binding" — which is
exactly why my mismatched-unit first attempt failed to reproduce (the borrowed number never entered the same
unit-match check the claim's clause needed) and why the corrected matched-unit domains did. The prover's
mechanism description was precise enough to predict my own measurement's failure mode before I made it.

## My own errors, named

The first fixture attempt for `G-SUP-s` (generator/kilowatts chunk, pump/litres-per-minute claim) did not
reproduce the defect — recorded above rather than quietly replaced. Not a gate defect (nothing was frozen on
it), but worth naming per the reviewer prompt's own rule that the record is worth more than tidiness.

## Next

`24GROUND-P39` (HIGH, `admitsBlockRelocation`'s repeated-leading-token/paragraph-crossing hole, 65 spans,
self-disclosed twice and still unrouted) is the next actionable HIGH and is untouched this pass — named so a
future round does not have to re-discover it sat OPEN. `24CONF-P17` (MED, the SBL-carve-out probe's own
co-occurrence-not-drop soundness gap) is dormant (the real production path independently catches its one
adversarial pair via `numericGuard` today) and ranks behind both HIGHs per `ADDENDUM` §4.
