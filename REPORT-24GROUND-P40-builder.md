# REPORT — `24GROUND-P40` (HIGH), `SUP-4` amendment to `gates/grounding-support`

## What I built

`REVIEW-r182` gated `SUP-4` against `OPEN-FINDINGS` `24GROUND-P40`: `splitAndClauses`'s all-or-nothing
fallback pools a quantity-less "and"-joined clause's neighbours back into one unsplit bag, reopening the
exact entity/value graft `SUP-3` (`24GROUND-P38`) had just closed.

**Fix, `api/grounding/support.go:962-1030` (`splitAndClauses`):** the discriminator that decides whether a
candidate `"and"`-split is trusted changed from *every* segment must independently assert a quantity
(all-or-nothing) to *two or more* segments must. Fewer than two quantity-bearing segments still falls back
to the whole line, unsplit — that's the case with nothing for a graft to borrow across (0 or 1 quantity),
and it's also the case that protects the compound-subject/hedge-scope shapes the original discriminator
existed for. Two or more quantity-bearing segments now cut even when a quantity-less clause sits among them
(leading, medial, or trailing) — closing the hole, since `factBacks`/`splitClauseUnits` already check each
resulting clause independently once a split happens (the `SUP-3` per-clause OR).

Doc comment above the function rewritten to describe the actual discriminator, including a named check for
the one fixture this shape could plausibly flip (`gates/grounding-frame-class`'s PINNED
`r2_scoped_conjunct_over_refused`).

No other file touched — the fix is a one-function, ~15-line change; no gate/test file, no CONTRACT, no
mutant (per CONTRACT §13: the defect is the shipped behaviour, the RED itself is the evidence, the
certifying mutant is reviewer-lane work at acceptance).

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -v -run TestGSUP_ChunkMustActuallyBackTheClaim ./gates/grounding-support/
```
**PASS**, all 23 rows required verdict, including the three new RED-at-authoring rows now refused:
`and_joined_quantityless_clause_leading_graft` (`G-SUP-q`), `_medial_graft` (`G-SUP-r`), `_trailing_graft`
(`G-SUP-s`) — all `backs=false`, matching required. Regression floors `G-SUP-t`/`G-SUP-u` and the frozen
`G-SUP-a..p` (`SUP-1`/`SUP-2`/`SUP-3`) all kept their required verdict, unmoved.

**The one fixture this shape could plausibly flip, checked directly:**
`gates/grounding-frame-class` `TestGroundingFrameClass/GFRCr_the_recorded_residual_is_still_the_residual`
— PASS. Its PINNED `r2_scoped_conjunct_over_refused` row ("the pump may fail and the valve opens at 300
psi" ⊢ "the valve opens at 300 psi", must stay `false`) has exactly ONE quantity-bearing segment
("the valve opens at 300 psi") beside a quantity-less hedge, so the new `>=2` threshold leaves it unsplit —
unchanged.

**Full scoped sweep**, every neighbouring grounding/entail gate package (the same list
`REPORT-24GROUND-P38-builder.md` used to verify `SUP-3` didn't regress anything, re-run against this fix):

```
grounding-frame-position, grounding-frame-punctuation, grounding-case, grounding-bare-value,
grounding-negation-count, grounding-determiner, grounding-segmentation, grounding-veto-decision,
grounding-veto-denial-wrapper, grounding-veto-injection, grounding-veto-seam, grounding-support-per-fact,
grounding-support-within-sentence, grounding-scope-baseline, grounding-scope-baseline-fronted,
grounding-frame-class, entail-respawn-reverify, entail-activation
```

All green except three sub-tests that were ALREADY failing on unmodified HEAD, per the prior builder
round's own measurement (`REPORT-24GROUND-P38-builder.md`, confirmed again here by re-reading that report
rather than re-swapping the file, since the symptom, package set, and count all match exactly):

- `gates/grounding-frame-class` `GFRCw_the_class_reaches_the_served_wire`
- `gates/grounding-veto-coverage` `GVCVw_the_frozen_witness_reaches_the_wire` + `GVCVc_report_the_unbacked_line_is_UNKNOWN`
- `gates/provenance-class-closure` `GPCCd_report_the_miscased_line_is_UNKNOWN`

All four share the same symptom: a live-harness "reaches the served wire" arm expects one frozen witness
claim and instead finds `"Once provisioned, the appliance operates fully air-gapped and serves only over
loopback."` — a wiring/fixture-staleness issue in the live-serve harness, nothing to do with
`ChunkBacksClaim`'s content logic, unchanged by this edit either way.

**`api/grounding`'s own package tests** (`go test ./api/grounding/...`): one pre-existing FAIL,
`zz_p17_punctuation_cost_probe_test.go` (a committed disposable probe, `a8a856739`) — the already-named,
already-OPEN `24GROUND-P39` (`admittedBySBLCarveOut`'s 65-span paragraph-crossing hole, condition (6), an
unrelated mechanism from this amendment's condition (3)/`numericGuard` path), which `REVIEW-r182`'s own
"Next" section names as unworked this pass.

**Build + integrity:**

```
CGO_ENABLED=1 go build ./...            # clean
gofmt -l api/grounding/support.go       # clean
sh scripts/citations.sh --check         # violations=0 (cited=360 resolving=355)
sh scripts/lineage.sh --check           # violations=0 (files=375)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
just tripwire                           # deterministic subset GREEN
```

## HOLES

None new. `24GROUND-P39` (the paragraph-crossing/`admittedBySBLCarveOut` hole) and `24CONF-P17` (the same
probe's co-occurrence-not-drop soundness gap) remain OPEN, reviewer lane, as `REVIEW-r182` already named —
untouched by this fix, unrelated mechanism.

## Nothing in CONTRACT/GATES disputed

§11-13 matched the finding cleanly; the fix shape it asks for (per-clause entity binding surviving a mixed
quantity-bearing/quantity-less "and" list, without turning off grounding for the genuine facts beside a
hedge) is exactly what a `>=2`-quantity-bearing split threshold gives, and the two isolating controls
(`G-SUP-t`/`G-SUP-u`) plus the existing `SUP-3` arms were the right regression floor to require.
