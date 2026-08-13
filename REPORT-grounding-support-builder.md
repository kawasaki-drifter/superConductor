# REPORT — `gates/grounding-support` (`G-SUP`) — 24GROUND-P4

**Built at `d0995275`** (branch `main`). Gated by `REVIEW-r102` (unit `24GROUND-P4`, HIGH, prover pass 127 —
TRACKB-GROUND). The gate was RED-by-non-compilation at authoring (`grounding.ChunkBacksClaim` undefined); it
is now GREEN.

## What I built

The measured-cite VETO left `package main` for its one reachable home, exactly as CONTRACT §2 froze:

- **`api/grounding/support.go` — `ChunkBacksClaim(chunkText, claim string) bool`.** An entailment-APPROXIMATING
  veto: three NECESSARY conditions of "the chunk states the claim", each of which one of the finding's measured
  contradictions fails.
  1. **Content coverage** — every significant claim content token must be a token of the chunk (exact-token,
     not substring, so "300" is not found inside "3000"). Catches **wrong_number** ("3000"), **wrong_entity**
     ("b"), **unrelated**.
  2. **Negation parity** — the count-mod-2 of negation markers must agree between claim and chunk. Catches
     **negation**, and the symmetric case a claim that DROPS a "not" the chunk carries.
  3. **Adjacency / order** — every significant claim bigram must appear among the chunk's bigrams. Catches
     **inverted_relation** ("A exceeds B" vs "B exceeds A": same bag, same polarity, reversed adjacency).
  Plus an anti-vacuity floor (empty claim or empty chunk → false). The supported control **ctl_supported**
  passes all three and returns `true`.
- **`cmd/scd/attribute.go`** — the `measured` upgrade now gates on `grounding.ChunkBacksClaim` and nothing
  else (the sole caller; the upgrade fires only on `true`). `supportsClaim` and `attributeStopwords`
  (the 0.6-overlap lexical veto) are **deleted** — no lexical veto survives beside the seam.

**Entity-label handling.** A single UPPERCASE letter is kept as a content token *before* lowercasing, so
"valve A"/"valve B" are discriminated. Lowercasing first collapses the label "A" into the article "a" (a
stopword) and drops it — which is exactly how the overlap veto scored the valve-B claim 100% backed.

## The reviewer's flagged risk (inverted-relation) — resolved, with a cost

`REVIEW-r102` §"My own risk" flagged inverted-relation as possibly infeasible air-gapped. It **is** feasible
with an order-sensitive check (condition 3, bigram-containment): direction lives in adjacency, and a reversed
relation changes which tokens are adjacent even when the multiset is identical. The cost is over-refusal of
legitimate reorderings — recorded as HOLE 2. So the honest answer to the reviewer's flag is: gateable and
built, not routed to Dave — but the veto is now conservative, and the "is a SOUND air-gapped veto reachable at
all" question (CONTRACT §2, `docs/00:115`) is unchanged and still Dave's.

## Gate state + exact commands

```
$ go build ./...                                                        # clean
$ go test -tags gate -run TestGSUP -count=1 ./gates/grounding-support/
ok  	superconductor/gates/grounding-support	0.353s
$ go test ./api/grounding/ ./cmd/scd/
ok  	superconductor/api/grounding	0.234s
ok  	superconductor/cmd/scd	3.414s
$ grep -rn "supportsClaim\|attributeStopwords" --include="*.go" .       # no dangling refs
```

Verbose per-case: `ctl_supported backs=true`; the four contradictions + `ctl_unrelated` all `backs=false`.
Not the "refuse everything" degenerate (the anti-vacuity control returns true).

**Proved each check bites** (throwaway test in `api/grounding`, run then deleted): an inverted relation with
otherwise-perfect coverage+polarity is refused by condition 3 alone; a dropped-negation claim with perfect
coverage+order is refused by condition 2 alone. Neither is dead code masked by coverage.

**No D0 run** — that is the reviewer's acceptance pass. `--exam-residue` not disturbed (no mutant run). The
owed certifying mutant (weaken `ChunkBacksClaim` to `return true` → `G-SUP-a..d` RED) and the wiring mutant
are the reviewer's, per CONTRACT §4.

## HOLES

1. **Morphology / synonymy (over-refusal, conservative-safe).** Coverage is exact-token: a tense change
   ("open" vs "opens") or a synonym the chunk genuinely backs is REFUSED. Measured in-gate: the negation case
   is *also* caught by coverage because "open"≠"opens", not only by parity. Refusal is the safe direction for
   an anti-laundering veto (a refused claim stays `ungrounded`, visible; a wrongly-admitted one is the
   IMMUTABLE violation), and the caller never fabricates. But this is real over-refusal at field scale, and it
   is the concrete form of CONTRACT §2's "is a sound air-gapped veto reachable at all" — **Dave's question**,
   not a weakening this unit should absorb.

2. **Adjacency refuses legitimate reordering / insertion.** Condition 3 requires the claim's exact bigrams in
   the chunk. A chunk that inserts a word between two claim-adjacent tokens ("nominal *average* pressure" for
   claim "nominal pressure") breaks the bigram and refuses a claim it backs. Same conservative-safe direction;
   same routing. This is the price of catching inverted-relation air-gapped.

3. **Lowercase single-letter entity label vs the article "a".** Uppercase labels ("A"/"B") are handled. A
   genuinely lowercase single-letter label is indistinguishable from the article "a" without more context and
   is dropped — so a claim whose *only* discriminating entity is a lowercase single letter is not checked on
   it. Narrow; no air-gapped fix without case/context. Recorded, not closed.

4. **Number normalisation absent.** "47.3" ≠ "47.30" ≠ "47.3bar" under exact-token coverage, and units are
   not parsed. Conservative (refuses), consistent with the direction above, but a real corpus with formatted
   numbers will see over-refusal.

5. **The seam is exercised only on the LIVE model path.** `attribute`/`attributeOne` run only when the bound
   model satisfies the `completer` interface (`services/inference.ollamaModel`); a scripted gate model gets no
   attribution turn. So `ChunkBacksClaim`'s *wiring* (that `false` actually blocks the upgrade end-to-end) is
   a live/prover observation, not a deterministic one this external gate can make — the seam/wiring split
   CONTRACT §2 names. The deterministic gate tests the ONE home; the acceptance read + owed wiring mutant
   confirm the home is used. Flagging so `/v1/status … exercised` is checked against a live run, not this gate.

## CONTRACT / GATES correctness

Nothing owed. The contract froze the seam signature and the six measured pairs; both are implementable as
written, and the anti-vacuity control is load-bearing exactly as §3 states. I did not touch `OPEN-FINDINGS.md`
(Dave sets Status) or any gate/contract file.
