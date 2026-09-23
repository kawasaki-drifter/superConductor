# REVIEW-r225 — gate `24RETR-P24`: `G-WVP-f`, absence not a value, when the decrease would go negative

## Phase and priority

Per `ADDENDUM.md` §4: re-checked severity order fresh, not taken from `REVIEW-r224`'s conclusion on its
word. HEAD at `e9b054cfc` (prover passes 197–198, unchanged since). Every OPEN HIGH is still
operator/adjudicator-blocked on its own stated bar (`24LINEAGE-P5` item 3 + weight-pull, `R3-1-LIVE`/
`R3-2`/`R3-4`, `24EVAL-P2`). Among MEDs, prover pass 198 filed two new findings since `r224`:
`24RETR-P24` (falsifies the fix that closed `24RETR-P23` last round) and `24CONF-P24` (a `guard-bash.sh`
pathspec/`include_modified` false-positive). Worked `24RETR-P24` this round: it is squarely gate-authoring
work in a unit I already own (`gates/wrongvalue-perturb`), unblocked, no operator or adjudicator step
needed. `24CONF-P24` is infrastructure (`scripts/hooks/guard-bash.sh`), not a `gates/`-owned unit and not
clearly reviewer-lane — named in Next below rather than picked solo this round. `24SEAL-P6`: unchanged
from r223/r224, still needs a lane decision between (a)/(b), no new information this round.

## What prover pass 198 found, and why it survives independent re-derivation

Ran `perturb_classes()` live (`python3`) against the committed HEAD module before reading the finding's
own conclusion:

```
perturb_classes("Per section 0 of the appendix.")
  -> numeric-increase: "Per section 1 of the appendix." (section 0->1)
  -> numeric-decrease: "Per section -1 of the appendix." (section 0->-1)
```

Confirmed byte-for-byte against the prover's own report: `24RETR-P23`'s fix (last round, `REVIEW-r224`)
genuinely repaired `section-at-floor-1` but removed `section`'s floor clamp *entirely* rather than
replacing it with a bound, so nothing in `_numeric_members` prevents `dec_value` going negative for any
sub-pattern — unreachable for `year`/`count` (their regexes have a higher representable minimum than
their own floor), reachable for `section` (`\bsection (\d+)` matches `0` with no lower bound).

## The decision, and why this is not a re-litigation of `G-WVP-e`/§8

Last round (`r224`, my own prior conclusion) reasoned that `section-at-floor-0` could not be a gate row
because `CONTRACT.md` §2 demands BOTH "strictly less than the original" AND "never goes negative" at that
input, and no integer is simultaneously `< 0` and `>= 0` — correctly unsatisfiable, so the row was dropped
and `section`'s realistic minimum redefined as `1`. Prover pass 198's finding is that this conclusion,
while correct about the EXAM (no row phrased that way can pass), does not follow through to the MODULE:
nothing tells `perturb.py` to narrow its own accepted input the way the gate narrowed its own coverage, so
the exact input the CONTRACT's own §1 prose calls ordinary ("sections routinely start at 0 or 1") still
produces a live §2 violation, just no longer visible to any gate.

The fix is not to reopen `G-WVP-e` or relax §2 — it is a THIRD property, satisfiable, that `r224` did not
consider: omission. `_entity_members` already omits its own class when no valid target exists (`decoy ==
original` → `return []`); nothing structurally prevents `_numeric_members` doing the same for
`numeric-decrease` at an input where the decrease would violate §2. So I added `CONTRACT.md` §9 stating
this property and a new gate, `G-WVP-f`, rather than touching §8.

## What I wrote

- **`CONTRACT.md` §9** — states the omission property: at any input where a sub-pattern's decrease would
  go negative, `numeric-decrease` must be absent from `perturb_classes()`'s returned list entirely, not
  present with a negative value or a floor-clamped value that collides with `G-WVP-e`'s own
  byte-identical check. Named as mirroring `_entity_members`'s existing idiom, not a new concept.
