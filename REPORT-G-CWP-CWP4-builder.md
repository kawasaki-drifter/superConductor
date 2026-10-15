# REPORT — builder, `gates/grounding-contradiction-wire` (`G-CWP`), `CWP-4` pronoun-resolution precondition

## What I built

`api/grounding/support.go`'s `sharesTopicalContent` is a bag-of-words membership test, and
`structuralStopwords` strips every personal/demonstrative pronoun on both sides of it. `24GROUND-P54`
measured that this leaves a pronoun-subject sentence ("The main valve is open. **It** is now fully
closed.") sharing zero surface tokens with the claim by construction, so `sentenceContradicts` never even
reaches the Entailer for it — the contradiction guard is silently inert on this shape.

Added, per `CONTRACT.md` `CWP-4`'s own text (shape (a), bounded pronoun resolution, not shape (b),
fall-through):

- `pronounSubjects map[string]bool` — the seven forms (`it`/`its`/`this`/`that`/`they`/`them`/`their`)
  `structuralStopwords` already treats as structural. Reused verbatim, not a second list — the same
  "one question, one tokeniser" rule `24GROUND-P19` states for `contentTokenOf`/`contentTokens`.
- `containsPronounSubject(sentence string) bool` — true iff any field of `sentence`, trimmed of
  surrounding punctuation and lowercased, is in `pronounSubjects`.
- `sharesTopicalContentResolved(sentence, precedingSentence, claim string) bool` — the new precondition
  `sentenceContradicts` calls instead of `sharesTopicalContent` directly:
  1. Try the existing `sharesTopicalContent(sentence, claim)`. If it finds overlap, done (`true`) — this
     is every pre-`CWP-4` case, unchanged.
  2. Otherwise, only if `precedingSentence != ""` AND `containsPronounSubject(sentence)`, retry the SAME
     comparison with `precedingSentence` standing in for `sentence` — i.e. resolve the pronoun to the
     chunk's own immediately preceding sentence's topical content.
  3. Never falls back to the claim. That is the naive mechanism `CWP-4` names as insufficient and
     `G-CWP-ctl-pronoun-wrongantecedent` is the control against.
- `sentenceContradicts` gained a `precedingSentence string` parameter (now
  `func (v Veto) sentenceContradicts(ctx, sentence, precedingSentence, claim string) bool`), used only to
  call `sharesTopicalContentResolved`. The actual `Entails` call still runs on the raw `sentence`/`claim`
  text, unchanged — only the topical-overlap *precondition* resolves the pronoun; the entailment judgment
  itself is untouched.
- Both `ChunkBacksClaim` and `ChunkEntailmentScore` (the two callers of `sentenceContradicts`) now track a
  `prevSentence` variable across their existing `for _, sentence := range splitSentences(chunkText)` loop
  and pass it through. `ChunkEntailmentScore` needed the identical change: the file's own stated invariant
  (`support.go:369`, `ChunkBacksClaim(t,c) == (ChunkEntailmentScore(t,c) >= Threshold)`) would otherwise
  break the moment the two functions' contradiction preconditions diverged.

No other function touched. `sharesTopicalContent`, `topicalTokenSet`, `genericVerbs`, `entityGuard`,
`claimContentFloor`, `factBacks`, `sentenceBacks`, `splitSentences` are all byte-for-byte unchanged.

## Gates' state

```
CGO_ENABLED=1 go build ./...                                                          -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-contradiction-wire/...
    GCWPsanity_the_real_backend_argmaxes_contradiction_on_these_pairs                    -> PASS (unchanged)
    GCWPneg_a_direct_same_subject_negation_must_poison_the_chunk                         -> PASS (unchanged)
    GCWPctl_an_unrelated_second_sentence_must_stay_admitted                              -> PASS (unchanged)
    GCWPctlgeneric_a_shared_generic_word_alone_must_not_poison                           -> PASS (unchanged)
    GCWPpronounsanity_the_real_backend_argmaxes_contradiction_on_these_pairs             -> PASS (unchanged)
    GCWPpronoun_a_pronoun_subject_direct_negation_must_poison_the_chunk                  -> PASS (was RED, now green — CWP-4)
    GCWPctlpronounwrongantecedent_a_pronoun_resolving_elsewhere_must_not_poison           -> PASS (unchanged, stayed green through the fix)
```

All seven arms green against the real, pinned on-box entailer (`gates/entail-pin/loadout-entail.json`), no
stub involved. `G-CWP` was already ACCEPTED (twice — `CWP-1`/`-2`, then `CWP-3`); this is a companion-fix
round on an amended CONTRACT, same as `CWP-3`'s own round was. The reviewer's `CWP-4` mutant pass
(`CONTRACT.md` §5, items 5–6) is owed and not run by me, per `docs/03` §3/§7.

