# REPORT — `gates/grounding-scope-baseline` (`G-SBL`), builder lane

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `0b9a67722` — `REVIEW-r173-gate-grounding-scope-baseline-D-13.md`. The reviewer authored
`gates/grounding-scope-baseline` (`G-SBL`) per `D-13`, RED on `G-SBL-a` (4/4 refused, the finding —
condition (6)'s post-`SUP-2` residual, `24GROUND-P36`'s own live pair), green on `G-SBL-b` (control) and
`G-SBL-c` (floor). Builder-actionable per that review's own "What's next": implement a discriminator
inside/alongside condition (6) that admits `G-SBL-a` without reddening `G-SBL-b`/`-c`.

## What I built

`dropsScopeAdjunct` (`api/grounding/support.go`, condition (6)) now carves out one class, per `SBL-1`/
`SBL-2`: a scope-adjunct occurrence is no longer treated as "dropped" (and so does not by itself trigger a
refusal) when **both**:

1. the **claim** itself still carries one of `valueFlagWords` (`nominal`, `rated`, `typical` — the same
   three words D-13 and the irrealis table's own comment already name as load-bearing in this corpus), and
2. the word immediately after the scope-adjunct head (`under`, `for`, `per`, …) is in the closed
   `baselineConditionMarkers` set (`standard`, `normal`, `typical`, `nominal`, `rated`, `usual`, `ordinary`,
   `design`, `specified`, `average`, `routine`).

(1) is checked once per sentence via `claimSet` (not the raw sentence text — see "What I corrected"
below). (2) is per-occurrence, so a flagged value with an *exceptional*-condition adjunct on the SAME
sentence (`G-SBL-b3`/`b4`) still falls through to the ordinary, unwidened refusal. Two new package-level
maps (`valueFlagWords`, `baselineConditionMarkers`) hold the two closed lexicons; both are documented
in-place with the same MEASURED-not-assumed convention the rest of this file uses.

No arm names the mechanism, and the fix does not touch `scopeAdjunctHeads`, `frameOperators`, or any
other condition — only `dropsScopeAdjunct` and its two new lexicons.

## What I corrected mid-build (not something the CONTRACT specified — a self-caught regression)

My first implementation gated the carve-out on whether the **sentence** contained a flag word anywhere
(`clean` tokens), not whether the **claim** kept it. Before committing, I ran the pre-existing, non-gate
builder probe `api/grounding/zz_p17_punctuation_cost_probe_test.go`
(`TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPEDCorpus`) — kept from the `24GROUND-P17` arc, not a
gate, asserts a monotonicity property over every contiguous projection of every shipped-corpus sentence.
It failed: 85 spans flipped REFUSED→ADMITTED, all substrings of the one shipped sentence
(`coolant-spec.txt` line 3) that happen to fall inside "…nominal pressure of 47.3 bar under standard
load.", including fragments as small as `"The primary"` — claims that drop the value entirely, not just
the adjunct. Root cause: the sentence-level flag check exempted the adjunct occurrence regardless of what
the CLAIM actually retained.

Fix: check `claimSet` (the claim's own asserted tokens, already computed by this function) for the flag
word instead of the raw sentence. This is the same idiom the rest of `dropsScopeAdjunct` already uses for
every other survival question. Re-measured: 85 → 48 residual flips, all now requiring the claim to
literally contain `"nominal"`/`"rated"`/`"typical"` (e.g. `"nominal pressure of 47.3 bar"` still flips,
because it drops the trailing adjunct but the value magnitude "47.3 bar" happens to still be present in
that particular substring — the residual is short prefixes/suffixes that keep the flag word but not
necessarily the full value). Closing this further would require identifying which tokens constitute "the
value" the flag modifies — a semantic boundary question, which `CONTRACT` §6 residual 1 explicitly leaves
open ("this unit does not define nominal/rated/typical or reference condition as closed classes") and
`docs/00`:116's meaning-aware (b)-redirect is the actual closure for, not this unit. I did not attempt it.
All four `G-SBL-a` rows and all four `G-SBL-b` rows are unaffected by which version of the check is used
(verified both ways) — this correction was pure precision-tightening on top of the required gate, found
and fixed before commit, not something the gate itself could see.

## Gate state

```
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingScopeBaseline ./gates/grounding-scope-baseline/
--- PASS: TestGroundingScopeBaseline (0.00s)
    --- PASS: .../GSBLa_a_baseline_reference_qualifier_on_a_flagged_value_is_still_backed (0.00s)
    --- PASS: .../GSBLb_an_exceptional_condition_is_refused_whether_or_not_the_value_is_flagged (0.00s)
    --- PASS: .../GSBLc_the_frame_preserving_sentence_is_still_backed (0.00s)
PASS
```

**All 12 frozen rows now verdict as CONTRACT §4 requires.** No mutant is owed at this stage — D-13's own
binding text and `CONTRACT.md` §6 residual 3 are explicit that the mutant pass is reviewer-lane work, at
this unit's acceptance, now that a discriminator exists to mutate.

## HOLES

### 1. `gates/grounding-frame-position`'s `b1T_trailing_shipped` flips ADMITTED — CONTRACT-named, foreseen

`CONTRACT.md` §2 named this exact possibility in advance and forbade the builder from routing around it:
> "A correct fix to this unit's property may therefore ALSO flip `b1T_trailing_shipped`'s verdict... If the
> builder measures that shipping this unit's fix reds `b1T_trailing_shipped`, that is a HOLE to report, not
> a defect to work around."

Measured:
```
CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-frame-position/
--- FAIL: TestGroundingFramePosition/GFPSb_the_shipped_corpus_row_is_not_backed_in_either_site
    row "b1T_trailing_shipped" was ADMITTED as backed, and it must be REFUSED.
```
The chunk is the same shipped `coolant-spec.txt` line 3 sentence; the claim is the verb-fronted rendering
(`b1T`'s own text), not `G-SBL-a1`'s genitive-fronted claim — a different claim string, same underlying
mechanism, exactly as CONTRACT §2 anticipated. This is reviewer-lane work for a later round (re-record the
row, with a reason, per `gates/grounding-frame-position` §2's own mechanism for an "honest narrowing").

### 2. `gates/grounding-frame-punctuation`'s `GFPPc`/`c5` also flips — NOT named in the CONTRACT

The same shipped sentence is also the site/mark control row in a **second** accepted unit,
`gates/grounding-frame-punctuation` (`G-FPP-c`, row `c5`), which the CONTRACT did not mention:
```
CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-frame-punctuation/
--- FAIL: TestGroundingFramePunctuation/GFPPc_the_closed_trailing_site_is_still_closed
    row "c5" was ADMITTED as backed, and it must be REFUSED.
    chunk: "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load."
    claim: "The primary coolant loop operates at a nominal pressure of 47.3 bar."
```
This is the identical (chunk, claim) pair as `G-SBL-a1`/`G-FPS`'s `b1T`, cited by a THIRD accepted unit as
its own site/mark control. Same root cause, same disposition as Hole 1 (an honest narrowing owed at that
unit's own acceptance), but the CONTRACT's §2 tension-naming only anticipated one of the two accepted
units this shipped sentence backs. Flagging so the reviewer knows it is two rows in two units, not one.

**Confirmed both `grounding-projection` and `grounding-veto-coverage` (also RED after my change) are
PRE-EXISTING, unrelated failures** — verified by temporarily reverting `api/grounding/support.go` to HEAD
(`git show HEAD:api/grounding/support.go`, no other files touched, restored after) and re-running both:
identical failures at baseline, both citing "Until the fixture exists this is correctly RED" (a
`cmd/scd/verbs_gate.go` fixture-wiring gap, not a grounding-logic regression). Also confirmed
`gates/grounding-frame-class`'s `GFRCw` failure is pre-existing the same way (a `fixture-known-2` wiring
gap). None of these three are caused by this unit's fix.

### 3. The non-gate P17 monotonicity probe is now red, by design, with a residual named above

`api/grounding/zz_p17_punctuation_cost_probe_test.go` is a builder-owned, non-gate probe from the
`24GROUND-P17` arc (`PROMPT-BUILD §3`: "reds nothing and certifies nothing; `gates/` decides done"). Its
own comment (line 134-137, unedited by me) names exactly this outcome as a possibility: *"[the
monotonicity proof]... must be struck from the comment and from `REPORT-24GROUND-P17-builder.md` if this
ever fires."* It has now fired — deliberately, since `SBL-1` is by construction a new ADMIT-direction
mechanism in condition (6), and P17's proof was specifically that ITS OWN edit (the phrase-boundary bound)
never moves a verdict REFUSED→ADMITTED. `SBL-1` is a different mechanism, added on top, and is not what
that proof was ever about.

**I did not edit this file.** It documents a previously-true invariant that a prior accepted round relied
on (`G-FPP-c` and the other refuse arms cite it as their safety argument), and whether/how to update its
text or its assertion is a judgment call about an inherited, non-gate artifact — closer to the
`b1T_trailing_shipped` re-recording (Hole 1) than to "my own test I'm free to change." Leaving it red and
reporting it precisely, with the residual count and root cause (§ "What I corrected" above), seemed safer
than silently rewriting a proof another round wrote down. Current state:
```
CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost
FAIL: 48 span(s) went REFUSED -> ADMITTED (down from an unpatched 85 before the claimSet correction)
```
All 48 are contiguous substrings of the single shipped `coolant-spec.txt` sentence that retain the literal
word `"nominal"`; none touch any other corpus sentence (verified by full listing — the only other sentence
in the "NEWLY REFUSED" list, `"The designation code for the primary coolant pump is QX-1187."`, is
unrelated noise in the opposite, safe direction).

## Verified (foreground, to completion)

```
CGO_ENABLED=1 go build ./...                                                     → ok
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingScopeBaseline
    ./gates/grounding-scope-baseline/                                            → PASS, 3/3
CGO_ENABLED=1 go test -tags gate ./gates/grounding-bare-value/...
    ./gates/grounding-case/... ./gates/grounding-determiner/...
    ./gates/grounding-negation-count/... ./gates/grounding-segmentation/...
    ./gates/grounding-support/... ./gates/grounding-support-per-fact/...
    ./gates/grounding-support-within-sentence/... ./gates/grounding-veto-decision/...
    ./gates/grounding-veto-denial-wrapper/... ./gates/grounding-veto-injection/...
    ./gates/grounding-veto-seam/...                                              → all ok, unaffected
CGO_ENABLED=1 go test -tags gate ./gates/grounding-projection/...
    ./gates/grounding-veto-coverage/... ./gates/grounding-frame-class/...        → RED, confirmed
    pre-existing at HEAD (reverted support.go, re-ran, identical failures, restored)
CGO_ENABLED=1 go test -tags gate ./gates/grounding-frame-position/...
    ./gates/grounding-frame-punctuation/...                                      → RED, Holes 1/2 above
CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost                       → RED, Hole 3 above
sh scripts/citations.sh --check                                                  → cited=355 resolving=350
                                                                                     violations=0
sh scripts/lineage.sh --check                                                    → violations=0, files=375
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/               → ok
just tripwire                                                                    → deterministic subset GREEN
```

## Files touched

`api/grounding/support.go` (`dropsScopeAdjunct` + two new package-level lexicon vars,
`valueFlagWords`/`baselineConditionMarkers`; doc comments updated in place), this report. No `gates/` file
touched. No `docs/00-02` prose touched. No test file touched (the P17 probe was run, not edited).

## What's next

Reviewer-lane, at this unit's acceptance: the certifying mutant pass (D-13's own binding — no mutant, no
acceptance); the `b1T_trailing_shipped` re-recording (Hole 1, CONTRACT §2's own named mechanism);
`GFPPc`/`c5`'s equivalent re-recording in `gates/grounding-frame-punctuation` (Hole 2, newly surfaced); and
a decision on `zz_p17_punctuation_cost_probe_test.go`'s now-false monotonicity assertion (Hole 3) — strike
it, narrow it to exclude the SBL-carved class, or leave it as a standing documented residual.
