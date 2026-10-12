# REPORT — builder, `gates/grounding-contradiction-wire` (`G-CWP`), `CWP-3` topical/entity-overlap precondition

## What I built

`api/grounding/support.go`'s `sentenceContradicts` now checks `sharesTopicalContent(sentence, claim)`
BEFORE consulting the Entailer — shape (c) from `D-35`'s ruling, the recommended starting candidate. If
`sentence` and `claim` share no content token outside a new `genericVerbs` lexicon, `sentenceContradicts`
returns `false` without calling `Entails` at all (same "precondition checked once before the Entailer is
consulted" posture `entityGuard`/`claimContentFloor` already have, mirrored here at sentence-pair rather
than chunk scope, per `CWP-3`'s own text).

Added:
- `sharesTopicalContent(sentence, claim string) bool` — true iff the two share a content token (via the
  existing `contentTokens`) that is not a `genericVerb`.
- `topicalTokenSet(s string) map[string]bool` — `contentTokens` as a set, minus `genericVerbs`; the other
  side of the same membership test, built the same way (not a second tokeniser, `24GROUND-P19`'s rule).
- `genericVerbs map[string]bool` — a closed, named lexicon of light/topic-incidental verbs ("used", "use",
  "make", "take", "give", "show", "provide", "based", "related", "known", "called", "found", "include",
  "contain", and their inflections), in the same style as the file's existing `structuralStopwords`/
  `frameOperators` lexicons. Deliberately a CLASS, not a one-word patch keyed to `"used"` — `CONTRACT.md`
  §4 residual 5 names that risk directly, and the doc comment states the list is open to future widening
  by a fresh measured case, the same posture `structuralStopwords` itself documents.

No other function touched. `entityGuard`, `claimContentFloor`, `factBacks`, `sentenceBacks`, `ChunkBacksClaim`'s
own call sites are byte-for-byte unchanged.

## Gates' state

```
CGO_ENABLED=1 go build ./...                                                          -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-contradiction-wire/...
    GCWPsanity_the_real_backend_argmaxes_contradiction_on_these_pairs    -> PASS (unchanged)
    GCWPneg_a_direct_same_subject_negation_must_poison_the_chunk        -> PASS (was RED, now green)
    GCWPctl_an_unrelated_second_sentence_must_stay_admitted             -> PASS (was RED post-24GROUND-P51, now green)
    GCWPctlgeneric_a_shared_generic_word_alone_must_not_poison          -> PASS (was RED, now green — CWP-3)
```

All four arms green against the real, pinned on-box entailer (`gates/entail-pin/loadout-entail.json`), no
stub involved. `G-CWP` has never been accepted — this is the first time the gate itself is green; the
reviewer's mutant pass (`CONTRACT.md` §5, items 1–4) is owed and not run by me, per `docs/03` §3/§7.

**Sibling gates re-run, unaffected** (same file, same precondition's call graph upstream of
`sentenceContradicts`):

```
go test -tags gate -count=1 ./gates/grounding-backend-parity/...      -> ok
go test -tags gate -count=1 ./gates/grounding-frame-precision/...     -> ok
go test -tags gate -count=1 ./gates/grounding-coordinated-disjunct/... -> ok
go test -tags gate -count=1 ./gates/grounding-veto-decision/...        -> ok
```

## Integrity checks

```
sh scripts/citations.sh --check          -> cited=429 resolving=424 violations=0
sh scripts/lineage.sh --check            -> files=423 json-bindings=12 violations=0
go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
just tripwire                            -> TRIPWIRE: deterministic subset GREEN
```

## A pre-existing, unrelated red I found and did NOT touch

`CGO_ENABLED=1 go test ./api/grounding/...` (no `gate` tag — these are *my own* ad hoc tests per
`docs/03` §3, "you may write your own tests, anywhere... they do not count") shows 4 failures:
`TestChunkEntailmentScoreWithFallbackDocScoped_ProductionWiring`, `TestZeroReason_Native_NonEntailment_CarriesRawProb`,
`TestZeroReason_Native_EntailerError`, `TestZeroReason_Native_ScoreAboveZero_ReasonAbsent`,
`TestZeroReason_Native_HighestProbWins_NotLastWriteWins`. **Verified pre-existing, not caused by this
change**: swapped `support.go` for the HEAD (`ae3dc50be`) version via a repo-local file swap (not
`git checkout`, to avoid touching the working tree's other uncommitted file) and re-ran the same five —
identical failures, identical messages, at HEAD with none of this unit's code present. Not filed as a new
finding (out of scope for this round); named here so it isn't mistaken for something `CWP-3` introduced.

## HOLES

1. **The reviewer's own residual #5 is real and load-bearing, not just acknowledged.** `genericVerbs` is a
   fixed list. A sentence pair that shares ONLY a generic verb not in this list (or shares a genuinely
   topical noun that happens to collide across unrelated domains, e.g. two manuals both naming a part
   called "the valve") is not exercised by any arm in this unit and is not mechanically ruled out by this
   fix. The property (`CWP-3`) is stated as "shares no genuine topical/entity overlap" — this
   implementation satisfies the three given arms and is built to generalize past the single `"used"` case
   the fixture measures, but it is still a finite enumeration, same honesty the file's own
   `structuralStopwords` doc comment gives for its own list.
2. **Direction of risk is the over-admission one, the unsafe side.** Every token this fix excludes from
   "topical overlap" moves `sentenceContradicts` toward NOT poisoning (admission), never toward poisoning
   more. `D-35`'s own "consideration against" paragraph names exactly this: a precondition scoped too
   loosely could let a genuinely topically-ADJACENT contradiction (two statements about the same system,
   opposite values, where the ONLY shared tokens happen to all be in `genericVerbs`) through un-poisoned.
   `G-CWP-neg`'s own two rows are the measured check that the given fixture's shared nouns ("seal",
   "valve"/"B") are NOT swallowed by this list — but a pair whose only overlap is, say, "shown" and
   "provided" together with no shared noun is untested by this unit and is a plausible future gap in the
   SAME direction `24GROUND-P51` itself was found in.
3. **Not independently re-measured against the real on-box entailer's live install.** Per this unit's own
   `CONTRACT.md` §4 residual 4, this is at the `ChunkBacksClaim` level only — not a `gates/L3.8` harness
   run, and `24LIVE-P1-GUARD` stays up regardless (operator-controlled, untouched by this round).

## What I think is right in `CONTRACT.md`, named rather than silently accepted

`CWP-3`'s own framing — state the property, name the two naive mechanisms that fail it, and require the
fixture to contain a control that defeats each — is exactly what let me build the fix without guessing:
`G-CWP-neg` ruled out "require a shared entity" and `G-CWP-ctl-genericword` ruled out "require any shared
token" before I wrote a line, so there was exactly one remaining shape (require shared content excluding a
named light-verb class) rather than an open design space. Nothing in the CONTRACT struck me as wrong.
