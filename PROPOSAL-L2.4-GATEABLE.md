# PROPOSAL — L2.4 (ingestion) is gateable, at the store seam

**Status: PROPOSAL. No gate authored, no contract written, no pipeline built.** Addressed to Dave; the gate
contract itself is **reviewer** work (`docs/03` §3), and §5 below explains why this pass must not write it.

## 1. The diagnosis — L2.4 is not out of scope, it is being aimed at the wrong artefact

Four consecutive loop passes have parked L2.4 as *"Phase-4 / out-of-Go-scope: provisioning-time Python"* and
converged on that basis. The reasoning is: the reviewer and builder work in Go, the pipeline is Python,
therefore nothing here is gateable. **The premise is right and the conclusion does not follow.** The gate does
not have to observe the pipeline. It has to observe the pipeline's **effect**, and the architecture has
already isolated that effect behind a hard boundary:

> `services/knowledge/store.go:237-241` — *"the corpus: READ-ONLY AT RUNTIME. There is no exported write path
> on Store for the corpus. Ingestion (provisioning-time Python) writes the file directly while the system is
> not serving; the serving process only reads."*

So the corpus **file** is the seam, and it is a pure artefact: bytes on disk with a schema. A Go gate can run
the pipeline as a subprocess over a fixture corpus and then assert invariants on the resulting store. That is
language-agnostic, deterministic, and exactly the effect-observation `docs/06` §2 demands — and it is *more*
robust than a Python-side test, which would observe the implementation's own idea of what it did.

**Nothing structural blocks this.** `A05` already permits Python in exactly two zones and names one of them
`ingestion/` (`antipattern_test.go:223-224`, `docs/05` §2). The zoning was written for this unit.

## 2. Candidate invariants — each traced to a frozen deliverable, none invented here

| # | Invariant (observed on the store, after a real ingest run) | Source |
|---|---|---|
| a | **Mandatory provenance.** Every chunk carries source, locator, and ingest identity. A document that cannot be provenanced is **refused, not ingested unlabelled.** | `docs/02` L2.4 ("mandatory provenance"); `docs/00` — absence is the only honest representation of absence |
| b | **Injection tags travel.** A known-injection fixture is flagged at ingest **and** the tag is still present in what `Retrieve` returns. | `docs/02` S.1 — tags "travel from ingestion and are **re-checked at retrieval assembly**" |
| c | **Dedup.** The same content ingested twice yields one chunk. | `docs/02` L2.4 ("dedup") |
| d | **Embeddings present and correctly dimensioned** for the provisioned embed model; a chunk without an embedding is not silently indexed. | `docs/02` L2.4 ("embed, index") |
| e | **Fail-closed on partial ingest.** An interrupted run leaves no half-provenanced corpus — either the batch is present and provenanced, or it is absent. | `docs/00` §2; `docs/04` #13 (fail closed) |

**(b) is a seam gate spanning L2.4 and L2.5**, and it is the most valuable one on the list. It is also exactly
the class of gate that no unit-owner writes — the recurring hole behind `23L12-F1`, `23STORE-F1` and
`23STORE-F4`. If only one gate is authored from this proposal, author (b).

## 3. What the gate must NOT do

- **No scanning `ingestion/*.py`.** Grepping the pipeline for `docling`/`whisper` observes a token, not an
  effect — the `G1.3d` error (`23-F1`) relocated into a new unit.
- **No asserting which libraries ran.** The deliverable names Docling/OCR/Whisper as the *means*; the gate
  binds the *result*. Binding the means freezes the toolchain and gates nothing about correctness.
- **No mocked store.** The invariants are about the real SQLite artefact. A mock would test the gate's own
  model of the schema.
- **No network at gate time** — see §4.

## 4. The split this unit needs: deterministic vs LIVE

L2.4's full path needs OCR and Whisper weights, and ingestion is by design the **briefly-online**
provisioning act (`docs/02` L5.5). A gate that must download models is not runnable offline and would be the
first gate in the tree that needs the network. The unit should therefore split the way L1.2 and L1.3 already
do:

- **Deterministic gates** — invariants (a)–(e) over a **text-only fixture corpus**, needing no OCR/ASR
  weights. These are the frontier gates and can be RED-at-HEAD drivers today.
- **LIVE gates** — the Docling/OCR/Whisper paths, run against provisioned weights on the box, certified the
  way L1.3's live half was.

A **committed fixture corpus** is therefore itself a small deliverable: a handful of text documents, one
deliberately unprovenanceable (for (a)), one duplicated (for (c)), and one carrying an obviously synthetic
injection string (for (b)).

## 5. Why this pass proposes rather than authors

`docs/06` §3: the audit writes findings, never fixes. More specifically, I have now read the store schema and
the deliverable text closely enough to have a concrete implementation in mind — which makes me exactly the
wrong author for a gate that must not encode an implementation's contours. The invariants above are stated as
**properties with their source**, deliberately not as assertions to transcribe.

## 6. The open question that is genuinely Dave's

**Can the loop build this at all?** The builder works in Go; this is Python in `ingestion/`. Three answers,
all legitimate, but it should be chosen rather than discovered:
1. **The loop builds it** — needs `PROMPT-BUILD.md` to say Python in `ingestion/` is in scope.
2. **Dave builds it by hand** against a reviewer-frozen contract — the contract is what makes that session
   safe, and is worth authoring even if the loop never touches the unit.
3. **The unit is deferred** with a recorded revival condition — legitimate, but note what it blocks (below).

## 7. What this unblocks, and what stays blocked behind it

- **`23-F2`** is DEFERRED explicitly on Phase-4 ingestion: `/v1/ask` returns `ungrounded` honestly because the
  corpus is empty, and G1.3a cannot be tightened until there is something to ground against.
- **S.6's retrieval golden set** (recall@k + citation accuracy) needs a corpus to be a golden set *of*. S.6 is
  the largest remaining gap between what this repo proves and what the product promises — it proves the
  plumbing is honest and measures nothing about whether answers are good — and it sits behind this unit.
- **L2.6 interaction:** the embed model's dimensionality and the index's on-disk footprint are inputs to the
  resident-set and disk budgets. Ingesting at scale before that is checked is how the budget gets discovered
  in the field rather than enforced at provisioning.
