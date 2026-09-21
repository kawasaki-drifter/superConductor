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

## SUP-4 (`24GROUND-P40`, REVIEW-r182) — 2026-09-21

Gated by REVIEW-r182: CONTRACT §11-13 + five new `supportCases` rows (`G-SUP-q/r/s/t/u`) already
committed (`2c5251576`, bundled into an unrelated font commit — history, not mine to fix). RED at
authoring: `splitAndClauses`'s all-or-nothing fallback pools a quantity-less "and"-joined clause's
neighbours back into one bag, reopening `SUP-3`'s own graft.

1. [x] Read CONTRACT §11-13, the finding's mechanism description, `splitAndClauses` + `factBacks` +
   `numericGuard`.
2. [x] Fix: `splitAndClauses` now cuts whenever **two or more** of its candidate segments are
   independently quantity-bearing (was: only when ALL segments are), keeping the fallback-to-unsplit
   for fewer than two — preserves the compound-subject/hedge-scope protection (0 or 1 quantity-bearing
   segment) while closing the 2-quantity-plus-hedge graft (`api/grounding/support.go:962-1030`).
3. [x] Gate green: `G-SUP-q/r/s` RED→refused, `t`/`u` and the frozen `a..p` all keep their required
   verdict — `go test -tags gate -v -run TestGSUP_ChunkMustActuallyBackTheClaim ./gates/grounding-support/`.
4. [x] Checked the one fixture this shape could plausibly flip:
   `gates/grounding-frame-class`'s PINNED `r2_scoped_conjunct_over_refused` ("the pump may fail and the
   valve opens at 300 psi" ⊢ "the valve opens at 300 psi", must stay `false`) — only ONE quantity-bearing
   segment, so my `>=2` gate leaves it unsplit, unchanged. `GFRCr` subtest confirmed still PASS.
5. [x] Full scoped sweep of every neighbouring grounding/entail gate package (the same list
   `REPORT-24GROUND-P38-builder.md` used for `SUP-3`) — all green except the same three packages that
   report already named as pre-existing, unrelated wire-fixture staleness
   (`grounding-frame-class/GFRCw`, `grounding-veto-coverage/GVCVw`+`GVCVc`,
   `provenance-class-closure/GPCCd` — all fail on the identical stale served-claim text, nothing to do
   with `ChunkBacksClaim`'s content logic).
6. [x] `api/grounding`'s own package tests: one pre-existing FAIL, `zz_p17_punctuation_cost_probe_test.go`
   — the already-named, already-OPEN `24GROUND-P39` (65 spans, condition (6)/`admittedBySBLCarveOut`,
   unrelated mechanism, untouched this pass per REVIEW-r182's own "Next" section).
7. [x] `go build ./...` clean, `gofmt -l` clean.
8. [x] Integrity checks: citations.sh violations=0, lineage.sh violations=0, `TestG09` ok.
9. [x] Report + HOLES.

No mutant authored — CONTRACT §13 states it explicitly: the defect IS the shipped behaviour, RED against
the real product is the evidence, the certifying mutant (revert the `>=2` binding → `q/r/s` red again,
`t/u`/`l..p` independently shown unmoved) is reviewer-lane work at acceptance.
