# Retrieval baseline — 2026-08-28

**The number every subsequent retrieval change is measured against.**

Run: P1 harness, 330 questions, real 71-document corpus, end-to-end through the served `/v1/ask`
path. Raw per-question detail in `2026-08-28-baseline-results.json`; run log in
`2026-08-28-baseline.log`.

## Headline

**False-refusal rate: 86.4%** — on a corpus that answers the questions.

| category | rate |
|---|---|
| table | 93.1% |
| operator-phrased | 90.7% |
| prose | 80.7% |

## Where the failures are

Of 285 false-refused questions:

| class | n | share | meaning |
|---|---|---|---|
| `ungrounded` | 248 | **87%** | evidence never reached the generator, or was retrieved and never cited |
| `measured`, gold fact missing | 37 | 13% | something was cited — not the right thing |

**The dominant failure is retrieval and attribution miss, not the veto suppressing a correct
answer.** That is `24RETR-P3`'s diagnosis confirmed with numbers rather than inferred from code:
production retrieval is single-arm BM25 cut at 5, with the dense arm embedded at ingest and never
read, and no reranker. `table` scoring worst is the expected consequence — a table row is the
weakest possible signal for a lexical retriever.

## The metric gap, measured

`LooksLikeRefusal` disagreed with `FalseRefused` on **285 of 330 questions**.

Every failure in this run was an `ungrounded` does-not-state answer or a wrong-fact `measured`. Not
one chatbot-decline phrase. **The old metric would have scored this run as essentially perfect.**

That is not an imprecise metric — it is one structurally incapable of detecting this system's only
failure mode, because it matches decline phrasing and explicitly excludes does-not-state outcomes.
Every refusal measurement previously taken through it was measuring something else.

## What this settles

The veto false-positive class — the entire subject of the 2026-08-25 and 2026-08-27 sessions
(`24GROUND-P30`, `P33`, `P34`, `P35`, the attribution-turn deletion, the AND-gate hardening) — is
**13% of the problem**. Those findings are real and the fixes were correct. They were also the
minority failure mode the whole time, worked on while 87% of the loss sat upstream in a retrieval
stage that was never fully wired.

Do not read this as the downstream work being wasted; read it as the reason the harness exists.
Judgement about where the problem lies was wrong for three sessions running, and nothing in the
system could contradict it until this run.

## Run 2 — 2026-08-28, W2 (A3 + A4 + A7)

`ab44684d0`. One re-provision bundling: embed `retrieval_text` rather than `chunk_text` (A3);
`porter unicode61` tokenizer in both schema copies (A4); deleted the corpus-wide
`re.sub(r"\[\d+\]", "", text)` citation strip in `_read_pdf` (A7).

| metric | baseline | W2 | delta |
|---|---|---|---|
| overall | 86.4% | **84.5%** | −1.9pp |
| table | 93.1% | **86.2%** | −6.9pp |
| operator-phrased | 90.7% | **88.7%** | −2.0pp |
| prose | 80.7% | 80.0% | −0.7pp |
| ungrounded / measured-wrong | 248/37 (87/13) | 248/31 (89/11) | stable |
| LooksLikeRefusal disagreement | 285/330 | 279/330 | consistent |

Every category improved or held; none regressed.

**Attribution of the gain, stated as inference not measurement.** The components landed in one
rebuild and cannot be cleanly separated. `table` improving most (−6.9pp) points at A3: a bare
`| Go | **1.26.4** |` row now embeds with its heading and header context instead of as near-noise.
A4's stemming would be expected to help all categories roughly evenly rather than concentrate on
tables, and A7 touches only documents carrying bracketed citations. Directionally consistent with
A3 being the largest contributor — not established by this run.

**The caveat that governs how to read this.** Production still has no dense arm (A1/A2 is step 3,
unbuilt). This entire improvement comes from the BM25/FTS arm getting a stemmer and better-formed
`retrieval_text`, plus A7 no longer corrupting bracketed content. **A3's real purpose — making the
dense arm able to find a table row — is not yet exercised at all.** The embedded text is now
correct; nothing reads it. Expect a second, larger movement on `table` when the dense arm is wired,
from the same change.

Raw: `2026-08-28-w2-results.json`, log `2026-08-28-w2.log`.

## Run 3 — 2026-08-30, W3 sampled read (dense + BM25 → RRF → cross-encoder rerank)

Per Dave's 2026-08-30 DECISION ("26AUG-RET eval harness: sampled read before full run"): the
newly-wired two-arm funnel measured at 18-38s/ask (vs ~7s pre-funnel), making the full
330-question harness a multi-hour run. Sample first, gate the full run on the result.

