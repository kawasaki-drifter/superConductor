# REPORT — `24GROUND-P41` (HIGH), `gates/grounding-backend-parity` (`G-BKP`)

## What I built

`REVIEW-r254` gated `24GROUND-P41`: `sentenceBacksClaim`'s six lexical-only conditions — coverage,
polarity, order, FRAME (`24GROUND-P14`), FRONTED ADJUNCT (`24GROUND-P15`), SCOPE ADJUNCT (`24GROUND-P16`) —
are called only from `lexicalEntailer.Entails`, so frame/adjunct preservation goes silently inert the
moment a real `Entailer` backend is wired in via `UseEntailer`. `CONTRACT.md` §3's named remedy (a) is to
move the backend-independent subset (conditions 4/5/6) to the call position `claimContentFloor` already
established for the anti-vacuity condition — `Veto.sentenceBacks`/`sentenceScore`, before `v.Entailer.Entails`
is ever reached, alongside `numericGuard`/`denialGuard`/`redactionGuard`.

**Fix, `api/grounding/support.go`:**

- `frameGuard(sentence, claim string) bool` — hoists condition (4) (`frameOperatorsIn`), **excluding** the
  TEMPORAL RESTRICTION operator class (`when`/`while`/`until`/`before`/`after`/etc.), carved into its own
  named `temporalRestrictionOperators` map with a doc comment stating why: those words are genuinely
  ambiguous between a restrictive frame reading and a plain narrative-sequencing reading that entails both
  halves, and the already-accepted `gates/grounding-veto-denial-wrapper` (`G-DNW`) ctl-unrelated-marker row
  is exactly the narrative-sequencing shape — hoisting the full table would red that accepted gate.
  `24GROUND-P41`'s own measured breakdown (`CONTRACT.md` §4) never exercises this class, so excluding it
  costs the finding nothing measured.
- `adjunctGuard(sentence, claim string) bool` — hoists conditions (5)/(6) (`dropsFrontedAdjunct`,
  `dropsScopeAdjunct`), computing `contentTokens(claim)` once and sharing it across both, same tokenisation
  those functions already require.
