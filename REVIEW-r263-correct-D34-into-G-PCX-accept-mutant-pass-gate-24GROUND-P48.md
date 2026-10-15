# REVIEW r263 — correct `D-34` into `G-PCX`, accept its mutant pass, gate `24GROUND-P48` mechanism (a)

## Orientation

`HEAD` at session start: `86e45c703` (ADJUDICATOR: rule D-34 and D-33). While I was working, the operator's
session hand landed `80b3d5f7d` (a live replay after the `G-PCX` fix, filing `24GROUND-P48`) — I picked that
up mid-round rather than re-deriving it later, since it rides directly on the unit I was already correcting.

## What landed this round

### 1. `D-34` bind 1 — `gates/grounding-premise-construction/CONTRACT.md` corrected, `head` withdrawn

`D-34` ruled: `head`'s own named mechanism (`dropsFrontedAdjunct`'s full-designation/acronym gap) is fixed
and verified, but the row stays refused on a FOURTH, foundational blocker — `sentenceBacksClaim` condition
(1), exact-token content coverage, reached only via the lexical fallback — and forbade patching it on this
finding's strength alone (the standing lexical-granularity axis `docs/00-PRODUCT.md` §6 already redirected
away from). I rescoped `PCX-1`'s admit-set from three rows to two (`foot`/`headop`), moved `head`'s fixture
into a documented, non-asserted `withdrawnRow` (kept for the record, independently re-confirmed still
refused via a scratch probe, deleted after), and rewrote CONTRACT §0/§1/§3/§4/§5/§6 and the change log.
Bind 3's "if not" branch applied cleanly: `G-PCX`'s own test harness never calls `UseEntailer` with a real
backend (verified directly — no such call exists in the file), so `head`'s measurement folds into the
EXISTING `24GROUND-P27` row rather than opening a fifth sibling. Bind 5 (OPEN-FINDINGS pointer, TODO/REPORT
files untouched) was already done by the adjudicator's own commit before I started — I only verified it.

### 2. A finding of my own, at the acceptance mutant pass: `G-PCX-ctl` did not isolate `admitsBlockRelocation`

Before writing the owed widening mutant (CONTRACT §6 item 2), I calibrated it the way `docs/03-METHOD.md`
asks of every gate — "what would a defect look like that this cannot see?" — against this unit's OWN
pre-existing control, not just a stranger's. **Measured: forcing `admitsBlockRelocation` to unconditionally
`return true` does not flip `G-PCX-ctl` to admitted.** The control's claim drops `"for self-defence"`
entirely, so `adjunctGuard`'s `dropsScopeAdjunct` call refuses it UPSTREAM of
`sentenceBacksClaim`/`admitsBlockRelocation` ever running — confirmed further by disabling that upstream
call too, at which point (and only then, combined with the widening) the row flips. **So the control's own
green state was over-determined by an entirely unrelated mechanism; a mutant that widened
`admitsBlockRelocation` to swallow any reorder would have left it green, certifying nothing.**

I added `G-PCX-ctl-isolated` — same premise, a claim that drops NOTHING (keeps "self-defence" and every
other content token) and only relocates `"primarily"` from the vehicle/helicopter clause to the
dog-handlers clause. MEASURED: the same widening (`admitsBlockRelocation` forced to `return true`) flips
ONLY this row, leaving `foot`/`headop`/the original `ctl` unaffected — confirmed sensitive to exactly the
mechanism `PCX-2` names. Kept the original `ctl` (it is still a correct refusal; dropping it loses
evidence) but relabelled it and re-keyed the owed mutant on the new row. Recorded as change-log row 4,
attributed to this round's own calibration, not to a builder or adjudicator finding.

### 3. `G-PCX` acceptance — mutant pass, three mutants, all RED

```
sh scripts/mutants.sh --apply-all gates/grounding-premise-construction
  gpcx-revert-foot.sh: RED  (GREEN before the mutation)
  gpcx-revert-headop.sh: RED  (GREEN before the mutation)
  gpcx-widen-ctl.sh: RED  (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`gpcx-widen-ctl.sh` is a REALISTIC regression, not an artificial one: it removes `admitsBlockRelocation`'s
SUP-5 symmetric `rest >= 2` floor on the general block-relocation condition — the exact shape
`24GROUND-P39` fixed once already, reintroduced on purpose, keyed on `G-PCX-ctl-isolated` per the finding
above.

D-32 bind 4(b)'s regression check, re-run in full (unmutated): `gates/grounding-frame-precision` and
`gates/grounding-scope-baseline-fronted` both PASS — `support.go` itself is unchanged this round (only
`CONTRACT.md`/the test file moved), so this is a confirmation, not a fresh measurement.

### 4. `24GROUND-P48` — gated mechanism (a) only, new sibling unit `gates/grounding-fronted-redundancy` (`G-FRA`)

The operator's live replay (`80b3d5f7d`) measured 6 of 13 true live claims still refused after the `G-PCX`
fix, five of them the SAME facts the gate just made green, in a different phrasing. The finding names at
least THREE distinct mechanisms. Rather than conflate them the way `G-PCX`'s own original CONTRACT
conflated three mechanisms into one (and had to be corrected twice this arc already), I scoped this unit to
exactly one, named explicitly in the CONTRACT's own opening section: `dropsFrontedAdjunct` refusing a claim
that drops a purely descriptive, non-restrictive fronted appositive NP (`"A shortened carbine variant,"`)
even though the main clause's own text independently renames the identical referent a second time (`"the
L22A2"`) — the referent is not lost, it was never carried solely by the fronted segment.