**Sample:** 55 questions, stratified from the 330-question gold set (`table` 8, `operator-phrased`
24, `prose` 23 — construction and rationale in `eval/goldset/sample-w3-55.md`). Run against the
funnel exactly as configured — `wideK=75` unchanged, no reranker-input truncation, no other funnel
parameter touched for this pass. Raw: `2026-08-30-w3-sample-results.json`, log
`2026-08-30-w3-sample.log`.

**Metric direction (checked against the code, not memory).** `eval.FalseRefused`/
`FalseRefusalRateGold` (`eval/goldrun.go`) is a **failure rate — higher is worse**: a question is
"false-refused" iff `class != "measured"` OR the answer omits the gold fact, and the rate is the
share of questions meeting that condition. Every percentage below follows that convention; the
labels in the table were not inverted.

**W2 comparability.** `eval/baselines/2026-08-28-w2-results.json` carries per-question results for
all 330 questions, including all 55 in this sample — so the table below is the exact same 55
questions scored under both funnels, not a sample-vs-population comparison:

| category | W2 (these 55) | W3 (these 55) | delta |
|---|---|---|---|
| table | 87.5% (n=8) | 87.5% (n=8) | 0.0pp — flat |
| operator-phrased | 91.7% (n=24) | 87.5% (n=24) | −4.2pp — improvement |
| prose | 69.6% (n=23) | 95.7% (n=23) | **+26.1pp — regression** |
| **overall** | **81.8% (n=55)** | **90.9% (n=55)** | **+9.1pp — regression** |

(This sample's own W2 rate differs from the 330-question population aggregate in the Run 2 table
above — 69.6% vs 80.0% for `prose` — because stratified sampling drew a subset that happened to be
easier than average for W2. The apples-to-apples comparison above is the one to trust; it makes the
regression *larger*, not smaller, than the population-aggregate comparison first reported.)

**Gate result: REGRESSION, confirmed under the corrected, apples-to-apples metric. The full
330-question run is NOT launched.** `table` is exactly flat (not the movement the review predicted
from the dense arm) and `operator-phrased` improved; `prose` — the category BM25-alone already
handled best — is where the whole regression lives.

