# REVIEW r260 — accept `24GROUND-P43` (`gates/grounding-frame-precision`, `G-FPR`) mutant pass; gate `24GROUND-P44` (`gates/grounding-contradiction-wire`, `G-CWP`)

## Orientation

`HEAD` at session start: `b22a02538` (REVIEWER r259: gate `24GROUND-P43`). Working tree carried a dirty,
uncommitted builder fix in `api/grounding/support.go` with no `TODO`/`REPORT` — the exact "second round
running dirty" pattern `REVIEW-r255`/`r256` already named for `24GROUND-P41`. While orienting, the
operator's session hand committed the builder's fix on its behalf (`807491982`), replayed the live evidence
against it, and filed a new finding (`24GROUND-P45`) plus a fresh replay record (`6fa30749e`) — all before
this review act. `git log --oneline -8` and `OPEN-FINDINGS.md` rows `24GROUND-P43`/`-P44`/`-P45` read after
that landed, not before, so this round's phase determination reflects the state as committed, not as first
observed.

## Phase determination

**`gates/grounding-frame-precision` (`G-FPR`, `24GROUND-P43` mechanisms B/C): green, fix committed, no
`TODO`/`REPORT` filed but the fix itself landed (`807491982`) — Phase A, ACCEPTANCE.** `CONTRACT.md` §6
names two owed mutants; neither existed. Wrote and certified both (below).

**`24GROUND-P44` (prover pass 206, HIGH, no gate): Phase C/§4, gate the next unit** — exactly what
`REVIEW-r259`'s own "Next" section named as the following round's work, deferred then specifically because
it had not yet been independently reproduced. Reproduced it myself this round (below) before authoring
anything, the same discipline just applied to `-P43`.

