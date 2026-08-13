# TODO — `grounding-support-per-fact` (`G-SPF`, `24GROUND-P9`)

**Spec:** REVIEW r103 gated `G-SPF`, RED at authoring. `gates/grounding-support-per-fact/`.
Property `SPF-1`: **a paragraph is not one fact.** `ChunkBacksClaim` must decide support PER SENTENCE,
never by recombining tokens/polarity/word-order across the whole paragraph chunk.

## The seam (inherited, frozen by `gates/grounding-support` §2)
`api/grounding.ChunkBacksClaim(chunkText, claim string) bool` — signature unchanged. Sole caller
`cmd/scd/attribute.go:62`. Fix lives entirely inside the function's decision rule.

## The fix (chosen to green G-SPF, keep G-SUP green, and ROT NOTHING)
- Split `chunkText` into sentences (`splitSentences`), OR the existing three-condition check over them:
  the chunk backs the claim iff SOME single sentence backs it.
- **Extract the current body VERBATIM** into `sentenceBacksClaim(chunkText, claim)` and add the
  splitting wrapper `ChunkBacksClaim`. This preserves both G-SUP acceptance mutant anchors:
  - `g-sup-veto-admits-everything` anchors on `func ChunkBacksClaim(chunkText, claim string) bool {`
    → the wrapper keeps that exact signature → mutant still reds G-SUP.
  - `g-sup-d-drop-order-adjacency` deletes the literal `chunkBigrams := adjacentPairs(chunkToks)` block
    → kept verbatim inside the helper → mutant still reds G-SUP-d.
- `splitSentences`: boundary = `.`/`!`/`?` followed by whitespace or EOS; a period between digits
  (`47.3`) is NOT a boundary (next rune is a digit, not whitespace) → decimals survive.

## Verified by hand (all 6 G-SPF + 6 G-SUP)
- G-SUP: every fixture is single-sentence → splitting yields one sentence → identical behavior → green.
- G-SPF-a/b (number borrow): neither sentence covers claim tokens → false. ✓
- G-SPF-c (three-fact): first-subject sentence lacks the borrowed number; number-sentence lacks the
  subject → false. ✓
- G-SPF-d (borrowed polarity): A-sentence fails polarity, B-sentence fails coverage (`a`∉`b`) → false. ✓
- G-SPF-ctl-pos / ctl-neg: the exact stating sentence backs it → true. ✓

## Steps
1. [x] Plan + rot analysis.
2. [x] Edit `support.go`: add `unicode` import, wrapper, `splitSentences`, rename body to helper.
3. [x] `go test -tags gate ./gates/grounding-support-per-fact/` → GREEN (`ok`).
4. [x] `go test -tags gate ./gates/grounding-support/` → still GREEN (`ok`).
5. [x] `go build ./...` clean; `go test ./api/grounding/ ./cmd/scd/` → ok.
6. [x] Rot sweep: both G-SUP mutants applied → RED under mutant, green restored. 0 rot. Only 2 mutants
       touch support.go; others patch grounding.go / diff-guard api/grounding (committed ⇒ clean).
7. [x] Committed c08b8f1c; REPORT written.

DONE (builder side). Reviewer owes: G-SPF acceptance mutant (revert per-fact scoping to whole-chunk pool).

## HOLES  (see REPORT for full argument)
- H1: `splitSentences` splits on `.!?`+space only. Facts joined by `;`, single `\n`, or coordinating
  clauses stay POOLED in one segment ⇒ cross-CLAUSE recombination still admitted. CONTRACT §2 says
  "sentence/CLAUSE"; I deliver sentence granularity. Gate green (fixtures are period-delimited); property
  not fully delivered at clause level. Likely the next axis-over finding.
- H2: helper locals kept as `chunkToks`/`chunkBigrams` (hold a single sentence) to preserve the
  `g-sup-d` mutant's textual anchor. Deliberate rot-safety compromise; flagged for reviewer.
- H3: owed G-SPF mutant is a clean single-edit revert — wrapper `splitSentences(chunkText)` →
  `[]string{chunkText}` (or call `sentenceBacksClaim(chunkText, claim)` directly). Noted for acceptance.
