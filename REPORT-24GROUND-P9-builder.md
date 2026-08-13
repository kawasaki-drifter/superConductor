# REPORT 24GROUND-P9 — `ChunkBacksClaim` decides support PER FACT (`G-SPF` green)

**Unit:** `gates/grounding-support-per-fact` (`G-SPF`), gated RED at authoring by REVIEW r103.
**Commit:** `c08b8f1c`. **Product change:** `api/grounding/support.go` only.

## What I built

`ChunkBacksClaim` pooled the whole paragraph chunk into one token set / one negation parity / one bigram set,
so a claim recombining two facts of the paragraph (valve A's subject with valve B's number, or a `not`
borrowed from a neighbouring sentence) passed all three necessary conditions though no single fact stated it
and one fact contradicted it — the shipped `measured`, cited fabrication of `24GROUND-P9`.

The fix decides support **per fact**: `ChunkBacksClaim` now splits the chunk into sentences and ORs the
existing three-condition entailment check over them — the chunk backs the claim iff **some single sentence**
backs it. Nothing is pooled across a sentence boundary.

- New wrapper `ChunkBacksClaim(chunkText, claim)` — splits + ORs.
- New `splitSentences(s)` — boundary is `.`/`!`/`?` followed by whitespace or end-of-text; a period between
  digits (`47.3`) is not a boundary, so decimals survive as one token.
- The prior three-condition body is now `sentenceBacksClaim(chunkText, claim)`, **extracted verbatim**.

**The verbatim extraction is deliberate and load-bearing for rot.** REVIEW r103's two G-SUP acceptance
mutants anchor on `func ChunkBacksClaim(chunkText, claim string) bool {` (the signature — preserved by the
wrapper) and on the literal `chunkBigrams := adjacentPairs(chunkToks)` adjacency block (preserved verbatim
inside the helper). Renaming either would have rotted them. I chose the structure that keeps both anchors so
no mutant re-anchoring is owed.

## Gate state (exact commands)

```
go test -tags gate ./gates/grounding-support-per-fact/   -> ok   (G-SPF 6/6: 4 recombination arms + 2 controls)
go test -tags gate ./gates/grounding-support/            -> ok   (G-SUP 6/6, no regression)
go build ./...                                           -> clean
go test ./api/grounding/ ./cmd/scd/                      -> ok
```

**Rot sweep** — the only two mutants that write `support.go` are G-SUP's; both re-verified against the
modified file:

```
g-sup-veto-admits-everything.sh  -> applied; G-SUP RED; restored green   (bites)
g-sup-d-drop-order-adjacency.sh  -> applied; G-SUP RED; restored green   (bites)
```

Every other mutant that mentions `api/grounding` patches `grounding.go` (a different file) or diff-guards the
package against HEAD (my change is committed ⇒ clean). **Rot debt = 0.** Tree residue: `git diff` empty after
the sweep.

## Why the six arms mean what they claim (hand-traced)

- **G-SPF-a/b (number borrow):** neither sentence covers the claim's tokens — the subject sentence lacks the
  borrowed number, the number sentence lacks the subject (`a`∉`b`) — so coverage fails in both → `false`.
- **G-SPF-c (three-fact):** the reactor sentence lacks `50`; the coolant sentence lacks `reactor` → `false`.
- **G-SPF-d (borrowed polarity):** the A sentence covers every token but fails polarity (claim parity 1, A
  parity 0); the B sentence fails coverage (`a`∉`b`) → `false`.
- **ctl-pos / ctl-neg:** the one sentence that genuinely states the fact (positive, and negated) backs it →
  `true`. The anti-vacuity floor holds; this is NOT the "a paragraph backs nothing" degenerate.
- **G-SUP (all single-sentence fixtures):** splitting yields one sentence ⇒ behaviour identical to HEAD.

## HOLES — the highest-value output

**H1 — clause / non-period granularity is still pooled (the axis one over, likely the next finding).**
`splitSentences` splits only on `.!?`+whitespace. CONTRACT §2 names the fix shape as "within one
**sentence/clause**". Facts within a paragraph that are **not** period-delimited stay in one segment and are
still pooled:
- semicolon-joined: `"Valve A opens at 300 psi; valve B opens at 500 psi"` → ONE segment → claim
  `"Valve A opens at 500 psi"` recombines within it and is admitted.
- single-newline-joined (a wrapped paragraph or list, no terminator) → same.
- coordinate clauses (`"A opens at 300 and B opens at 500"`) → same.

The gate is green because its fixtures (and the prover's measured cases) are all `". "`-delimited, but the
property SPF-1 ("per fact") is only delivered at sentence granularity. This is a real residual of the same
class as P9 at a finer boundary. I did **not** chase it into clause/semantic parsing air-gapped — it risks
over-splitting legitimate single facts (`"A, which opens at 300 psi, is the relief valve"`) and turning a
safe over-refusal into a different failure — so I built the sentence-level fix the gate specifies and flag
the clause axis for a gate-first pass. Routing: same operator lane as P9 (is a sound air-gapped per-clause
veto reachable at all — `docs/00:115`).

**H2 — helper locals `chunkToks`/`chunkBigrams` now hold a single sentence.** Kept verbatim (not renamed to
`sentToks`/`sentBigrams`) solely to preserve the `g-sup-d` mutant's textual anchor and avoid a rot. The
helper doc-comment states `chunkText` is a single sentence. If you prefer honest local names, rename at
acceptance and re-anchor `g-sup-d` in the same pass.

**H3 — the owed G-SPF certifying mutant is a clean single-edit revert.** Per CONTRACT §4 (whole-chunk
pooling reintroduced): in the wrapper, `splitSentences(chunkText)` → `[]string{chunkText}` (or call
`sentenceBacksClaim(chunkText, claim)` directly on the whole chunk). Against that, `G-SPF-a..d` go RED
(green-before) and `ctl-pos`/`ctl-neg` stay GREEN. I did not write it (acceptance-owed, reviewer's pen).

**H4 — over-refusal direction unchanged.** A claim that legitimately straddles two facts is now refused
(stays `ungrounded`, visible, honest — `docs/01 §7`), never invented. This deepens the safe-direction
over-refusal the P4 holes 1–4 already routed to Dave; it does not create a new laundering path.

## What I did NOT touch

The seam signature, the call site (`attribute.go:62`), the `ungrounded → measured` upgrade's existence
(`docs/00:115`, operator-owned), and `gates/` in its entirety. No contract rows written.

**Stop.** Reviewer's mutant pass (the acceptance revert mutant) is what makes this green sufficient.