**Verified by isolation BEFORE writing a single row**, same discipline as finding 2 above: disabling BOTH
of `dropsFrontedAdjunct`'s call sites is necessary and sufficient to flip the two admit rows from refused
to admitted; disabling `dropsScopeAdjunct` changes nothing for either row. Both control rows (one relocates
`"primarily"`, one drops the main clause's own supporting argument) independently stay refused with
`dropsFrontedAdjunct` fully disabled — so this unit does not repeat `G-PCX`'s own control-isolation mistake.

Two admit rows sourced VERBATIM from the real generator's saved output
(`ops/24GROUND-P41-LIVE-evidence/p41probe.json`) against the identical premise chunk `G-PCX`'s own
`foot`/`ctl-isolated` rows already use. RED at authoring, as required:

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingFrontedRedundancy -v ./gates/grounding-fronted-redundancy/
G-FRA-lex FAILED on 2/4 row(s): bare, the-bare refused (want admitted); both controls correctly refused.
```

Mechanisms (b) (the `SpecterOS`/coordinated-list disjunct refusal) and (c) (typographic folding of U+2011
vs ASCII; the frame-guard clause-boundary issue on `"Project Grayburn … expected"`) are explicitly NOT
covered — named as residuals in the CONTRACT, and `24GROUND-P48` stays OPEN (annotated with a pointer, not
closed) since a fix for `G-FRA` alone does not resolve the whole row.

## Integrity checks, this round

```
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0 (cited 418→419, the one
                                                                     #   new OPEN-FINDINGS pointer)
sh scripts/lineage.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
just tripwire                                                       # deterministic subset GREEN
```
`OPEN-FINDINGS.md` edited once (the `24GROUND-P48` pointer annotation): line-count check confirmed exactly
one line modified in place, no rows lost.

## Where the builder/adjudicator were right, and where I think a prior round was incomplete

The builder's measurement in `REPORT-24GROUND-P45-builder-post-r262.md` was exactly right — `head`'s fourth
blocker is real, foundational, and correctly flagged rather than patched. `D-34`'s ruling is sound and I
found nothing to add to its reasoning. Separately: the PRIOR round's `G-PCX-ctl` row (authored at the
unit's very first gating, before `D-32`/`D-34` existed) was not wrong to write — it IS a correct refusal —
but nobody had calibrated whether it actually exercised `admitsBlockRelocation` specifically, and it
didn't. This is not a criticism of that round in isolation; it is exactly the gap the mutant-pass discipline
exists to catch, and it caught it, on my own prior work's sibling as much as on anyone else's.

## My own errors, named

None caught beyond what's already stated above as a gap in a prior round's (not necessarily mine) control
design — found and corrected in this same round, not left for the next one.

## Next

1. **Builder**: `gates/grounding-fronted-redundancy` (`G-FRA`) is open, unblocked, builder-lane work — widen
   `dropsFrontedAdjunct` so it recognises a main-clause renaming of the fronted segment's own referent,
   without touching `dropsScopeAdjunct` or `admitsBlockRelocation`. Per `D-34`/`G-PCX`'s own §6 item 3
   precedent, re-run `gates/grounding-premise-construction` in full afterward (same shared function).
2. **Reviewer, next round**: the mutant pass owed at `G-FRA`'s acceptance (CONTRACT §6); then, per severity
   ordering, `24GROUND-P48` mechanisms (b)/(c) are still HIGH and ungated — gate-first, as fresh sibling
   units, not as arms on `G-FRA`'s now-frozen CONTRACT. `24GROUND-P46` (the homograph-class residual) is
   still HIGH and ungated and should follow if `G-FRA`/`P48`(b)/(c) are exhausted before the builder needs
   more work, per `ops/conductor/ADDENDUM.md` §4's "keep the builder fed."
3. **Not touched this round, named so a fresh context doesn't re-derive it**: `D-33` (the `24LIVE-P1`
   install-path collision) is ruled but its install step itself is unattempted — not reviewer-lane work.
