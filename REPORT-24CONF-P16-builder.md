# REPORT — `24CONF-P16` builder-lane follow-up (delegated, 2026-09-21)

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `e7c87ceb0` — `REVIEW-r179-reconcile-24CONF-P16.md`. The reviewer measured that the P17 cost probe's
48 `REFUSED → ADMITTED` spans (prover pass 186, `24CONF-P16`, HIGH) are all substrings of one shipped
sentence, already the intended, already-accepted effect of `SBL-1`/`SBLF-1`'s baseline-qualifier carve-out
(`D-13`/`D-14`). Reviewer-lane portion discharged there; the residual, named explicitly as the next builder's
job: **reword** (not strike) the three still-uncorrected "safe by construction" citations — the probe's own
comment/`t.Fatalf`, `REPORT-24GROUND-P17-builder.md:133-134`, and `support.go:2571`'s monotonicity-proof
comment — to name the exception.

## What I built

**`api/grounding/support.go`** — inserted a paragraph directly after the condition (6) monotonicity proof
("AND IT CANNOT TURN A REFUSAL INTO AN ADMISSION…") naming SBL-1/SBL-2 and dropsFrontedAdjunct's SBLF-1/
SBLF-2 as the proof's one deliberate, later, closed exception, and forward-pointing to the probe's new
`admittedBySBLCarveOut`. The proof's own wording is untouched — it is still true outside that class — only
its *scope* is now stated.

**`api/grounding/zz_p17_punctuation_cost_probe_test.go`**:
- Header comment gets a new paragraph (mirroring the existing 24GROUND-P22 one) naming the SBL/SBLF carve-out
  as a second, later, *intentional* widening of admission, distinct from every other change the differential
  already absorbs.
- Added `admittedBySBLCarveOut(sentence, span string) bool`, which applies the SAME discriminator
  `dropsScopeAdjunct`/`dropsFrontedAdjunct` do (a flagged value in the claim, `valueFlagWords`, plus a
  dropped adjunct headed by a `baselineConditionMarkers` word, via the exported `scopeAdjunctHeadLen`/
  `frontedLeadIsBaselineCondition`) rather than a re-derived guess, so a future change to either list is
  picked up here without a second edit.
- `measure()` now splits `newlyAdmitted` into `explained` (the named carve-out) and `unexplained`, logs both
  counts and lists, and `t.Fatalf`s only on `unexplained`.

**`REPORT-24GROUND-P17-builder.md`** — appended a dated correction under the original "claimed safe by
construction" sentence (not struck), pointing at `24CONF-P16`/`REVIEW-r179` and stating the narrowed scope.

## What I measured — RUN, not assumed

```
CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPEDCorpus -v
```

**PER SENTENCE granularity: exactly reconciled.** 48 newly admitted, 48 explained by
`admittedBySBLCarveOut`, 0 unexplained — matches the reviewer's own re-measurement in `REVIEW-r179` exactly,
independently reproduced by a different code path (a discriminator, not a hand-count).

**PER PARAGRAPH granularity: still RED, and it is a NEW hole, not this one.** 117 newly admitted, only 52
explained by the SBL/SBLF carve-out, **65 unexplained**. This is not something I introduced: the original
probe's `t.Fatalf` fired on the FIRST `measure()` call (per-sentence, the 48) and `runtime.Goexit()`'d the
test before the SECOND call (per-paragraph) ever ran — so this 65 has been sitting there, silently masked by
the very failure `24CONF-P16` was filed against, for as long as the paragraph-granularity measure has existed
alongside a failing sentence-granularity one. Fixing the masking failure is what exposed it.

## HOLE — filed here per this arc's own convention (self-disclose, do not silently patch)

**`admitsBlockRelocation` (`SUP-2`, `24GROUND-P37`, accepted in `gates/grounding-support`) admits
paragraph-crossing spans manufactured by the probe's own contiguous-projection method, on corpus text with
a repeated leading structural token.** Diagnosed on two isolated cases (debug harness, deleted before this
report, `git status --short` confirms no trace):

- Chunk `"Bolt B-449 (main housing) torques to 12.7 Nm. Bolt B-450 (access cover) torques to 8.2 Nm. …"`,
  span `"torques to 12.7 Nm. Bolt"` (crosses from sentence 1 into sentence 2's leading token). `before=false,
  now=true`, and the single sentence `"Bolt B-449 (main housing) torques to 12.7 Nm."` alone admits it now.
- Chunk `"Step 1: … Step 2: … Step 3: vent the secondary loop through the relief manifold; the relief set
  point is 34 bar. Step 4: …"`, span `"is 34 bar. Step"` (crosses from sentence 3 into sentence 4's leading
  token). Same shape: the single sentence containing `"…is 34 bar."` alone admits it now.

Both spans keep every content token of a single original sentence AND one extra token (`bolt`/`step`) that
recurs as that sentence's OWN leading word — order condition (3)'s plain bigram-adjacency test refuses both
(the extra token's bigram is not adjacent within the sentence), but `admitsBlockRelocation`'s "one contiguous
block excised and moved elsewhere" backstop reads the leading `bolt`/`step` as a relocatable block, same
shape as the genitive/PP alternation it was built for, and admits. The 65 unexplained spans are dominated by
exactly this pattern on the two list/enumeration-style corpus paragraphs (repeated `Bolt`/`Step N:` tokens);
I did not exhaustively classify all 65, only enough to be confident the mechanism is `SUP-2`, not `SBL`/
`SBLF` or anything P17 touched.

**This is unrelated to `24CONF-P16` and I have not tried to fix it or explain it away in
`admittedBySBLCarveOut`.** It is a different accepted, gated unit's backstop (`gates/grounding-support`,
`G-SUP`), over-permissive on a shape this probe's own methodology (crossing a sentence boundary inside a
paragraph) manufactures rather than a shape a real claim would ever be. Whether that shape is reachable
field-real (a model paraphrasing across a list boundary) is unmeasured — named as a hole, not assumed either
way. The probe is left honestly RED at paragraph granularity; forcing it green by widening
`admittedBySBLCarveOut` to also swallow this would be exactly the "reword becomes a strike" failure mode
`REVIEW-r179` was careful not to fall into, aimed at a class I have not verified is safe.

## Verification

```
sh scripts/citations.sh --check      # violations=0
sh scripts/lineage.sh --check        # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
CGO_ENABLED=1 go build ./...          # ok
```

No `gates/` file touched. No `docs/00`-`02` file touched.

## Disposition

`24CONF-P16`'s builder-lane residual (the three-comment reword) is done and RUN-verified exact against the
reviewer's own 48-span measurement. `Status` is Dave's/the audit channel's to set. A fresh finding is owed for
the newly-surfaced `SUP-2`/`admitsBlockRelocation` paragraph-crossing hole above — not filed to
`OPEN-FINDINGS.md` by me (audit-channel-owned, `OPEN-FINDINGS.md` §"the rules"); named here for the prover/
reviewer to pick up and re-measure independently, same as this arc's prior "Hole N" self-disclosures.
