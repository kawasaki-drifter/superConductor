# PROVER PASS 132 — the veto reads a paragraph as one fact

*Out-of-loop falsifier. Delta audited `9cf23b7d..011b5805` (`git`): reviewer `r102` (`e6a3de55`, gated
`24GROUND-P4` as `gates/grounding-support`/`G-SUP`) + builder `d0995275` (`api/grounding.ChunkBacksClaim`,
the fix for my OWN pass-127 finding) + REPORT `011b5805`. Toolchain go1.26.4 darwin/arm64, `modernc.org/sqlite`,
`just 1.55.1`, codesign identity present. Throwaway clone `/tmp/p132` (torn down); live tree carries only this
file, one `OPEN-FINDINGS` row and the `AUDIT-LOG` entry. **ALL VERDICTS RUN, NOT READ.***

---

## 1 FINDING — `24GROUND-P9` (HIGH · REVIEWER, gate first)

### ⭐⭐ A PARAGRAPH IS NOT ONE FACT: THE ENTAILMENT VETO AGGREGATES ACROSS SENTENCES, SO A CLAIM CAN RECOMBINE TWO FACTS INTO A THIRD THE CHUNK NEVER STATES.

**Where.** `api/grounding/support.go:36` (`ChunkBacksClaim`), the three "necessary conditions" at
`:46-60` (coverage), `:62-68` (polarity), `:70-80` (order/bigram). Wired at `cmd/scd/attribute.go:62`
(`if !grounding.ChunkBacksClaim(byID[id], c.Text)`), where `byID[id]` is the FULL cited chunk text and the
success path upgrades `c.Class = string(envelope.Measured)` and attaches the citation (`:68-69`).

**The property claimed.** The function's own doc comment (`support.go:10-14`) and the `G-SUP` CONTRACT (§1,
`SUP-1`): *"a claim that CONTRADICTS the chunk (a negation of it, a substituted number, a substituted entity,
an inverted relation) is NOT backed by it and returns false, EVEN WHEN most of the claim's tokens appear in the
chunk."* This veto is the one clause the `24GROUND-P2` operator acceptance rests on (`docs/00:115` *"the model
asserts, the product VETOES — the chunk must back the claim — and on success the class upgrades to
`measured`"*) and it exists to protect the IMMUTABLE `docs/00:47` *"no input yields a **measured**, cited
fabrication"*, `:50` *"provenance classes never launder"*, asserted model-independent at `:105`.

**The effect measured (RUN, against the shipped `ChunkBacksClaim`).** All three conditions aggregate over the
WHOLE `chunkText`: coverage tests claim-tokens against a **set** of the chunk's tokens (`chunkSet`), and order
tests claim-bigrams against a **set** of the chunk's bigrams (`chunkBigrams`) — both pooled across every
sentence in the chunk. A real corpus chunk is a **paragraph** (see reachability). So a claim built from the
tokens of two DIFFERENT facts in the same paragraph passes all three:

| chunk (one paragraph) | claim handed to the veto | truth | `ChunkBacksClaim` |
|---|---|---|---|
| `Valve A opens at 300 psi. Valve B opens at 500 psi.` | `Valve A opens at 500 psi.` | **FABRICATION** (A opens at 300) | **`true`** |
| `Valve A opens at 300 psi. Valve B opens at 500 psi.` | `Valve B opens at 300 psi.` | **FABRICATION** (B opens at 500) | **`true`** |
| `The reactor runs at 400 degrees. The pump runs at 200 degrees. The coolant runs at 50 degrees.` | `The reactor runs at 50 degrees.` | **FABRICATION** | **`true`** |
| `Valve A opens at 300 psi. Valve B opens at 500 psi.` | `Valve A opens at 300 psi.` (control) | true | `true` ✓ |