**`24GROUND-P45` (operator's session hand, HIGH for dogfood, filed mid-session, explicitly routed
"Reviewer lane to gate"): not actioned this round** — see "Next." Both `-P44` and `-P45` are HIGH;
`-P44` was already in progress (named as this round's target by `r259`) before `-P45` existed, and
finishing one HIGH unit's gate-and-measure cleanly outranked switching mid-round.

## What I did — `G-FPR` acceptance

Confirmed the committed fix still measures as `CONTRACT.md` §3 predicts:

```
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingFramePrecision ./gates/grounding-frame-precision/
  GFPRlex_...:  PASS
  GFPRreal_...: PASS
```

**Isolated the fix's three components before writing mutants**, rather than assuming "the diff" is one
indivisible change: temporarily reverted just the `structuralStopwords` "they"/"something" addition
(the file was fully committed/clean, so the revert-and-restore was done with `git status --short` confirmed
clean before and after, no destructive `git` command). Confirmed this alone reds `GFPRlex`'s `hom_states`/
`hom_target` rows (the lexical-fallback coverage path, `contentTokenOf`) while leaving `GFPRreal` and
`G-FPR-ctl` untouched — the third, independently-load-bearing half of the fix, alongside the
`frameOperatorSenseActive` sense-check and the `dropsScopeAdjunct` purpose-gerund carve-out.

Wrote both mutants `CONTRACT.md` §6 predicted:

- `gfpr-revert-the-discriminator.sh` — reverts all three components (sense-check, gerund carve-out,
  pronoun/placeholder stopwords) to the bare lexicon/bound membership test `-P43` was filed against.
- `gfpr-widen-to-swallow-controls.sh` — widens past the genuine distinction instead of reverting it:
  `frameOperatorSenseActive` made to report every lexicon word non-epistemic, unconditionally, regardless
  of context — "stop checking this lexicon at all" wearing a narrower disguise (`FPR-2`).

**Verified, foreground, to completion, scoped to the unit:**

```
sh scripts/mutants.sh --apply-all gates/grounding-frame-precision
  gfpr-revert-the-discriminator.sh:    RED (gate TestGroundingFramePrecision caught it; GREEN before)
  gfpr-widen-to-swallow-controls.sh:   RED (gate TestGroundingFramePrecision caught it; GREEN before)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`G-FPR` is DONE (§3's own bar: every mutant makes its gate red). **This closes `G-FPR` as its own narrow
unit only** — mechanisms B and C of `24GROUND-P43`, nothing else. `24GROUND-P43` as a whole stays OPEN,
noted in `OPEN-FINDINGS.md` (see below): the operator's own post-fix replay (`24GROUND-P45`) measured 9 of
the original 13 wrongly-refused true claims still refused, all mechanism A, explicitly out of `G-FPR`'s
scope since authoring (`CONTRACT.md` §5 residual 1).

## What I did — gating `24GROUND-P44`

**Measured first, before authoring anything** (unavoidable contamination, same as `G-BKP`'s and `G-FPR`'s
own §0: `sentenceContradicts`/`cmd/scd-entail/main.go` are existing shipped code, and the property cannot
be stated without reading what they do today). Built a disposable scratch package (`zzcwpscratch/`,
deleted after, `git status --short` clean before and after), activated the real on-box entailer via
`entail.NewClient` against the pinned loadout (`ops/24RETR-P19-evidence/loadout-entail.json`, `D-29`'s
pins), and independently reproduced prover pass 206's own measurement rather than taking the
`AUDIT-FINDINGS-2026-10-12-24GROUND-P44.md` row on faith:

- Four textbook negation pairs put directly to `entail.Client.Entails`: all four argmax to
  `LabelContradiction` (label `2`) with `prob` (the wire's entailment-class value) between `0.0004` and
  `0.0107` — three to four orders of magnitude under the `0.5` threshold, confirming the structural
  argument (`probs[0]+probs[1] >= 1.0` is forced whenever Contradiction wins, leaving `prob < 0.5`
  except at a measure-zero tie).
- Two two-sentence chunks, each with a direct same-subject negation as the second sentence, put through
  `grounding.ChunkBacksClaim` under the real backend: both returned `backed=true` (wrongly ADMITTED) —
  the contradiction guard never fires.
- One unrelated-second-sentence control chunk: `backed=true`, correctly.

Authored `gates/grounding-contradiction-wire/CONTRACT.md` (`G-CWP`, property `CWP-1`/`CWP-2`) and
`gates/grounding-contradiction-wire/g_cwp_contradiction_wire_test.go` (build tag `gate`), three arms:
`G-CWP-neg` (the finding), `G-CWP-ctl` (the control — an unrelated second sentence must stay admitted, so
a fix cannot pass by poisoning every multi-sentence chunk), and `G-CWP-sanity` (the fixture's own honesty
check — puts the same negation pairs directly to the Entailer and asserts the real backend's own argmax is
`LabelContradiction`, so a future fix is never credited for a case the model itself never recognised).
All three fixture classes are reused verbatim from `AUDIT-FINDINGS-2026-10-12-24GROUND-P44.md`'s own
measured probe set — this unit invents no new pairs, the same drift-guard discipline `G-BKP` and `G-FPR`
both already establish for their own fixtures.

No arm names `sentenceContradicts`, `cmd/scd-entail`, or any wire field; no arm prescribes a fix shape (a
second wire field, a redefinition of `prob`'s meaning, or otherwise) — `CONTRACT.md` §6 names two owed
mutants at acceptance precisely because this reviewer does not know which shape the fix will take.

**Verified RED exactly where predicted:**

```
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingContradictionWire ./gates/grounding-contradiction-wire/
  GCWPsanity_...: PASS (both pairs argmax Contradiction)
  GCWPneg_...:    FAIL on 2/2 — neg_seal, neg_valve both got ADMITTED, want REFUSED
  GCWPctl_...:    PASS
```

No mutant is owed yet — `CONTRACT.md` §5 states this explicitly: `G-CWP-neg` is already RED against the
real, shipped product, so the finding is reproduced, not hypothesised.

## Integrity checks, this round

```
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0 (cited=411 resolving=406)
sh scripts/lineage.sh --check                                       # violations=0 (files=415)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
```

`OPEN-FINDINGS.md` edited to append acceptance/gating notes to the `24GROUND-P43` and `24GROUND-P44` rows
(no `Status` closed to anything but their own narrow claim, and `24GROUND-P43`'s row stays `OPEN`); citations
re-checked clean after the edit, diff line count unchanged (2 lines modified in place, 0 added/removed).

## Where prior rounds, and this round's concurrent actors, were right

`REVIEW-r259`'s own "Next" section correctly predicted exactly this round's second half — reproduce
`24GROUND-P44` independently, then gate it — and correctly declined to gate it in the same round under
time pressure rather than trust the prover's report alone. The operator's session hand's mid-round
intervention (committing the builder's orphaned fix on its behalf, replaying live evidence, filing
`24GROUND-P45`) is exactly the same honest "second round running dirty" pattern this repo has now caught
and corrected twice (`24GROUND-P41`/`r255`-`r256`, now `24GROUND-P43`) — flagging it here rather than
treating the clean HEAD I found as something this round produced.

## My own errors, named

None found. One thing I did NOT do that a stricter reading might ask: I did not re-derive whether the
`structuralStopwords` "they"/"something" isolation test I ran (reverting it alone, observing it alone reds
`GFPRlex`'s two rows) also needed to be folded into a THIRD mutant rather than merged into
`gfpr-revert-the-discriminator`'s single combined revert. I judged one combined "revert everything" mutant
plus one "widen" mutant satisfies `CONTRACT.md` §6's two predicted mutants as written, and that a third,
narrower mutant isolating only the stopword half would be additional rigor, not a gap `CONTRACT.md` itself
asks for — recorded as a judgment call, not asserted as the only correct reading.

## Next

1. **Builder**: green `gates/grounding-contradiction-wire`'s `G-CWP-neg` without reopening `G-CWP-ctl`,
   `G-CWP-sanity`, or any already-accepted gate (`gates/grounding-veto-decision` in particular — `G-DEC`'s
   own scripted-stub arms stay untouched and green; this unit supplies the real-backend arm it lacks, it
   does not replace it).
2. **Reviewer, next round**: gate `24GROUND-P45` (mechanism A — heading/bullet/footnote-marker material
   glued into the premise sentence by the ingester) — explicitly routed "Reviewer lane to gate" by the
   filing row, HIGH for dogfood, and the larger share of `24GROUND-P43`'s original over-refusal (9 of the
   13 true claims). `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` already carries the rows with
   premise and expected verdict, named per the row's own text — reuse it, do not re-derive fresh fixture.
3. `24GROUND-P42` (temporal-restriction discriminator) stays parked, lane unassigned, unchanged.
4. Lower in `ops/conductor/ADDENDUM.md` §4's pin, still ungated: `24WALR-P3`, the `R3-5` server half,
   `24ROSTER-P1`, `/v1/posture`, `24INV-P1`, `24MBOM-P2` — not this round's work; `-P44`'s mutant pass
   (once built) and `-P45` are HIGH/actionable and both outrank them per the ADDENDUM's severity-first
   rule.