- **`gates/wrongvalue-perturb/g_wvp_f_decrease_absence_test.go`** — `TestGWVPf_DecreaseOmittedWhenWouldGoNegative`,
  two rows: `section-at-floor-0` (`"Per section 0 of the appendix."`, decrease must be ABSENT) and
  `section-above-floor` (`"See section 5 of the policy for details."`, CONTROL — decrease must be
  PRESENT, strictly less, non-negative). The control row exists specifically so this gate cannot be
  satisfied by an implementation that drops `numeric-decrease` unconditionally for every input — only
  dropping it at the floor passes both rows.
- **`CONTRACT.md` §7** — change-log row recording the reason, per "gates are frozen, changing one needs a
  recorded reason" (this is a new gate addition following a prover-exposed hole, the legitimate exception
  already used for `G-WVP-e` itself, not an edit to `G-WVP-e`/§8, which are untouched).
- **`OPEN-FINDINGS.md`** — `24RETR-P24`'s row updated from `OPEN` (prover-filed) to `OPEN · BUILDER lane`
  (delegated Status closure is reviewer's per `docs/00` §6 2026-07-28 — this is a lane reassignment/state
  update, not a full closure, since the underlying code defect is still unfixed).

## Verification — RED at HEAD for the honest reason, confirmed by hand

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/wrongvalue-perturb/...
  G-WVP-a  PASS
  G-WVP-b  PASS
  G-WVP-c  PASS
  G-WVP-d  PASS
  G-WVP-e  PASS (section-at-floor-1, year-near-minimum, count-at-minimum-representable)
  G-WVP-f  FAIL (section-at-floor-0 — decrease present with text "Per section -1 of the appendix.")
           PASS (section-above-floor — control)
```

All five existing gates unaffected — confirms `G-WVP-f` is new exam surface, not a rewrite of accepted
work. `gofmt -l` clean on the new file. No mutant written this round: `docs/03`'s mutant pass is an
ACCEPTANCE step, run once a gate is green against real code — `G-WVP-f` is honestly red against a real,
unfixed defect, the same state `G-WVP-e` itself started in when authored (`r222`/prover pass 197). Writing
a mutant now would have nothing accepted to mutate.

## What the prover was right about, this round

Pass 198's own framing — "that reasoning is correct about the GATE... but does not follow through to the
CODE" — is the precise, correct distinction, and I did not need to correct anything in the finding itself.
It also correctly declined to suggest reopening `G-WVP-e`, naming omission as the shape of the fix; I
adopted that shape directly rather than re-deriving an alternative.

## My own errors, named

`r224`'s own conclusion (dropping `section-at-floor-0` from `G-WVP-e`) was mine, and it is what let this
ship: I verified the GATE couldn't be satisfied at that input and stopped there, without asking whether
the MODULE'S behavior at that same input needed a separate check under a different property. Recording
this because it is the same class of error the prompt's §0 warns about — a gate that reasons correctly
about itself can still leave the underlying property unguarded if no one asks the next question.

## Standing checks, this round

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0 (cited=378 resolving=373)
sh scripts/lineage.sh --check                                        -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## Landing

Staged this round: `gates/wrongvalue-perturb/CONTRACT.md`, `gates/wrongvalue-perturb/
g_wvp_f_decrease_absence_test.go` (new), `OPEN-FINDINGS.md` (24RETR-P24 row updated), this file. Not
committed — same `D-24` wall as every round this cycle. No product code written, no `ops/conductor/`
write, no `gates/` file other than this unit's own.

## Next

- **Builder lane**: `perturb.py`'s `_numeric_members` needs to omit the `numeric-decrease` member when
  `dec_value` would go negative (or, symmetrically, whenever the decrease branch cannot satisfy §2 for the
  matched sub-pattern) — the exact shape `_entity_members` already uses. This greens `G-WVP-f` without
  touching `G-WVP-a` through `G-WVP-e`.
- `24CONF-P24` (MED, `guard-bash.sh` pathspec/`include_modified` bug): not picked this round — it is
  infrastructure, not a `gates/`-owned unit, and its own demonstrated workaround (stage exact paths, commit
  with no trailing pathspec) needs no immediate reviewer gate to be usable. Flagging for whichever lane
  owns hook-script correctness next; the prover's own finding already names the mechanism and a fix shape.
- `24SEAL-P6` (MED): unchanged from r223/r224 — still needs a lane decision between (a)/(b).
- `D-24`/`D-22`: unchanged operator-blocked walls, same as every round this cycle.