- Both called from `Veto.sentenceBacks` and `Veto.sentenceScore`, same call position and posture as the
  three existing deterministic guards. Two new `zeroReason` constants (`zeroReasonFrameGuard`,
  `zeroReasonAdjunctGuard`) added so the zero is attributed honestly rather than folded into "non-entailment"
  (this file's own provenance-never-launders discipline, `docs/00` §2).
- `sentenceBacksClaim`'s own copies of (4)/(5)/(6) left in place, with a new doc-comment paragraph stating
  they are now redundant-but-not-load-bearing on the one path that reaches them (`lexicalEntailer.Entails`)
  — kept rather than deleted because conditions (1)-(3) still live only in that function, and splitting
  (4)/(5)/(6) out would leave its six-condition doc comment describing three conditions for no behavioural
  gain under the lexical backend.

I did not touch `cmd/scd/`, `gates/`, or `OPEN-FINDINGS.md`. I did not write a mutant — `G-BKP-real` was
already RED against the real product before this fix existed (`CONTRACT.md` §6: the owed mutant is reviewer
work at acceptance, not now, since there is nothing to hypothesise — the finding is reproduced, not guessed).

I did not write or amend a `TODO-24GROUND-P41-builder.md` — the implementation was already complete and
uncommitted when I started this round (per `REVIEW-r255`); my work this round was verification and landing,
not design.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGroundingBackendParity -v ./gates/grounding-backend-parity/
```
**PASS**, both arms: `G-BKP-lex` (26/26, unchanged drift guard) and `G-BKP-real` — **26/26**, all 11
condition/hedge/irrealis/frame rows that `REVIEW-r254` measured FAILING under the real backend now refuse
correctly, and all 15 admit-rows (frame floors, content floor, verbatim/floor pair) still admit — confirming
this is a fix, not "refuse everything," which `CONTRACT.md` §3's closing paragraph names as the one way to
fail this unit while looking green.

**Regression sweep, re-run myself this round (not just taken from `REVIEW-r255`):**

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-support/... ./gates/grounding-projection/... ./gates/grounding-frame-class/...
```
`grounding-support`: green. `grounding-projection` and `grounding-frame-class`: fail identically to the
pre-existing, already-ruled `D-30` servedOnly collision (`24CONF-P34`/`P35`) — `G-PRJ-d` INCONCLUSIVE
(vacuous, no served claim carries the witness text) and `GFRC-w` INCONCLUSIVE for the same reason. Not a new
regression from this diff: `servedOnly` is untouched by it, and these are the same two units/arms `r255`
already named as pre-existing.

**Build + integrity:**

```
CGO_ENABLED=1 go build ./...            # clean
gofmt -l api/grounding/support.go       # clean
sh scripts/citations.sh --check         # violations=0 (cited=407 resolving=402)
sh scripts/lineage.sh --check           # violations=0 (files=409)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
```

## HOLES

**Amended this round** (`24GROUND-P42`, PROVER PASS 205, folded into `CONTRACT.md` §5 item 5 at `REVIEW-
r256`): this section named two residuals when the fix first landed. `24GROUND-P42` found the fix itself
carves out a third, undocumented here at the time — named now, per its own "minimum ask," before this unit
is called ACCEPTED. All three stay residuals; none is closed by this edit or by the fix itself.

1. **The served-wire half is not gated here.** This fix and `24GROUND-P41`'s own measurement are both at
   the level of `grounding.ChunkBacksClaim` directly; neither observes whether the fix, once landed, actually
   reaches `/v1/ask`/`/v1/report`/`/v1/transparency` the way `G-PRJ`/`G-FRC`'s own wire arms do for the
   lexical backend. A follow-on arm driving `G-PRJ`/`G-FRC`'s fixture through `gates/L3.8`'s real-entailer
   harness (`D-29`) is owed and not substituted for by this fix.
2. **Conditions (1)-(3) (coverage/polarity/order) are exercised but not isolated.** The reused fixture rows
   happen to also exercise token coverage and bigram order, so a real-backend regression on those conditions
   alone would show up in `G-BKP-real` too — but this fix only moves (4)/(5)/(6); whether (1)-(3) need the
   same hoist, or whether the raw Entailer label already subsumes them, is unmeasured, exactly as
   `CONTRACT.md` §5 item 2 and `24GROUND-P41`'s own text say ("plausible by the identical mechanism, not
   measured this round").
3. **The TEMPORAL RESTRICTION operator class is excluded from `frameGuard`, and that exclusion reopens
   `24GROUND-P41`'s own defect for restrictive uses of it.** `frameGuard` (`support.go`, `temporalRestrictionOperators`)
   deliberately does not hoist `when`/`while`/`until`/`before`/`after`/`during`/etc. — including them would
   red the already-accepted `gates/grounding-veto-denial-wrapper` `G-DNW` `ctl-unrelated-marker` row, a
   narrative-sequencing use of the same words that must stay admitted (measured, not assumed: reading
   `G-DNW`'s accepted test confirms it). `24GROUND-P42` then MEASURED that this necessary exclusion is not
   free: 3 of 4 freshly constructed (chunk, claim) pairs using the temporal class RESTRICTIVELY (e.g. "The
   pump activates when pressure exceeds the rated threshold." ⊬ "The pump activates.") split by backend
   exactly as the eleven non-temporal rows this fix closes did — lexical refuses, real admits. `CONTRACT.md`
   §4's fixture contains zero rows of this class (reused verbatim from `G-FRC`/`G-PRJ`), so `G-BKP-real`
   reads green over this fix without ever exercising it. No cheap syntactic discriminator between a
   restrictive and a narrative-sequencing use of the same word was found by `24GROUND-P42`'s own pass, and
   none is proposed here either — this is named as an open hole, not solved. Owed, lane unassigned: a gate
   (or a reasoned argument that none is buildable) separating the two readings, or an explicit operator
   ruling that shipping with this residual is acceptable.

None of the three holes is addressed or closed by this commit — all three stay residuals for the reviewer
to gate or defer, not silently folded into this fix's acceptance. (A fourth, independent concern —
`24GROUND-P43`'s measured 25% over-refusal of true claims on real live traffic, caused by premise
construction picking up chunker-glued heading/footnote text and by `frameOperatorsIn`'s bare-token match
colliding with ordinary nouns — was found AFTER this fix was committed and is not a residual of the fix's
own design the way the three above are; it is filed as its own OPEN-FINDINGS row, routed reviewer-lane
per gate-first discipline, and is not mine to fix without a red gate to build against.)

## Mutant pass owed, not written

Per `CONTRACT.md` §6 and `docs/03` §3: the mutant pass (predicted: `gbkp-real-ignore-the-real-backend`) is
reviewer-lane work at acceptance, now that this fix is committed and frozen. Nothing here is self-certified.

## Nothing in CONTRACT/GATES disputed

§1-§6 matched the finding cleanly; the fix shape §3 asks for (hoist the backend-independent subset to the
call position `claimContentFloor` already established) is exactly what `frameGuard`/`adjunctGuard` give,
and the named residuals in §5 are real, un-closed gaps, not oversights.
