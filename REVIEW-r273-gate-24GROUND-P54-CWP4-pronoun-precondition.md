# REVIEW r273 — gate `24GROUND-P54` companion fix — `CWP-4` pronoun-resolution precondition

## Orientation

Fresh session. HEAD at start: `7a9dc908b` ("REVIEWER: gate L3.7 thread memory (T1-T8), CONTRACT-first").
Newest `REVIEW-*.md`: `REVIEW-r272-gate-L3.7-thread-memory.md`. The prover's immediately prior pass
(`60a5dacf5`, PASS 211) filed `24GROUND-P54` (HIGH) against `sharesTopicalContent` — `CWP-3`, the
precondition this same reviewer accepted via mutant pass earlier this window (`7fb4fc60a`) — for an
over-admission: `structuralStopwords` strips every pronoun on both sides of the overlap test, so a second
sentence that refers to the claim's subject BY PRONOUN ALONE shares zero tokens with the claim and
`sentenceContradicts` never even consults the Entailer, regardless of what it would say.

**Work-selection call: `24GROUND-P54` preempts `L3.7`.** `L3.7` is pinned next ("PIN ADDED… `L3.7`… is
the NEXT PRODUCT UNIT"), but the v1-line addendum states plainly: "A new over-admission finding (the
unsafe side, e.g. `24GROUND-P49`) still preempts; a new over-refusal finding found after the bar is met
is filed and queued behind `L3.7`, not in front of it." `24GROUND-P54`'s own row header names itself "an
over-admission — the unsafe side of `docs/00` §3's asymmetry" and its effect is literally the general
work-selection rule's own blocking exception: "a wrong claim served as measured." It gates ahead of
`L3.7`, not instead of it — `L3.7`'s own `gates/L3.7/` stays red and un-touched this round, exactly where
`REVIEW-r272` left it, ready for the builder the moment this row closes or the builder has nothing else.

## What I did

**Read `OPEN-FINDINGS.md`'s `24GROUND-P54` row in full**, then `api/grounding/support.go`'s
`sharesTopicalContent`/`topicalTokenSet`/`structuralStopwords`/`genericVerbs` (CONTRACT §0 contamination
discipline, same reasoning every sibling unit in this arc states — this finding is a fact about what the
shipped precondition can represent, not a fix that code might someday get). Confirmed by reading:
`structuralStopwords` (`support.go:3856`) does carry `"it"`/`"its"`/`"this"`/`"that"`/`"they"`/`"them"`/
`"their"`, exactly as the finding states.

**Measured directly before writing anything** (disposable scratch package `api/grounding/zzdebugcwp54/`,
external package to avoid the `services/entail`↔`api/grounding` import cycle an internal-package scratch
hit first, deleted after — `git status --short` clean before and after):

- The finding's own two pairs (`"The main valve is open."`/`"It is now fully closed."` and `"The primary
  seal holds under load."`/`"It fails completely at peak pressure."`) both argmax `Contradiction` directly
  (`prob=0.998`/`0.998`) and both chunks are wrongly `ChunkBacksClaim == true` (ADMITTED) at HEAD —
  reproduced the finding exactly.
- **Found, not assumed, the adversarial control's shape.** The finding's own row names the needed control
  ("a pronoun-subject unrelated-chunk control") but supplies no pair for it. Tried the obvious shape first
  (pronoun subject, topically unrelated continuation: `"The seal holds."`/`"It ships on Friday."`) — this
  argmaxes `Entailment` (label 0), not `Contradiction`, so it can never reach the poisoning branch
  regardless of any fix and would be a vacuous control. Rejected it and measured a three-sentence shape
  instead: `"The seal holds under load. The mounting bracket was replaced last year. It cracked during
  the stress test."` against claim `"The seal holds under load."` — the trailing pronoun's correct
  antecedent is "the mounting bracket" (the chunk's own immediately preceding sentence), not the claim's
  subject. This measures `ChunkBacksClaim == true` at HEAD (correctly, by accident of the current code's
  blindness to pronouns) and is the real adversarial case: a fix that resolves every bare pronoun to
  "whatever the claim is about" rather than to the sentence's own true antecedent would wrongly poison it.
- **Found and separately logged, not folded into the gate, a pre-existing residual the finding's own pairs
  don't isolate.** `"The widget passed inspection."`/`"The widget failed to ship on time."` — a same-
  subject pair with NO pronoun at all — argmaxes `Contradiction` at `prob=0.999` despite the two sentences
  not actually contradicting. Reproduces identically with or without a pronoun, so it is a pre-existing
  model-calibration residual independent of `CWP-4`, not something this fix can or should absorb. Recorded
  as CONTRACT §4 item 7 rather than silently dropped or wrongly gated under `CWP-4`'s own control.

**Amended `gates/grounding-contradiction-wire/CONTRACT.md`** (unit already ACCEPTED — twice, `CWP-1`/`-2`
then `CWP-3` — so this is an amendment with a recorded reason, same channel `D-35` used for the `CWP-3`
amendment itself): `CWP-4` corollary added to §1, choosing fix shape (a) from the finding's own two named
options (bounded pronoun resolution) over (b) (fall through unconditionally) because (b) reopens
`24GROUND-P51`'s own unrelated-pair miscalibration risk for every pronoun-subject sentence — a strictly
wider regression than (a)'s. Three new arms in §2/§3 (`G-CWP-pronoun` the finding, reused verbatim from
`24GROUND-P54`'s own pair; `G-CWP-pronoun-sanity` the honesty check, same posture as `G-CWP-sanity`;
`G-CWP-ctl-pronoun-wrongantecedent` the new adversarial control, measured by this reviewer since the
finding names the control's shape but not a pair). Three residuals added (§4 items 7/8/9: the no-pronoun
model-miscalibration residual, no demonstrative/plural pronoun survey, no multi-hop chain certification).
Two mutants added to §5 (items 5/6: resolution-step-deleted, resolve-to-claim-not-sentence), both load-
bearing against the status quo and the one naive mechanism `CWP-4` names.

**Extended `gates/grounding-contradiction-wire/g_cwp_contradiction_wire_test.go`** with the three new row
sets and three new subtests. No existing row, case, or activation code touched.

## Verified RED

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-contradiction-wire/...
--- FAIL: TestGroundingContradictionWire
    --- PASS: GCWPsanity_the_real_backend_argmaxes_contradiction_on_these_pairs
    --- PASS: GCWPneg_a_direct_same_subject_negation_must_poison_the_chunk
    --- PASS: GCWPctl_an_unrelated_second_sentence_must_stay_admitted
    --- PASS: GCWPctlgeneric_a_shared_generic_word_alone_must_not_poison
    --- PASS: GCWPpronounsanity_the_real_backend_argmaxes_contradiction_on_these_pairs
    --- FAIL: GCWPpronoun_a_pronoun_subject_direct_negation_must_poison_the_chunk
          pronoun_valve: got ADMITTED, want REFUSED
          pronoun_seal: got ADMITTED, want REFUSED
    --- PASS: GCWPctlpronounwrongantecedent_a_pronoun_resolving_elsewhere_must_not_poison
```

All four pre-existing arms (`CWP-1`/`-2`/`-3`, already-accepted) stay green, unmodified. Only the new
finding arm is red, by construction — the defect is already live in shipped code, not something this
gate needed a fix to provoke. The new control and sanity arms are green at authoring, exactly as predicted
and measured before this CONTRACT was amended. Tree confirmed clean (`git status --short`: only
`CONTRACT.md` and the test file changed) before and after the scratch measurement.

## Integrity checks

```
sh scripts/citations.sh --check   → violations=0
sh scripts/lineage.sh --check     → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
```

## The builder was right about something, named plainly

Not this round specifically, but worth restating since it governed how this row was picked up: the
builder's round-4 report (`a316907a1`) correctly identified that `L3.7` had nothing to build on yet and
that the `24GROUND-P52` family was still reviewer-gated — it did not invent work or guess at a CONTRACT
shape. That discipline (stop and say "nothing here" rather than reach) is exactly why this session could
trust the queue state at orientation instead of re-deriving it.

## My own error, named

My first scratch probe (`api/grounding/zzdebugcwp54_test.go`, internal `package grounding`) hit an import
cycle (`entail` → `grounding` via `activate.go`) that every sibling unit's own `g_cwp_*_test.go` already
avoids by living in an external test package. Should have checked that pattern first instead of
discovering it by a failed `go test`. Corrected by moving the scratch probe to its own package
(`api/grounding/zzdebugcwp54/`), matching `gates/grounding-contradiction-wire`'s own test file.

## Next

Builder-lane: green `CWP-4` — a bounded pronoun-resolution step before `sharesTopicalContent`'s
comparison runs, per CONTRACT §1's own text (resolve a bare personal/demonstrative pronoun subject to the
sentence's own immediately preceding sentence's topical subject, never to the claim). Reviewer-lane, still
owed this session per `KEEP THE BUILDER FED`: once this row is either built-and-accepted or the builder
has no other unblocked work, `L3.7`'s already-gated `gates/L3.7/` (T1–T8, `REVIEW-r272`) is next in line —
nothing here changes its red state or its CONTRACT.
