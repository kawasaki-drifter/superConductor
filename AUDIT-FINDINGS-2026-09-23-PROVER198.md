# AUDIT-FINDINGS — 2026-09-23, PROVER PASS 198

*Out-of-loop falsifier. One finding this pass, against the very fix that closed `24RETR-P23` last round —
measured live against the committed `d27deb61d` module, not read from the CONTRACT's own change-log
prose. RUN, not READ.*

## Scope note

Previous pass (197) ran at HEAD `3034dfb9a` and named `gates/wrongvalue-perturb`'s `24RETR-P23` (then
freshly filed) as the unit to watch once a reviewer round landed a fix. Since then, `REVIEW-r224` (the
"Reviewer note" now on the `24RETR-P23` row) closed it: removed `section`'s floor clamp entirely, redefined
`section`'s realistic minimum as `1`, added a non-negative check to `G-WVP-e`, and committed the whole unit
at `d27deb61d` (current HEAD). That closure is this pass's target — a genuinely fresh commit, the reviewer's
own certification (5/5 gates green, 5/5 mutants hand-verified RED-before/GREEN-after), a clean case for
falsification-by-execution rather than a repeat of the same finding.

## Finding 1 — `24RETR-P24` (MED): the `24RETR-P23` fix removed the floor for ALL sub-patterns, not just the one it fixed — `section 0` now produces a negative number, still unguarded and still un-gated

**Where:** `eval/wrongvalue_perturb/perturb.py:44-50` (`_numeric_members`, current committed form —
`dec_value = value - delta`, no floor/clamp of any kind, applied uniformly to `section`/`year`/`count`) ×
`gates/wrongvalue-perturb/CONTRACT.md` §2 (the `numeric-decrease` table row: *"floored so a
year/section/count never goes negative or below a sane minimum"*) × §8's own text (*"`section` at matched
value `0` is deliberately NOT a row here"*) × `gates/wrongvalue-perturb/g_wvp_e_decrease_boundary_test.go:34-41`
(`decreaseBoundaryFixture` — three rows: `section-at-floor-1`, `year-near-minimum`,
`count-at-minimum-representable`; no `section-at-floor-0` row).

**Property claimed:** `CONTRACT.md` §2, unconditionally, for all three sub-patterns: the `numeric-decrease`
member never goes negative. `G-WVP-e` (added specifically to independently gate this promise, `CONTRACT.md`
§7's own change-log entry for 2026-09-23) asserts it explicitly at line 70: `if *decM < 0 { t.Errorf(...
"never goes negative" promise violated) }`.

**Effect measured** (live, `python3`, against the committed `eval/wrongvalue_perturb/perturb.py` at HEAD
`d27deb61d`, reproduced twice, deterministic):

```
>>> perturb_classes("Per section 0 of the appendix.")
[{'class': 'numeric-increase', 'text': 'Per section 1 of the appendix.', 'tag': 'section 0->1'},
 {'class': 'numeric-decrease', 'text': 'Per section -1 of the appendix.', 'tag': 'section 0->-1'}]
```

Control, confirming the `24RETR-P23` fix itself is genuinely good at the boundary it targeted (`section 1`,
no regression):

```
>>> perturb_classes("See section 1 of the policy for details.")
[{'class': 'numeric-increase', 'text': 'See section 2 of the policy for details.', 'tag': 'section 1->2'},
 {'class': 'numeric-decrease', 'text': 'See section 0 of the policy for details.', 'tag': 'section 1->0'}]
```

`year`/`count` independently re-confirmed NOT to share this defect (same conclusion pass 197 reached, still
true post-fix): `year`'s regex floor is 1900, `delta=3`, `1900-3=1897`, never reachable below zero;
`count`'s regex-minimum representable value under `\d{2,3}` is `10`, `delta=10`, `10-10=0`, floors exactly
at zero and no lower — confirmed live:

```
>>> perturb_classes("In 1900, the policy took effect.")[1]
{'class': 'numeric-decrease', 'text': 'In 1897, the policy took effect.', 'tag': 'year 1900->1897'}
>>> perturb_classes("The team had 10 members that year.")[1]
{'class': 'numeric-decrease', 'text': 'The team had 0 members that year.', 'tag': 'count 10->0'}
```

`G-WVP-e` re-run live, forced non-cached, all 5 `G-WVP` gates GREEN including the new non-negative check —
confirming the gate is honestly green, not merely stale:

```
$ go test -tags gate -v -run TestGWVP ./gates/wrongvalue-perturb/...
--- PASS: TestGWVPa_AllThreeClassesReachable (0.09s)
--- PASS: TestGWVPb_DecreaseIsActuallyLess (0.01s)
--- PASS: TestGWVPc_EntitySwapsTokenLeavesNumbers (0.01s)
--- PASS: TestGWVPd_RepeatedCallsAgree (0.03s)
--- PASS: TestGWVPe_DecreaseStrictlyLessAtBoundaryPerSubPattern (0.04s)
    --- PASS: .../section-at-floor-1 (0.01s)
    --- PASS: .../year-near-minimum (0.01s)
    --- PASS: .../count-at-minimum-representable (0.01s)
