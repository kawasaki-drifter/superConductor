# TODO — `gates/grounding-support` (`G-SUP`) — builder

Gated by REVIEW-r102 (unit `24GROUND-P4`, TRACKB-GROUND). RED at authoring: `grounding.ChunkBacksClaim`
is undefined; the veto lives in `package main`'s unexported `supportsClaim` where no gate reaches it.

## The specification (from CONTRACT §2, §3)

Implement `grounding.ChunkBacksClaim(chunkText, claim string) bool` in `api/grounding` — the ONE home of
the veto, approximating ENTAILMENT not lexical overlap. Then wire `cmd/scd/attribute.go`'s `measured`
upgrade to call it, and leave NO lexical veto beside it (delete `supportsClaim` from package main).

The gate drives the seam over six measured pairs:
- ctl_supported → true (anti-vacuity floor)
- ctl_unrelated → false
- negation → false
- wrong_number → false
- wrong_entity → false
- inverted_relation → false

## Plan

1. [x] Read CONTRACT/GATES/test + attribute.go + api/grounding style.
2. [x] Write `api/grounding/support.go` with `ChunkBacksClaim`. Algorithm (conservative — refusal is the
   safe direction for an anti-laundering veto; the ctl guards over-refusal):
   - normalise: lowercase, split, trim surrounding punctuation, drop stopwords.
   - **content coverage**: every significant claim content token must be a token of the chunk
     (catches wrong_number "3000", wrong_entity "b", unrelated).
   - **polarity**: negation-marker parity between claim and chunk must match (catches negation; also
     the reverse — a claim that DROPS a "not" the chunk has).
   - **order/relation**: every significant claim bigram must appear among the chunk's bigrams
     (catches inverted_relation — same bag, reversed order around "exceeds").
   - anti-vacuity: empty claim / empty chunk → false.
3. [x] Wire `attribute.go`: replace `supportsClaim(...)` call with `grounding.ChunkBacksClaim(...)`;
   delete `supportsClaim` + `attributeStopwords` from package main.
4. [x] Run gate: `go test -tags gate -run TestGSUP -count=1 ./gates/grounding-support/` → GREEN.
5. [x] Prove each check bites: temporarily break my own veto (a self-test), confirm the right arm reds.
6. [x] `go build ./...` clean; `go test ./api/grounding/ ./cmd/scd/` green.
7. [x] Report + HOLES.

## HOLES
- (to fill) morphology/synonymy: exact-token coverage refuses tense/synonym paraphrase — conservative,
  routed to Dave per CONTRACT §2 (whether an air-gapped sound veto is reachable at all).