**Prose flip list, per-question, W2 vs W3 (23 questions):** 16 failed in both, 1 passed in both,
**0 were fixed by the funnel**, and **6 flipped from passing to failing**:
`geostrategy-deterrence-3`, `isa1994-4`, `isc-china-1`, `isc-russia-1`, `jcn321-1`,
`rusi-gbad-c2-3`. Partitioning those 6 by whether the served answer text states the gold fact
(the same predicate `FalseRefused` itself uses — a text-level proxy, not a chunk-level retrieval
trace, since `ServedAnswer.RetrievedIDs` isn't wired):

- **3 retrieval/extraction misses** (`geostrategy-deterrence-3`, `isa1994-4`, `rusi-gbad-c2-3`) —
  the answer never states the correct fact at all (a wrong or absent value); the fact did not reach
  the generator correctly, whatever the cause upstream.
- **2 veto-blocks-a-correct-claim** (`isc-russia-1`, `jcn321-1`) — the answer states the gold fact
  and is still refused. See the isolation below: both reproduce **directly against the canonical
  gold passage**, with no retrieval involved at all.
- **1 measured-but-wrong** (`isc-china-1`) — `class=measured` (the veto passed), but the cited
  content doesn't state what the claim asserts. Not a veto block and not a clean retrieval miss;
  a third shape neither of Dave's two buckets covers cleanly.

No funnel-arm errors anywhere in `target.log` for the whole run (zero BM25/dense/embed failures);
every `funnel-instrument` line fired for all 55 questions at both stores. `eq-8` (table) hit the
harness's 120s timeout with both its funnel-instrument lines logged normally 13s apart — the hang
is downstream of retrieval, consistent with the already-known reranker latency tail.

### `comms-3` isolation (Dave's DIRECTIVE, 2026-08-30, step 3)

`comms-3` ("How many soldiers were needed to crew a VSC 501 satellite terminal...") was picked as
the anchor case from spot-checking, not from the flip list above — **it fails identically in both
W2 and W3** (`both_fail`, not a new regression). It is still the clearest specimen of
veto-blocks-a-correct-claim, so the isolation below is about that failure mode generally, not about
something the funnel newly broke.

**Standalone reproduction, no retrieval, no funnel, no corpus.** A throwaway probe
(`cmd/probe-cbc`, deleted after use) activated the real pinned NLI entailer directly and asked
`grounding.ChunkBacksClaim`/`ChunkEntailmentScoreTruncated` whether the REAL gold
`answering_passage` backs the REAL served claim text, for `comms-3` and the two other
veto-blocks-a-correct-claim flips:

| id | where it's refused | mechanism |
|---|---|---|
| `comms-3` | the Entailer itself | argmax label = Neutral, raw entailment probability **0.0054** (0.54%) for a near-verbatim paraphrase — a genuine model-quality gap in the interim `nli-deberta-v3-small`, not a guard or a kept-set artifact |
| `isc-russia-1` | `entityGuard` | the claim adds attribution the passage doesn't contain ("cited by the UK Intelligence and Security Committee (ISC) report") — 5 entity-words (`UK`, `Intelligence`, `Security`, `Committee`, `ISC`) present in the claim, absent from the passage. Arguably the guard working as designed against generator over-elaboration, not a bug. |
| `jcn321-1` | `entityGuard` | a genuine tokenization bug: the claim says "The **UK's** Joint Personnel Recovery Centre," the passage says "the **UK** hub." `extractEntityWords` doesn't strip the possessive `'s`, so the literal substring check for `"uk's"` fails against a chunk that plainly contains `"uk"`. Confirmed directly: `"uk's" in chunk.lower()` → `False`, `"uk" in chunk.lower()` → `True`. |

All three reproduce against the **canonical passage text**, entirely independent of retrieval, the
reranker, or kept-set size — this is evidence the veto layer's weaknesses here are **pre-existing**,
not introduced by this funnel arc. What the funnel plausibly changed is exposure: wider retrieval
(`wideK=75`, both arms) means more claims now state the correct fact at all, which means more of
them reach these two pre-existing veto weaknesses to be rejected by.

**Live isolation, step 3a (deterministic repro, one variable).** `comms-3` was rerun live twice on
the same boot — `RerankedMax` unchanged at its shipped value (8), then capped to 5 via a
per-call-read override file (`cmd/scd/attribute.go`'s `diagnosticRerankedMax`, reverted after use;
see below) — with `wideK`, fusion, and ordering all untouched:

| kept-set (k) | class | answer |
|---|---|---|
| 8 (shipped) | `ungrounded` | "A VSC 501 satellite terminal could be made operational within 15 minutes with a crew of two soldiers." |
| 5 (probe) | `ungrounded` | "A VSC 501 satellite terminal could be made operational with a crew of two soldiers, and it could be set up to provide communications within 15 minutes." |

**Still fails at k=5, identically.** Per Dave's own decision tree (step 3b): this points at
"ordering or `ChunkBacksClaim` logic itself," not the wider kept-set — confirming the standalone
result above rather than contradicting it. The wider post-rerank cut (k=8 vs the old k=5) is
**not** implicated in this failure.

**Diagnostic-only, reverted, does not ship.** The debug tracing (`api/grounding/support.go`,
`cmd/scd/attribute.go`) and the `RerankedMax` override (`cmd/scd/verbs.go`) were gated on marker
files (`/tmp/sc-debug-chunkbacksclaim`, `/tmp/sc-rerank-max-override`), absent by default and
inert on every non-diagnostic boot. All three files were reverted to their pre-probe state (`git
diff` confirms zero residual change on two of them; `verbs.go`'s remaining diff is the earlier,
unrelated `FinalMax`→`RerankedMax` funnel-wiring change from earlier this arc, not probe residue).
`cmd/probe-cbc` was deleted. `citations.sh --check` and `TestG09` both pass post-revert.

**Corrected earlier claims.** The initial version of this report speculated that `comms-3`'s
kept-set size and RRF-fused ordering were a "plausible interaction point," and separately flagged a
`dcp-3` cross-store-crowding signature as a newly-reproducible wiring defect. The kept-set
speculation is now measured, not just corrected: k=5 does not fix it, so kept-set size is ruled
out for this case specifically. The `dcp-3` crowding observation (1/55) was not re-examined in this
pass and stands as reported — a real, separate finding, not touched by this isolation.

**Next step is not the full run.** Two independent, pre-existing veto-layer weaknesses (NLI
paraphrase insensitivity; `entityGuard`'s possessive-tokenization gap) now have more surface area
to bite on because the funnel gets more claims to state facts correctly in the first place. Fixing
either is a funnel-adjacent but distinct unit of work from anything in this arc, and whether
`dcp-3`'s crowding shape recurs beyond 1/55 is still open.

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.
