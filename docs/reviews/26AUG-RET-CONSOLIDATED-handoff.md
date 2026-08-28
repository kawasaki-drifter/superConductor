# 26AUG-RET — Grounding & Retrieval Review: Consolidated Handoff (FINAL)

**Date:** 2026-08-28
**Supersedes and merges:** 26AUG-RET-handoff-brief.md, 26AUG-RET-ASBUILT-addendum.md, 26AUG-RET-decision-record.md. This is the single authoritative document; discard the three parts.
**Origin:** External adversarial review of corpus provisioning and retrieval, commissioned by Dave after persistent retrieval failures (questions the corpus demonstrably answers coming back unanswered, with the failure mode shifting after each fix). Includes an as-built code verification pass of the working tree.
**Governance:** This is review output plus owner decisions. Items marked **BINDING** are Dave's decisions and are not to be relitigated. Everything else is adjudicated under the standard ledger process; builder/reviewer separation applies. Every measurement-gated item is adjudicated by the P1 harness; where this document and the harness disagree, the harness wins.

---

## 0. BINDING — Model provenance policy

Target market is UK/NATO national security. Country-of-origin is a hard procurement rule, not a technical-risk judgement. Do not relitigate on capability grounds.

- **Tier 1 (trust-bearing path):** generation, retrieval scoring (embedding + reranking), grounding verification, parsing. Chinese-origin models are **excluded**. Western-origin or fully auditable weights only.
- **Lineage rule (D1, RESOLVED — full-lineage):** no PRC origin anywhere in a Tier-1 model's lineage — weights, backbones, distillation teachers, or training-data provenance where disclosed. Rationale: a weights-only rule fails the first lineage question in an audit, and the compliant path is independently superior. Consequence: Ettin's *published rerankers* are out (Qwen-teacher score distillation in their recipe); Ettin/ModernBERT *encoders* remain in (trained from scratch on open data).
- **Tier 2 (contained lanes): EMPTY (D3, RESOLVED — Qwen dropped entirely).** Plan of record has zero Tier-2 occupants; the tiering policy ships with an empty Tier 2, which is the strongest presentable form. The Tier-2 control design in §5 is retained for the structured-lookup lane regardless of model, because it is correct engineering independent of provenance. Confirmation gate: parity eval on the table-question gold set (Tier-1 generator vs Qwen3-Coder) before the lane ships; reopen only if parity fails, with numbers.
- **Deliverable — Model Bill of Materials (MBOM):** per model: origin, licence, training-data disclosure level, weights hash, role, lineage notes, and (for exclusions) the reason. Versioned document; a sales asset for this audience, not overhead. Known lineage traps to record: mxbai-rerank-v2 is Qwen-backboned; Ettin rerankers used mxbai score-distillation; BGE is BAAI. **As-built violation to fix:** `services/knowledge/funnel.go`'s comment and gates/L2.5's revival condition name mxbai-rerank as the planned cross-encoder — update both to the Tier-1 reranker in §3 so the deferred lane cannot revive with a policy violation baked in.

## 1. Root cause of the presenting symptom (as-built, verified in code)

**A1 — The production ask path retrieves 5 BM25 hits and grounds against exactly those.** `cmd/scd/verbs_prod.go` (`queryAwareRetrieve`) drives grounding with `k = knowledge.FinalMax` (= 5) straight into `Store.Retrieve`, whose Text arm is a single FTS5/BM25 query. The precision funnel — retrieve wide → RRF → cross-encoder rerank → trim — exists only as pure functions (`FuseRRF`, `Trim` in funnel.go); nothing in production calls them with two arms. The shipped system is one lexical retriever, cut at 5, no rerank, feeding a veto that suppresses anything imperfect. The tree's own comments document the consequence three times: the Go-version row at rank 7 (store.go ftsQuery comment), the L5.6 table dilution (ingest.py 24INGEST-P3), and appliance answers at ranks 3–6 returning ungrounded (cmd/scd/self_knowledge.go). "It's in there and the box says it isn't" is recall@5 through one arm. Contributing factors:

- **A2 — the dense arm is paid for and unused.** Every chunk is embedded at ingest (ingestion/embed.py) and stored in `corpus_embedding`, then never read at query time.
- **A3 — embeddings are computed over bare `chunk_text`, not `retrieval_text`** (`ingest.py`: `vec = embed.embed(chunk_text)`), so the heading-path/table-header enrichment reaches only the BM25 index. A row like `| Go | **1.26.4** |` embeds as near-noise. The 24INGEST-P3 rationale for keeping enrichment out of the *cited* text is correct and does not apply to the *embedded* text: embed `retrieval_text`, cite `text`.
- **A4 — the FTS5 index has no stemmer.** `USING fts5(retrieval_text, content='corpus_chunk', content_rowid='rowid')` — default unicode61: "layers" does not match "layer". Add `tokenize='porter unicode61'` in BOTH schema copies (ingestion/corpus.py and services/knowledge/store.go — they must stay byte-identical) and re-provision. The hand-rolled `ftsStopwords` list is a manual compensation for missing query rewriting and reranking; keep it, stop growing it.
- **A9 — budget-constant tuning is standing in for reranking** (self_knowledge.go's budget 1/2/3/5 history). A reranker eliminates that labour: retrieve wide, let the cross-encoder decide.

## 2. Findings register

**P1 — Retrieval eval harness (NARROWED by the code pass; still implementation step 1).**
The harness *machinery* exists and is sound: `eval/goldenset.go` (recall@k, citation accuracy), `eval/refusal.go`, `eval/redteam.go`, gated by G-S6d. What is missing is everything it consumes:
- The only golden set is four synthetic cases with hand-authored candidate lists (gates/SPINE/s6/g_s6d_retrieval_golden_test.go) exercising only `FuseRRF` — it never touches the real corpus, real FTS, or real embeddings. The refusal set is five fixtures over a toy corpus.
- **Build:** 150–300 questions over the actual corpus, each annotated with answering document + passage; include table facts, cross-document questions, scanned-source questions, and operator-phrased questions sharing no vocabulary with doctrine text. End-to-end runner: question → served /v1/ask path → per-stage capture (parse fidelity; chunk recall@k pre-rerank; post-rerank recall@k/nDCG; answer faithfulness; false-refusal rate).
- **Refusal metric redefinition (RESOLVED, adopted):** a gold-answerable question is FALSE-REFUSED iff the served envelope's class ≠ `measured` OR the answer omits the gold fact. `LooksLikeRefusal` is demoted to a supplementary surface check. As written it matches chatbot-decline phrases and explicitly excludes does-not-state outcomes — i.e., it scores this system's characteristic failure as a successful answer.
- Harness runs as a release gate; every retrieval-affecting change reports before/after numbers to the ledger.

**P2 — Refusal telemetry.** Two failure classes need distinguishing per query: retrieval miss (evidence never reached the generator) vs veto false-positive (correct answer generated, then suppressed). Every refusal emits a machine-readable trace: retrieved candidates + scores, fusion result, reranker scores, verifier verdicts, which gate fired. The AND-gate veto hardening multiplies false-refusal rate with each added gate; P1's false-refusal metric bounds it. "Refusal is a system property" stays as invariant; the refusal *rate on answerable questions* becomes a measured, bounded quantity.

**P3 — Grounding verifier is the wrong model class. Replace, do not tune.**
cross-encoder/nli-deberta-v3-small is a 2021-era sentence-pair MNLI model (~512-token window); verifying answers against retrieved chunks is a different task (long, multi-fact premises). Observed defects — non-deterministic table-fact refusals, wrong-direction entailments — are the textbook signature. **Measured mechanism (A6):** parent-fallback entailment (`ChunkBacksClaimWithFallback`) feeds parent sections bounded at `_PARENT_CHAR_LIMIT` = 18,000 chars into a ~512-token scorer — up to ~90% of a max-size parent premise is structurally invisible, while `GroundedChildOnly` semantics imply the whole section was read. Keep the adopted argmax-over-candidates architecture and the parent-fallback design; swap the scorer for a grounding-specific verifier, all Tier-1 clean: **MiniCheck** (UT Austin; RoBERTa/Flan-T5 variants for speed, 7B for ceiling — long-premise by design), **Granite Guardian** (IBM), or **LettuceDetect** (ModernBERT-based, span-level). This also recovers most of the abandoned decompose-then-verify spike's benefit: claim-level checking is baked into these models.

**P4 — No reranker: the largest pure-quality gap.** Standard pattern: retrieve wide (50–100 candidates from fusion) → cross-encoder rerank → top 5–8 to generator; public benchmarks put reranking at +5–15 MRR on hard sets. **Reranker plan (D1-resolved):** interim — a plain ModernBERT cross-encoder trained on open QA data with no Chinese teacher in the recipe (verify per model card before MBOM entry). Target and end state — **own fine-tune** from a ModernBERT/Ettin encoder on the P1 gold set + synthetic doctrine question–chunk pairs (published recipe): sovereign lineage plus domain adaptation, and the strongest supply-chain story available. ModernBERT's 8k context lets the reranker score whole parent sections.

**P5 — Embedder (RESOLVED): Granite-Embedding-R2 default; snowflake-arctic-embed-l-v2.0 challenger.** Both Apache 2.0, US origin; Granite adds the strongest compliance line in the category (trained only on permissibly licensed data). nomic-embed-text (Feb 2024, 137M) is retired. EmbeddingGemma is demoted on licence grounds (Gemma terms: use policy + downstream flow-down — a legal review a government-market appliance doesn't need while two Apache 2.0 peers exist); reconsider only if it beats both on the harness by a margin worth that review. A/B the two on the gold set; pin embedder identity to index version. **Migration riders, bundled into ONE re-provision:** embed `retrieval_text` (A3); porter tokenizer in both schema copies (A4); batch embedding — one HTTP call per chunk today, serially (A8); and **recompute `_CHUNK_CHAR_LIMIT`** — 4,500 was measured against nomic's context window and is a correctness constant, not a preference.

**P6 — Retrieval mechanics.** (1) Contextual enrichment and (2) small-to-big/parent-child are **already implemented and verified** (heading path + table header in `retrieval_text`; parent spans at ingest, parent join in Retrieve, veto fallback) — the remaining gap is A3 (dense lane misses the enrichment). (3) **Query rewriting is missing entirely:** operators are non-technical and phrase questions in nothing like doctrine prose; generate 2–3 query variants + extracted keywords before retrieval (generator or a small resident model). Likely a large share of the "I know it's in there" residue after the funnel lands.
**Dense store (RESOLVED): brute-force cosine in-process now.** Corpus is currently hundreds of chunks; a full scan of `corpus_embedding` is sub-millisecond, needs no schema change, and adds no loadable C extension to the signing/notarisation/custody surface. Build sqlite-vec only when the trigger fires: corpus > 50,000 chunks OR dense-arm p95 scan > 30ms on target hardware.

**P7 — Generator (RESOLVED): gpt-oss-20b default loadout.** ~13GB MXFP4, MoE decode speed, 131k context, Apache 2.0, US origin. olmo3-instruct:7b is retired on acceptance — a dense 7B on 64GB is the weakest link relative to budget, and several defect classes (wrong-direction admissions, brittle refusal-contract adherence) are characteristic small-model behaviour. OLMo-3-32B is NOT the default: its advantage (fully open training data) answers a requirement no target customer has stated, at +6GB resident and slower decode. Actions: benchmark OLMo-3-32B through the harness once; record the measured delta in the MBOM; document it as the offered configuration if a customer makes training-data auditability a hard requirement. gpt-oss-120b does not fit alongside the resident stack — excluded.

**P8 — Parsing cannot honour "load anything from any source" as built.**
- **A7 (granularity):** `ingest_dir` fails closed at *corpus* granularity — first unsupported extension (allowlist: .txt/.md/.text/.pdf) or first failed document aborts the entire run and writes nothing. One .docx in an operator's folder = nothing provisions. The atomicity invariant is right; the granularity is wrong. Move to per-document admit/quarantine with a stated reason, atomic write of the admitted set, never a silent skip.
- **A7 (content mutation, RESOLVED):** DELETE the `re.sub(r"\[\d+\]", "", text)` strip in `_read_pdf` — it mutates content corpus-wide (UK neutral citations lose their year token: "[2026] EWHC 123"; bracketed sub-clauses; bracketed table values). Keep the `<!-- image -->` removal (genuine Docling artefact). If footnote noise measurably hurts on the harness, fix with a scoped span-aware strip, never a corpus-wide regex.
- **Triage router:** born-digital with a clean text layer → fast Docling path; scanned/image-heavy/low-confidence → VLM path. Resident fast VLM: **granite-docling-258M** (Docling's own `--pipeline vlm`). Heavy offline lane: **olmOCR-2** (AI2, 7–8B; ingest is offline and latency-tolerant). PRC parsers (dots.ocr, DeepSeek-OCR, PaddleOCR-VL, MinerU) lead public benchmarks and are excluded under §0 — capability cost accepted. Treat all parser output as untrusted, especially multi-header and cross-page tables; P1's parse-fidelity metric decides.

**P9 — Ingest-time self-verification (product feature).** At provisioning, generate N questions per document from its own content, run them through the full retrieval stack immediately, and emit a per-document receipt: parsed / indexed / **provably retrievable** — or quarantined with a stated reason. Never silently degrade. Converts "load anything without worrying" from an unkeepable promise into a receipt, and is a demo asset. Pairs with the A7 granularity change.

**P10 — Bounded agentic retrieval loop (LAST; gated on P1 showing the single-shot ceiling).** When reranker top-score is weak or the verifier rejects a draft: rewrite query and re-retrieve, max 2–3 rounds, deterministic stopping rules, every round logged. Do not build until hybrid+rerank+enrichment numbers plateau. **Structured-lookup lane:** deferral stands; the reopen trigger is operationalised — if table questions still fail on the harness after enrichment + reranking, it has fired; lane design per §5.

## 3. Tier-1 model lineup (final)

| Role | Pick | Origin / licence | Status |
|---|---|---|---|
| Generator | gpt-oss-20b | OpenAI, Apache 2.0 | RESOLVED (P7); OLMo-3-32B benchmarked once as documented alternative |
| Embedder | Granite-Embedding-R2 (default) / arctic-embed-l-v2 (challenger) | IBM / Snowflake, Apache 2.0 | RESOLVED (P5); A/B on harness |
| Reranker | ModernBERT cross-encoder (interim) → own fine-tune from ModernBERT/Ettin encoder | Open, D1b-clean | RESOLVED (P4/D1) |
| Verifier | MiniCheck (RoBERTa or 7B) / Granite Guardian / LettuceDetect | UT Austin / IBM / EU | Pick on harness (P3) |
| Parser (fast) | granite-docling-258M | IBM | Resident |
| Parser (heavy) | olmOCR-2 | AI2 | Ingest lane, load on demand |

**Excluded (record in MBOM with reasons):** all Qwen models incl. Qwen3-Embedding/Reranker/Coder; BGE/BAAI; mxbai-rerank-v2 (Qwen backbone); Ettin published rerankers (Qwen-teacher distillation, D1b); EmbeddingGemma (licence, revisitable); dots.ocr; DeepSeek-OCR; PaddleOCR-VL; MinerU; olmo3-instruct:7b (capability, retired); gpt-oss-120b (budget); nomic-embed-text (superseded).

**Resident budget (64GB, GPU-usable ≈ 65–75%):** gpt-oss-20b ~13GB + embedder ≤1GB + reranker ~0.5GB + verifier 0.5–5GB + granite-docling ~0.5GB + KV headroom ⇒ ~20–28GB steady state. Comfortable under the loadout budget; shed-order unaffected. olmOCR-2 loads on demand in ingest windows only.

## 4. Verified strengths — do not move these

Contextual enrichment (heading path + table header in retrieval_text, kept out of the cited span) is implemented and well reasoned. Table row-serialization has correct locator discipline. Parent-child chunking is implemented end to end with the `GroundedChildOnly` marker surfaced honestly. RRF fusion is correctly rank-based with deterministic tie-breaks. The provenance/locator/custody engineering (verbatim-span contract, corpus index custody, spill withholding, fail-closed atomic writes) is excellent. The defects concentrate in exactly two stages — candidate recall and the verifier — between an operator's question and the evidence.

## 5. Structured-lookup lane control design (retained; model-independent)

- Lane model emits **SQL only**. Emission parsed against a grammar + allowlist before execution: SELECT-only, allowlisted schema, no ATTACH/PRAGMA/writes, bounded LIMIT. Non-conforming emission ⇒ deterministic refusal, no retry-with-more-rope.
- Execution in a separate helper process: App Sandbox or sandbox-exec profile as a launchd peer (fits existing superd/scd architecture), read-only mount of the tables store, no entitlements, timeouts + resource caps.
- The grammar is the control; the sandbox is defence-in-depth. Arbitrary-Python-in-a-sandbox is the weak version — do not build it.
- Results surfaced with a "computed via query lane" provenance label (measured-vs-inferred visibility principle).
- Lane model is the Tier-1 generator (D3); parity eval vs Qwen3-Coder is the confirmation gate before ship.

## 6. Implementation order

1. **P1 (narrowed) + P2:** gold set over the real corpus, end-to-end runner with per-stage capture, refusal-metric redefinition, refusal telemetry. Everything downstream is adjudicated by this.
2. **One re-provision bundling the quick recall wins:** porter tokenizer (A4) + embed `retrieval_text` (A3) + Granite-R2/Arctic A/B (P5) + batch embedding (A8) + recomputed chunk ceiling + deleted citation stripper (A7). One corpus rebuild, measured before/after.
3. **Wire the funnel for real (A1/A2):** dense arm as brute-force cosine over stored vectors, retrieve ~75/arm, `FuseRRF`, interim ModernBERT reranker (P4), `Trim` to 5–8. Retire the budget-constant tuning treadmill (A9). Fix the funnel.go/gates-L2.5 mxbai reference (§0).
4. **P3 verifier swap** (A6 mechanism; pick on harness).
5. **P9 ingest self-verification + A7 per-document quarantine; P8 triage router + olmOCR-2 heavy lane.**
6. **Own-reranker fine-tune** (P4 end state) once the gold set is mature enough to train on.
7. **P10 bounded loop / structured lane** — only when the harness shows the single-shot ceiling or fires the table-question trigger.

## 7. Review-integrity note

The commissioning concern was reviewer bias. The structural mitigation is P1: gold-set numbers adjudicate every claim here, including model picks — every resolved decision above with a measurement gate (D2 benchmark, D3 parity, embedder A/B, dense-store trigger, stripper reopen) is confirmed or overturned by the harness, and the harness wins any disagreement with this document.