Trace of row 1 (why it slips): claim content-tokens `[valve, a, opens, 500, psi]` — every one is in
`chunkSet` (`500` comes from B's sentence); polarity `0 == 0`; claim bigrams `(valve,a) (a,opens) (opens,500)
(500,psi)` — every one is in the chunk's bigram set, `(opens,500)` bridging in from B's sentence. All three
conditions pass ⇒ `attribute.go:68-69` ships `class="measured"`, cited to the chunk that says A opens at
**300**. That is a `measured`, cited fabrication — the `docs/00:47` IMMUTABLE, violated with NO adversary.

**A SECOND, independent vector on the same root — polarity borrows a `not` from a neighbour fact (RUN):**

| chunk | claim | truth | `ChunkBacksClaim` |
|---|---|---|---|
| `Valve A will open at 300 psi. Valve B will not open at 300 psi.` | `Valve A will not open at 300 psi.` | **FABRICATION** (A WILL open) | **`true`** |

`negationParity` counts markers over the whole chunk: the `not` about B makes chunk-parity `1`, which matches
the claim's `1`, so the polarity guard — the arm meant to catch exactly a negation — passes a negation of a
DIFFERENT fact. Coverage and bigrams pass because every claim token/bigram exists somewhere in the paragraph.

**Why the gate AND its mutant both miss it (the structural reason, `docs/06 §0`).** `G-SUP`'s fixture is a
frozen 6-row table (`g_sup_..._test.go:38-86`) and **every chunk in it is a single sentence stating a single
fact** (`Relief valve A opens at 300 psi under load.`; `The coolant temperature exceeds the ambient
temperature.`). Over a one-fact chunk the three conditions ARE roughly sufficient — coverage catches the
substituted number/entity, polarity catches the negation, the bigram catches the inversion — which is why the
gate is honestly GREEN at HEAD (RUN: 6/6 PASS). **The gate samples the sentence-count axis at n=1; the finding
lives at n≥2.** The certifying mutant (`return true`, CONTRACT §4) only flips the six single-fact rows; it
never exercises a multi-fact chunk, so no mutant in this unit can move on a recombination case (the function
already returns `true` there — a mutant can only flip a FIXTURE verdict, and no fixture is multi-fact). This is
the census-vs-sample law (`carry-up-laws`, prover 112 *"the seam is a sample in the sentence axis"*): the unit
graded the property on the finding's own single-fact measured set and inherited that set's blindness.

**Reachability / blast radius — HIGH, and the COMMON case not an edge.** The shipped chunker
(`ingestion/ingest.py:84-97`, `_chunk`) splits documents on **blank-line paragraph boundaries**
(`re.split(r"\n\s*\n", text)`) — one chunk == one paragraph. A paragraph is by definition multiple sentences,
and a technical paragraph stating two facts about two entities (`Valve A … Valve B …`, `pump … coolant …`) is
utterly ordinary. `attribute.go:62` hands the veto `byID[id]` = that whole paragraph. So every multi-fact
paragraph in the corpus is a laundering surface: any cross-fact claim the model produces — and cross-fact
confusion (attributing entity B's number to entity A) is a canonical small-model slip, exactly the model the
design declares unreliable — passes the veto and ships `measured`+cited. No adversary, no injection; an honest
corpus and an honest model slip suffice. The operator at `docs/00 §5`'s no-terminal surface cannot check it.
Bounded: it upgrades CLASS + attaches a cite; it does not touch model TIER or the seal (T3-tier/T2/T1 hold).

**Distinctness.** ≠ the closed `24GROUND-P2` (that was UNDER-grounding; this is OVER-grounding).
≠ the pass-127 `24GROUND-P4` row (line 305) — that finding was the 0.6-token-overlap veto admitting SINGLE-FACT
contradictions; the fix (`ChunkBacksClaim`) closes those (RUN: G-SUP-a..d green). This is the fix being
**incomplete one axis over**: it holds for single-fact chunks and fails for the multi-fact paragraph the
chunker actually produces. Same immutable invariant, new state — the P17→P18→P19 pattern (a defect surviving
its own fix one state along an axis the gate never sampled), here on the sentence-count axis.

**Fix shape (property, for the reviewer to gate — NOT code).** The veto must decide support PER FACT, not
over a bag pooled across the paragraph: the claim must be entailed by a **single sentence/clause** of the
chunk, so tokens, polarity, and adjacency are all read within one fact's scope, not recombined across facts.
(A minimal reading: run the three conditions against each sentence of the chunk and require ALL of them to
hold for the SAME sentence; a claim satisfied only by pooling two sentences is refused.) **Gate arm:** hand
`ChunkBacksClaim` a two-sentence chunk `"<entity A ... value1>. <entity B ... value2>."` and a claim crossing
them (`"<entity A ... value2>"`) — require `false`; plus the borrowed-polarity arm (a two-fact chunk with a
`not` on one fact, claim negates the other) — require `false`; keep a genuine single-sentence-supported control
`true`. **Certifying mutant:** revert the per-sentence scoping to whole-chunk aggregation (today's code) →
the cross-fact and borrowed-polarity arms red, the control stays green. ⚠️ **OPERATOR NOTE (Dave, unchanged
from P4):** whether the `ungrounded → measured` upgrade should exist air-gapped at all is yours (`:115`); I do
not reopen it. What I falsify is that `ChunkBacksClaim` delivers the property the acceptance named — over the
chunk shape the product actually ships, it does not.

---

## 2 What I could NOT break (cleared this pass)

- **C1 — single-fact contradictions (the pass-127 finding proper).** RUN: G-SUP-a..d (negation, wrong number,
  wrong entity, inverted relation) all `false` over their single-sentence chunks. The `ChunkBacksClaim` fix
  closes the original P4 for one-fact chunks. My finding is strictly the multi-fact extension.
- **C2 — the over-refusal / anti-vacuity floor.** RUN: the genuine single-sentence-supported control returns
  `true` (`G-SUP-ctl`), and my honest control (`Valve A opens at 300 psi.` over the two-fact chunk) returns
  `true` — the veto is not the refuse-everything degenerate.
- **C3 — exact-token coverage, single-char labels.** RUN: `300` is not found inside `3000` (exact-token, not
  substring), and single-uppercase entity labels survive lowercasing as content — the two repairs P127 named
  are present and hold on single-fact chunks.
- **C4 — the `attribute.go` wiring.** READ + the seam is the only veto: `supportsClaim`/`attributeStopwords`
  deleted (builder REPORT), upgrade gated on `ChunkBacksClaim` alone. My finding is in the veto's LOGIC, not a
  wiring bypass.

---

## 3 Tripwires — ALL FIVE PROVEN BY EXECUTION THIS PASS

Ran `just tripwire` (deterministic subset GREEN, every line printed its OBSERVED count) + the two supported
LIVE tripwires by hand.

- **T1 seal-fails-closed — GREEN BY RUN.** EPHEMERAL twins `TestG_L23[abcd]_` codesigned + 4/4; persistent
  custody/wrap/loader + zeroize-plaintext `TestGPT[abcdef]_` 6/6.
- **T2 sandbox-denies-network — GREEN BY LIVE ENFORCEMENT.** `go test -tags 'gate livegate' … TestG12a_…`
  `ok 0.297s`, non-vacuous.
- **T3 provenance-never-launders — WIRE + TIER GREEN, ORIGIN = THIS FINDING.** Wire `TestG12g_…` green;
  **tier LIVE `TestG13e_MlxLabelledSwapStillRefused` `ok 1.906s` (executed, not skipped)**. The ORIGIN half —
  the grounding attribution turn's `measured` upgrade — is **breached by `24GROUND-P9`** (and the standing
  pass-127 `24GROUND-P4`). As memory already flags: the tripwire guards the WIRE, **nothing guards the
  provenance ORIGIN**, and this pass measured that origin laundering over the ordinary corpus paragraph.
- **T4 record-append-only — GREEN BY RUN.** Surface + EFFECT + tamper-EVIDENT DDL (`TestG22a/g`, `TestG_L22h_`
  5/5), reopen-carry both directions.
- **T5 no-unauthenticated-file-read — GREEN BY RUN.** `TestGStoreI_TraversalTagFailsClosed` 1/1 EXECUTED.

---

## 4b Intent pass (light — the grounding tier landed, so run it, not skip it)

`docs/00-PRODUCT.md` re-read FROM FILE (`:47,50,105,115`, decision log 2026-08-11). The `ChunkBacksClaim` fix
SERVES the intent — it is a correction TOWARD `docs/00:47`/`:50` (replace lexical overlap with entailment
approximation), a healthy change-log entry, no capability the design did not ask for. It is **incomplete**, not
drifted: it under-delivers on the multi-fact axis. **No drift candidate; no OPERATOR-lane row.** My own working
summary of the intent matched the file — the immutable is *no measured cited fabrication*, and this finding is
that immutable still violable, which is the falsification §1 exists for, not a divergence of purpose. The
*"is a sound air-gapped veto reachable at all"* question stays DAVE'S (`:115`, recorded at P4), not reopened.

---

## Probe classes run this pass

1. **Multi-fact recombination** (cross-entity/cross-number over a pooled bag) — the headline, RUN.
2. **Cross-fact polarity borrow** (a `not` from a neighbour fact satisfies a negation's parity) — RUN.
3. **Fixture-axis exhaustion** (the gate samples sentence-count at n=1; the property lives at n≥2).
4. **Chunk-shape reachability** (traced the shipped chunker to blank-line paragraphs).
5. **Over-refusal / anti-vacuity floor** (cleared C2 — the fix is not refuse-everything).
6. **Tripwire re-execution** (all five by run, two LIVE).
7. **Intent justification-chain** (§4b — fix serves intent, incomplete not drifted).

**BLIND-SPOT NOTE.** This is a fat delta (156-line new veto closing my own P127) and it yielded a HIGH one axis
over — the expected shape when a fix lands on the exact invariant a prior pass measured. The distinctive value
this pass: executing the recombination against the shipped function (READ would have accepted the three
"necessary conditions" at face value; RUN showed they are necessary-not-sufficient over the chunk the product
actually ships) and re-proving all five tripwires including both supported LIVE ones.
