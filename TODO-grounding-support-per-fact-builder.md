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
2. [ ] Edit `support.go`: add `unicode` import, wrapper, `splitSentences`, rename body to helper.
3. [ ] Run `go test -tags gate ./gates/grounding-support-per-fact/` → GREEN.
4. [ ] Run `go test -tags gate ./gates/grounding-support/` → still GREEN (no regression).
5. [ ] `go build ./... && go test ./api/grounding/ ./cmd/scd/` sanity.
6. [ ] `--verify-applies` rot sweep on grounding-support + others; confirm 0 rot.
7. [ ] Commit; write REPORT.

## HOLES
- (record as found)