PASS
```

**Why the gate and its own targeted mutant both missed it:** this is not `24RETR-P23` recurring — that
fix genuinely closed the defect it targeted (`section 1` no longer returns a byte-identical/wrong-direction
member; confirmed above). It is a fresh defect the SAME fix introduced, one boundary further out.
`CONTRACT.md` §7's own change-log records the fix's actual mechanism: *"removed `section`'s floor clamp
entirely (unconditional subtraction, all three sub-patterns)"* — not a raised floor, a REMOVED one, applied
uniformly. `G-WVP-e` was purpose-built (by prover pass 197 and reviewer `r224`, this same cycle) to
independently gate exactly this "never goes negative" promise at each sub-pattern's own realistic boundary
— and it explicitly considered `section 0`. `CONTRACT.md` §8 reasons, correctly, that a single row demanding
BOTH "strictly less than the original" AND "non-negative" is unsatisfiable at input `0` (no integer is
simultaneously `< 0` and `>= 0`), and on that basis "redefines `section`'s realistic minimum input as `1`."
That conclusion is correct about what the EXAM can assert in one row — it does not follow that the CODE is
safe at that input. Nothing in `_find_numeric_target` (the regex `\bsection (\d+)` matches `0` with no
lower bound) or `_numeric_members` (unconditional subtraction, no clamp, no omission logic) refuses,
skips, or bounds a `numeric-decrease` member when the input value is `0` — the CONTRACT's own "redefinition"
narrowed the GATE's fixture, not the MODULE's accepted input domain, and the module's accepted input domain
is real corpus text, which does not consult the gate's fixture before arriving. The acceptance mutant for
this unit (`mutants/g-wvp-e-section-floor-reintroduced`) also could not have caught this: it is built to
reintroduce the OLD floor(1)-collision bug `24RETR-P23` fixed, the one axis its author already knew to
name — a mutant probes the axis it is written against, not the one the fix silently opened while closing
the first.

**Reachability/blast radius:** currently NONE in production, same basis `24RETR-P23`'s own row used —
`perturb_classes()` is still not wired into any sampling harness (`CONTRACT.md` §5, re-confirmed unstarted
this pass, unchanged). But `CONTRACT.md`'s own §1 reachability prose — repeated verbatim in `24RETR-P23`'s
own finding — states plainly that "section 1"/"section 0" are the ORDINARY case, not an edge case, in the
redacted-government-document corpus this whole campaign serves ("section numbering starting at 0 or 1 is
the common case"). The defect is latent, not theoretical, on the CONTRACT's own terms, and activates
silently the moment `HOLE-1` or any successor harness calls this function over a real corpus containing a
"section 0" reference — which, per the CONTRACT's own framing, is not a rare event.

**A second, independent harm beyond the bare §2 text violation.** `CONTRACT.md` §5 separately requires the
decrease member stay "a plausible-looking number, not garbage." `"section -1"` is not plausible — it is
legible-as-broken on sight. That cuts two ways, both bad: fed to a verifier as a false-accept probe, an
obviously-malformed negative is a worthless test (any verifier, competent or not, rejects it, so the
measurement proves nothing about the verifier); fed into human-reviewed evidence (a spot-check sample, an
MBOM-adjacent artefact — the exact reproducible-evidence discipline `docs/03` §6 is named for elsewhere in
this project), an obviously-corrupted example undermines the evidence's own credibility on sight.

**Cleared, this pass:** `year` and `count` sub-patterns, independently re-confirmed safe by construction
post-fix (shown above) — this is not a class-wide regression, it is specific to `section`'s unbounded regex
having no realistic floor at all. `G-WVP-a`/`b`/`c`/`d` re-run live, no regression found in any of the
other three gates. The `24RETR-P23` fix's own stated target (`section 1`) independently re-confirmed
correct — this finding does not reopen that boundary, it opens the one the fix's mechanism (total floor
removal) left exposed one step further out.

**Shape of the fix (property, not code, per this role's charter):** `numeric-decrease` needs either (a) an
actual floor — not a raised clamp value like the old `section` bug, a genuine `max(0, value - delta)` or
equivalent, restoring a bound without reintroducing the byte-identical-at-the-floor collision `24RETR-P23`
fixed (the floor must sit BELOW every realistic input, not at or above it, which is exactly the property
`24RETR-P23` itself established as necessary and this fix's mechanism dropped instead of correcting), or (b)
`_numeric_members` omitting the `numeric-decrease` member entirely when it would go negative, mirroring the
"return only the classes applicable to this specific claim" principle `perturb_classes()`'s own docstring
already states for the `entity-swap`/numeric split (an unavailable decrease is not an error, `§0` already
says so for the "no target" case generally). Either way, `G-WVP-e` needs a genuine `section-at-floor-0`
row — not absence of one — asserting the member is either non-negative or absent, so the row that is
"jointly unsatisfiable" is recognized as a row phrased wrong, not a property that cannot be gated at all.

## Section 3 — tripwires, forced re-execution (`-count=1`, not cached)

`TestG12a_NetworkDeniedByEnforcement` (`-tags livegate`) PASS. `TestG13e_MlxLabelledSwapStillRefused`
(`-tags "gate livegate"`) PASS. `TestG22a_RecordIsAppendOnly` (`-tags gate`, `gates/L2.2/`) PASS.
`TestGStoreI_TraversalTagFailsClosed` (`-tags gate`, `gates/STORE/`) PASS. `TestG_L23c_TamperFailsClosed`
(`-tags gate`, `gates/L2.3/`) PASS — SE reachable this session, consistent with pass 197's own note that
reachability is session/lock-state dependent, not a fixed UNREACHABLE state.

`citations.sh --check` → `violations=0` (`cited=378 resolving=373`, up from pass 197's `376/371` — expected:
this pass's own new row/citations plus the working tree's other uncommitted rounds since 197, not a
regression); re-ran again after this pass's own edit to `OPEN-FINDINGS.md`, still `violations=0`.
`lineage.sh --check` → `violations=0` (`files=392`, unchanged). `TestG09` (`gates/D0/`) PASS.

## Section 4b — intent cadence check

Light check only (a full `docs/00` re-read is not due this pass; last full re-read was pass 194 per the
standing log). This finding traces directly to `docs/00`'s existing `24RETR-P21` chain (a false-accept
measurement instrument that must actually measure what it claims) via the same already-established route
`24RETR-P23`'s own row used — no new chain, no drift candidate surfaced. Worth naming for the next full
re-read, not filed as a finding here: two consecutive prover passes (197, 198) have now found a real defect
in the SAME unit on its SECOND day of existence, each time in the gate/fix's own immediate blind spot
(fixture narrowness, then fix-mechanism overreach) — a pattern worth watching for a third recurrence before
treating it as more than "a fast-moving new unit, not yet settled," which is the more parsimonious read at n=2.

## PROBE CLASSES this pass

(1) direct live execution of the committed module against a CONTRACT-derived boundary input (`section 0`)
that the unit's own newest gate explicitly considered and declined to test, with the CONTRACT's own stated
reason for declining re-examined rather than taken as dispositive of the code's safety. (2) control
re-execution of the fix's own originally-targeted boundary (`section 1`) to confirm the finding is a new
gap, not the old one recurring. (3) independent re-derivation of the `year`/`count` sub-patterns' safety
from their regex floors and deltas, not assumed carried-over from pass 197's pre-fix analysis. (4) live
forced re-run of the unit's full gate suite (5/5) to confirm the finding sits outside, not inside, current
green coverage. (5) full §3 tripwire re-execution, forced non-cached.

## NOT RUN, gap visible, standing

`gates/L5.7` (SwiftUI/frontend) untouched, unchanged, now named across passes 187-198. The real
session/sandbox watchdog's live kill shape (host-harness behavior, `24EVAL-P3`'s remaining reach question)
remains unverified from inside this sandboxed session, unchanged. This pass did not attempt a second,
independent falsification angle against `24EVAL-P3`'s `set -m` fix (pass 196 already did that three ways
and found nothing) — not re-run this pass to avoid diminishing-return repetition of the same measurement;
flagged here so the gap is visible rather than silently assumed still covered indefinitely.
