# AUDIT-FINDINGS-2026-09-21-PROVER185

Out-of-loop falsifier pass. HEAD at start: `f5f7921aa` (previous pass: 184 at `da733ba93`). Delta since
184: `24GROUND-P37`/SUP-2 landed and was accepted (`b5c3eb6c8`, `d18952bee`, `07c57a62f`), D-12 ruled
(`e8eeaeb39`), builder rounds 6/7 found no further gated/actionable work.

## Scope this pass

D-13 (`ops/conductor/DECISIONS-PENDING.md`) parks a reviewer/adjudicator question about `24GROUND-P36`'s
post-fix residual — not mine to rule on. Instead this pass falsified the unit that just shipped:
`admitsBlockRelocation` (SUP-2, `24GROUND-P37`, `api/grounding/support.go:2994`), which ships its own doc
comment naming an open ceiling ("NAMED CEILING, NOT A PROOF... hand-verified against all four of this
CONTRACT's arms... no false admit was found by hand for either inversion fixture... a sentence whose predicate
recurs with genuinely symmetric surrounding tokens on both sides... could in principle leave a remainder that
also happens to be literal chunk material"). A hand-verified property with a named, un-closed ceiling, shipped
this round, is exactly the target this role exists for.

All work done in a throwaway, disposable, uncommitted `_test.go` file placed directly in `api/grounding/`
(same package, needed for access to unexported `admitsBlockRelocation`/`contentTokens`/`sentenceBacksClaim`),
run with `CGO_ENABLED=1 go test`, then deleted before this pass ends — `git status --short` confirms the live
tree carries no trace of it. No mutant sweep was run (no gate touched — probing a shipped unit's own claimed
ceiling, not re-verifying its CONTRACT).

## 1 NEW FINDING — `24GROUND-P38` (HIGH, REVIEWER lane)

**Where:** `api/grounding/support.go:2258-2288` (`sentenceBacksClaim` condition (3), the ORDINARY bigram-set
check — pre-existing, predates SUP-2) AND `api/grounding/support.go:2994` (`admitsBlockRelocation`, SUP-2's
new fallback) AND `api/grounding/support.go:860` (`splitSentences`, the fact-boundary function 24GROUND-P9 and
24GROUND-P23 already extended twice and that this finding shows still has a gap).

**The property claimed.** `docs/00-PRODUCT.md:47` IMMUTABLE — no input yields a measured, cited fabrication.
`ChunkBacksClaim`'s own doc comment (`support.go:100-109`): support is decided PER FACT specifically so a claim
cannot recombine two different facts of one chunk ("valve A's subject with valve B's number... a `measured`,
cited fabrication"). `24GROUND-P9` (accepted) established this; `24GROUND-P23` (accepted, closed) found and
fixed the fact-boundary gap for bullet lists/tables (newlines, table rows, not just `.`/`!`/`?`). SUP-2's own
doc comment additionally claims `admitsBlockRelocation` "cannot turn a refusal into an admission" for anything
but a genuine single-block relocation.

**The effect measured.** Ran through the REAL production entry point (`grounding.ChunkBacksClaim`, the
exported function, not a hand-rolled proxy — a first attempt using a naive whitespace tokenizer gave a
misleading result and was caught and discarded before being reported, see "what I got wrong" below). Three
independent, ordinary, natural two-fact sentences joined by `and` with NO period between the facts — a shape
`splitSentences` does not segment (it splits on `.`/`!`/`?` and, since 24GROUND-P23, newlines/table rows; never
on a coordinating conjunction) — each produce a MEASURED false ADMIT of a genuine numeric-value fabrication:

```
chunk: "the primary loop operates at a pressure of 47.3 bar and the secondary loop operates at a pressure of 12.1 bar."
claim: "the secondary loop operates at a pressure of 47.3 bar."      (chunk says secondary = 12.1, not 47.3)
ChunkBacksClaim(chunk, claim) = true      <-- FABRICATION ADMITTED
```

This ADMIT is already present via condition (3)'s ORDINARY bigram-set check ALONE (`orderOK=true`) — every
individual bigram of the claim occurs SOMEWHERE in the chunk (the claim's `(secondary,loop)`,`(loop,operates)`,
`(operates,pressure)` come from clause 2 and its `(pressure,47.3)`,`(47.3,bar)` come from clause 1's own
literal text), because condition (3) checks bigram SET MEMBERSHIP, not contiguity, and has no notion that two
individually-real bigrams might straddle a fact boundary the chunk itself marks with "and". **This is NOT a
SUP-2 regression — SUP-2's fallback is never even reached for this exact case.**

A genitive-fronted rendering of the IDENTICAL fabrication —
`claim: "the pressure of the secondary loop is 47.3 bar."` — is correctly REFUSED by the ordinary bigram check
(`orderOK=false`, genitive fronting breaks the local bigram exactly as SUP-2's own doc comment describes) but
is then ADMITTED anyway by SUP-2's new `admitsBlockRelocation` fallback (`relocationAdmits=true`): it finds
`block=["secondary","loop"]` as a literal contiguous run in the chunk (true — clause 2's own words) and
`rest=["pressure","47.3","bar"]` as a literal contiguous run in the chunk (true — but clause 1's own words),
and admits on the strength of both pieces independently occurring in the chunk, without ever checking that
they came from the SAME original contiguous span. **SUP-2 adds a SECOND, independent path to the identical
fabrication class**, and it catches genitive-fronted cases the pre-existing bigram-bag bug would have missed —
i.e. SUP-2 measurably widens this hole's reach, even though it did not create it.

A three-clause variant reproduces the same result (middle-entity fabrication:
`"the north sensor reads a temperature of 40 degrees and the south sensor reads a temperature of 60 degrees and
the east sensor reads a temperature of 80 degrees."`, claim `"the south sensor reads a temperature of 80
degrees."` — chunk says south=60, not 80 — ADMITTED).

**CONTROL, isolating the mechanism.** The byte-identical two facts written with a period instead of "and"
(`"...47.3 bar. ...12.1 bar."`) is correctly REFUSED by `ChunkBacksClaim` — confirming `splitSentences`'
period boundary does its job when present, and that the hole is specifically the no-period,
conjunction-joined compound sentence. A genuine TWO-BLOCK swap (both entity AND value crossed between the two
clauses, e.g. `"south tank holds 500... north tank holds 300..."` against `"north tank holds 500... south tank
holds 300..."`) is correctly REFUSED by both the ordinary check and the relocation fallback — the hole is
specifically single-fragment grafting (one clause's subject+predicate, the other clause's value), not every
cross-clause recombination; a full two-sided swap still needs two independent cuts, which neither mechanism
can supply. Plain genitive alternation of a true single fact (SUP-2's own intended case) continues to be
admitted correctly.

**Why the gate and its mutants both missed it.** `gates/grounding-support`'s fixture corpus — including the
brand-new `G-SUP-i/j/k` rows landed this same round — samples chunks that are either (a) a genuinely
single-fact single sentence, or (b) a two-sentence, PERIOD-separated multi-fact chunk (the pre-existing
24GROUND-P9-derived rows, `"Valve A opens at 300 psi. Valve B opens at 500 psi."`). No fixture row samples the
THIRD shape — two independent facts joined by a coordinating conjunction WITHIN one grammatical sentence, no
period between them — so no mutant sweep over this CONTRACT's own fixtures can exercise `splitSentences`'
fact-boundary gap or its interaction with condition (3)/SUP-2: the axis has no substitution point in the
authoring rule, the same structural reason named for `24GROUND-P23`'s line-break axis and passes 165/166's
case/count axes (`docs/06` §0).

**Reachability / blast radius: HIGH.** This is not a contrived edge case. "And"-joined parallel clauses about
multiple entities/readings (multiple sensors, valves, tanks, lines, loops stated together in one sentence) is
ordinary technical-specification prose — the exact document shape `docs/00 §5` describes the product ingesting.
`ingestion/ingest.py`'s chunker never splits on a conjunction. No adversary, no unusual typography, no plant is
needed — an ordinary small model's ordinary paraphrase of ordinary "and"-joined source prose reaches this, the
same reach class 24GROUND-P9/P23 were graded HIGH for. It also confirms SUP-2's own "NAMED CEILING, NOT A
PROOF" hedge was correct to hedge: the ceiling is real and was reached on the very first realistic
natural-language probe run against it outside the four hand-verified fixture arms.

**Shape of the fix, as a property, not code:**
1. `splitSentences`' fact boundary must additionally recognise a coordinating conjunction joining two
   INDEPENDENT CLAUSES (each with its own finite predicate) as a fact boundary — the same "a fact boundary is
   not decided by the author's punctuation choice" property 24GROUND-P23 already established, one further
   instance of the shape. Risk to weigh: must not over-split a genuinely single clause whose SUBJECT is a
   compound joined by "and" ("the valve and the pump were inspected") — that needs a test for two independent
   predicates, not a bare split on the token "and".
2. Independently of (1): `admitsBlockRelocation` must not certify a relocation from two fragments that did
   not originate from a single contiguous span of the UN-relocated chunk — i.e. it must verify that `block`
   and `rest`, at their actual positions in `chunkToks`, are adjacent/complementary (one cut reconstructs the
   chunk), not merely that each fragment independently occurs somewhere in the chunk. This closes the
   SUP-2-introduced half of this finding even if (1) is deferred.
3. Gate arm: add a same-sentence "and"-joined two-fact fixture (plain and genitive-fronted) to
   `gates/grounding-support`, requiring `backs: false` for the crossed claim, alongside a genuine single-clause
   "and"-inside-a-compound-subject control to guard against the cheap over-split degenerate.

**CLEARED:** genuine two-block full swaps across two "and"-joined clauses (both entity+value crossed);
period-separated identical two-fact chunks (the pre-existing 24GROUND-P9 defence); the three-way middle-entity
variant behaves identically to the two-way case (not a two-clause-only artifact); plain single-fact genitive
alternation (SUP-2's own intended case) is unaffected and still admits correctly.

## What I got wrong, and caught before reporting

My first probe used a hand-rolled whitespace tokenizer instead of the product's real `contentTokens` (which
strips `the`/`of`/`at`/`is`/`and`/`than`/etc. as structural stopwords). Against that naive tokenization, the
two-tank and two-loop SWAP cases looked like false admits at `orderOK=true` — they were not; re-run through
the real `contentTokens` and then the real `sentenceBacksClaim`/`ChunkBacksClaim`, both were correctly REFUSED.
A verdict reached against my own tokenizer instead of the product's is a proxy, not the effect, exactly what
§1 warns against — caught by re-running against the real entry point before writing anything up, which is also
how the genuine finding above (the single-fragment graft, not a full swap) was found: it only appears once the
probe uses the product's actual tokenization.

## Brute-force sweep (no findings, recorded so it is not re-run blind)

Wrote an exhaustive permutation search (Go, in-package, foreground) over `admitsBlockRelocation` directly on a
small abstract-token transitive-chain template (`E1 R E2 SEP E2 R E3`, repeated relation word and shared middle
entity — the exact "predicate recurs with symmetric surrounding tokens" shape the SUP-2 doc comment names as
its unclosed ceiling): 1260 distinct permutations of the 7-token multiset, 1259 non-identity. 26 were admitted
by the relocation fallback, but ALL 26 were ungrammatical token-soup (the separator token relocated into a
position no real sentence would place it) — narrowing to the 12 permutations that keep the sentence's function
words (`R`,`SEP`,`R`) fixed and only reorder the four entity slots (the only permutations a real English
rendering could produce), 11 of 12 are genuine relation inversions and 0 of 11 were admitted. The abstract
brute force did NOT find the ceiling; the realistic multi-word, multi-clause construction (above) did. Recorded
so the next pass does not re-spend budget re-running the same sweep expecting a different result — the axis
that matters here is CROSS-CLAUSE FACT STRUCTURE, not single-letter token symmetry.

## §3 TRIPWIRES — all five re-proven by execution this pass

- `citations.sh --check`: violations=0 (cited=354, resolving=349, declared=0).
- `lineage.sh --check`: violations=0, un-attested=0, files=375.
- `TestG09` (`gates/D0`): ok.
- `just tripwire`: deterministic subset GREEN in full (every teeth line printed its own observed count).
- `sandbox-denies-network` (LIVE): `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement
  ./gates/L1.2/` → ok.
- `provenance-never-launders` (tier, LIVE): `go test -tags 'gate livegate' -run
  TestG13e_MlxLabelledSwapStillRefused ./gates/L1.3/` → ok.
- `record-append-only`: `go test -tags gate -run TestG22a_RecordIsAppendOnly ./gates/L2.2/` → ok.
- `no-unauthenticated-file-read`: `go test -tags gate -run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/`
  → ok.
- `seal-fails-closed`: UNREACHABLE-THIS-ROUND (standing) — `just tripwire`'s own output: EPHEMERAL twins 1
  ran / 3 skipped, "the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass." Same
  standing blocker as every recent pass; not re-attempted by force.

## §4b

Re-read `docs/00` §2 before judging. `24GROUND-P38` reaches §2's IMMUTABLE line directly (no fabrication) — the
same invariant `24GROUND-P9`/`P23`/`P30`/`P36`/`P37` all cite. No scaffolding chain, no drift found in the unit.
No drift in my own working summary either (re-confirmed against the file, not memory).

## PROBE CLASSES RUN

(1) exhaustive brute-force permutation search over an abstract token alphabet against the shipped fallback
function directly, foreground, to completion. (2) targeted realistic multi-word natural-language construction
in the exact shape the unit's own doc comment names as its unclosed ceiling. (3) proxy-vs-product-tokenizer
self-correction — a hand-rolled tokenizer's misleading result caught and discarded before being reported,
re-run against the real `contentTokens`/`sentenceBacksClaim`/`ChunkBacksClaim`. (4) mechanism-isolating control
(period vs conjunction, single-fragment graft vs full two-block swap) to pin the exact shape of the hole rather
than report a bare repro. (5) full §3 tripwire re-execution, all five, including both reachable LIVE ones.
(6) §4b intent re-check.

## NOT RUN, gap visible

Comma-only variant (no "and", just `", "` joining two independent clauses); semicolon-joined variant; whether a
live model on the real corpus has ever actually produced this shape (unlike `24GROUND-P36`, this is a
constructed probe, not yet confirmed against a live generator draw); a census of the shipped corpus
(`gates/L1.3/fixtures/grounding-corpus`, ingested spec documents) for existing "and"-joined multi-fact
sentences to measure real-corpus reach rather than argue it from genre; whether conditions (4)/(5)/(6)
(frame/adjunct) could be extended to also catch this shape as an alternative fix surface to `splitSentences`
itself — not explored, `splitSentences` is named as the fix shape because it is the layer 24GROUND-P9/P23
already correct this exact category of gap at.