**Sibling gates re-run, unaffected** (same file, same precondition's call graph upstream of
`sentenceContradicts`, and the parallel `ChunkEntailmentScore` path `G-BKP`/`G-FPR` exercise):

```
go test -tags gate -count=1 ./gates/grounding-backend-parity/...       -> ok
go test -tags gate -count=1 ./gates/grounding-frame-precision/...      -> ok
go test -tags gate -count=1 ./gates/grounding-coordinated-disjunct/... -> ok
go test -tags gate -count=1 ./gates/grounding-support/...               -> ok
```

## Integrity checks

```
sh scripts/citations.sh --check                      -> violations=0
sh scripts/lineage.sh --check                         -> violations=0
go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
just tripwire                                         -> TRIPWIRE: deterministic subset GREEN
```

## A pre-existing, unrelated red I found and did NOT touch

`CGO_ENABLED=1 go test ./api/grounding/...` (no `gate` tag — these are *my own* ad hoc tests per `docs/03`
§3, "they do not count") shows the same 4 failures `REPORT-G-CWP-builder.md`'s own "pre-existing, unrelated
red" section already named at the `CWP-3` round: `TestChunkEntailmentScoreWithFallbackDocScoped_
ProductionWiring`, `TestZeroReason_Native_NonEntailment_CarriesRawProb`, `TestZeroReason_Native_
EntailerError`, `TestZeroReason_Native_ScoreAboveZero_ReasonAbsent`,
`TestZeroReason_Native_HighestProbWins_NotLastWriteWins`. **Re-verified pre-existing, not caused by this
change**: swapped `support.go` for the HEAD (`7a9dc908b`) version via a repo-local file copy (not
`git checkout`), re-ran the same five tests — identical failures, identical messages, with none of this
round's code present. Not filed as a new finding (already known, unrelated to `CWP-4`); re-confirmed here
so it isn't mistaken for a regression this round introduced.

## HOLES

1. **CONTRACT §4 item 7 (the no-pronoun model-calibration residual) is confirmed still live and untouched,
   as the CONTRACT itself predicts.** `"The widget passed inspection."`/`"The widget failed to ship on
   time."` (no pronoun, same subject, does not actually contradict) still argmaxes `Contradiction` at the
   real backend and is a separate, pre-existing miscalibration this fix neither worsens nor fixes — not
   re-measured by me beyond trusting the reviewer's own measurement at authoring, since `CWP-4`'s own text
   is explicit that this is out of scope.
2. **CONTRACT §4 item 8 (demonstrative/plural pronoun survey) is not separately measured by this round's
   fixture, and I did not add a measurement beyond it.** `pronounSubjects` covers all seven forms named in
   `CWP-4`'s own property text (`it`/`its`/`this`/`that`/`they`/`them`/`their`) by construction — every form
   `structuralStopwords` carries — so the resolution mechanism itself does not special-case "it" alone the
   way the fixture's two rows might suggest; only the FIXTURE is narrow, not the fix. Worth naming so a
   future reader doesn't assume the mechanism is "it"-only from the test file alone.
3. **CONTRACT §4 item 9 (multi-hop pronoun chains, a pronoun whose antecedent is itself a pronoun) is
   genuinely unhandled, not just unmeasured.** `sharesTopicalContentResolved` resolves exactly ONE hop (the
   immediately preceding sentence); if that preceding sentence is ITSELF a bare pronoun subject with no
   topical content of its own, the resolved comparison is against an empty-ish topical set and the fix
   degrades to the pre-fix behaviour (no overlap found, stays ADMITTED) rather than chasing the chain
   further back. `CWP-4` names this as out of scope; recording it here as a real mechanism limit, not a
   test gap.
4. **The first-sentence-pronoun case (no preceding sentence to resolve to) is not named by `CWP-4` and not
   separately fixtured.** `sharesTopicalContentResolved` falls through to the pre-fix (no-overlap, stays
   ADMITTED) result when `precedingSentence == ""`. This is the conservative direction (fails toward
   admission of a chunk with nothing to poison it on, not toward a wrong refusal), consistent with every
   other named residual's own safe-direction reasoning in this file, but it is a real case the fixture does
   not exercise.

## What I think is right in `CONTRACT.md`, named rather than silently accepted

Same observation `REPORT-G-CWP-builder.md` made for `CWP-3`: naming the two controls first
(`G-CWP-pronoun` ruling out "pronouns stay exempt", `G-CWP-ctl-pronoun-wrongantecedent` ruling out "resolve
every pronoun to the claim") left exactly one shape standing — resolve to the chunk's own immediately
preceding sentence, never the claim — before I wrote a line. Nothing in `CWP-4`'s text struck me as wrong.
