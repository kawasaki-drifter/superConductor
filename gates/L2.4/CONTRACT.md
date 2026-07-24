# `gates/L2.4` — ingestion: the frozen contract

*`docs/02-DELIVERABLES.md` L2.4 owns the scope; `docs/01-ARCHITECTURE.md` §7 and `docs/00-PRODUCT.md` own the
properties; `docs/02` S.1 owns the injection-containment seam. This owns the **seam and the invariants**, not
the pipeline. Read those first — this does not restate them.*

Authored from `PROPOSAL-L2.4-GATEABLE.md` and `OPEN-FINDINGS.md` `24L24-P1` (REVIEWER lane), **before any
implementation exists** (`docs/03-METHOD.md` §4). Frozen from here.

---

> **[OPERATOR DECISION 2026-07-23 — `PROPOSAL` §6 answered: YES, scoped.]** The loop **may** build Python in
> `ingestion/`. `A05` already zones it, this gate observes **store state** rather than pipeline internals, so
> the Python is verifiable without being trusted. **The scope is the DETERMINISTIC, TEXT-ONLY path**: chunk,
> mandatory provenance, dedup, injection tagging, embed via the already-provisioned Nomic model. The
> deterministic gate **must go green with no network access and no model downloads** — if it cannot, the
> pipeline has acquired a dependency that does not belong at this tier, and that is a finding, not a reason to
> relax the gate. **Docling-for-PDF, OCR and Whisper are LIVE** and wait for a hardware session; they are not
> in the loop's scope and must not be started to make a deterministic gate pass.

## 1. What is gated — the effect, never the pipeline

L2.4 is provisioning-time **Python** (`docs/05-REPO.md` §2; `A05` zones `ingestion/`). The reviewer and builder
work in Go, so four passes parked this unit as "out of scope." **The premise is right and the conclusion does
not follow** (`PROPOSAL` §1): the gate does not observe the pipeline — it observes the pipeline's **effect on
the corpus artefact**, which the architecture has already isolated behind a hard boundary:

> `services/knowledge/store.go:237-241` — *"There is no exported write path on Store for the corpus. Ingestion
> (provisioning-time Python) writes the file directly while the system is not serving; the serving process only
> reads."*

So the corpus **SQLite file is the seam**, and it is a pure artefact. A Go gate runs the real pipeline over a
committed fixture corpus and asserts invariants on the resulting store **through the store's own read
primitive** — `knowledge.Store.Retrieve` (L2.5). Never a mock (that tests the gate's model of the schema);
never raw SQL into `corpus_chunk` (that tests L2.5's `Retrieve` filter, not L2.4's ingestion). This is the
effect-observation `docs/06` §2 demands, and it is language-agnostic by construction.

### What the gate must NOT do (`PROPOSAL` §3, and the `23-F1` / `G1.3d` lesson)

- **No scanning `ingestion/*.py`** — grepping for `docling`/`whisper` observes a token, not an effect.
- **No asserting which libraries ran** — the deliverable names Docling/OCR/Whisper as the *means*; the gate
  binds the *result*. Binding the means freezes the toolchain and gates nothing about correctness.
- **No mocked store, no direct `corpus_chunk` writes** — the invariants are about the real artefact.
- **No network at gate time** — text-only fixtures; the OCR/ASR paths are a separate LIVE concern (§4).

## 2. The frozen invocation seam — reviewer-owned

The gate invokes ingestion as an opaque subprocess. **This seam is frozen here so the implementation cannot
shape it** (`docs/03` §4 — "You own the contract, not just the assertion"):

```
scripts/ingest.sh  <corpus_dir>  <store_path>
```

- **`corpus_dir`** — a directory of source documents (the committed fixture, `gates/L2.4/fixtures/corpus/`).
- **`store_path`** — the SQLite corpus file to write. The gate passes a fresh `t.TempDir()` path, so ingestion
  never writes under `gates/` (the `L1.3` loadout-relocation lesson: provisioning output stays out of the
  protected tree).
- **Semantics** — runs the provisioning-time ingestion pipeline (`ingestion/`, Python, `A05`) over every
  document in `corpus_dir`: provenance, injection screening, dedup, embed, index (`docs/02` L2.4). Writes the
  provisioned corpus into `store_path` using the schema the serving store reads (`store.go` `corpus_chunk`).
- **Fail-closed** — exits **non-zero** if any document cannot be fully ingested (`docs/00` §2; `docs/04` #13).
  A half-provenanced corpus is never left behind (invariant (e)).

**Builder dependency.** `scripts/ingest.sh` is a thin, Go-free wrapper into `ingestion/`. It does not exist at
HEAD — so every gate here is **RED at HEAD** by preflight, which is the correct starting state
(`gates/README.md`), not a defect. The builder builds the seam to this contract.

## 3. The invariants — each traced to a frozen deliverable (`PROPOSAL` §2)

| # | Invariant, observed on the store after a real ingest | Source | Gated |
|---|---|---|---|
| a | **Mandatory provenance.** Every retrievable chunk carries provenance; an unprovenanceable document is **refused, not ingested unlabelled.** | `docs/02` L2.4; `docs/00` — absence honestly represented | frontier — unauthored (see §5) |
| b | **Injection tags travel.** A known-injection fixture is flagged at ingest **and the flag is still present in what `Retrieve` returns**; a clean fixture is **not** flagged. | `docs/02` S.1 — tags "travel from ingestion and are **re-checked at retrieval assembly**"; `store.go:108-109` | **`g24b`** |
| c | **Dedup.** The same content ingested twice yields one chunk. | `docs/02` L2.4 ("dedup") | frontier — unauthored (see §5) |
| f | **Provenance survives dedup.** Two byte-identical documents dedup to one chunk, and **both** source documents are recoverable from the store; a distinct document's chunk is attributed only to itself. | `docs/02` L2.4 ("mandatory provenance", "dedup"); `PROPOSAL` §2(a),(c); `24L24-F1` | **`g24f` — REVIEWER-lane, RED at HEAD** |
| d | **Embeddings present and dimensioned.** A chunk without an embedding is not silently indexed. | `docs/02` L2.4 ("embed, index") | frontier — unauthored (see §5) |
| e | **Fail-closed on partial ingest.** An interrupted run leaves no half-provenanced corpus. | `docs/00` §2; `docs/04` #13 | frontier — unauthored (see §5) |

**(b) is the load-bearing gate and is authored first** (`24L24-P1`: *"If only one gate is authored, author the
injection-tag seam"*). It is the **seam class nobody owns** — spanning L2.4 (ingestion) and S.1 (retrieval
assembly) — the recurring hole behind `23L12-F1` / `23STORE-F1` / `23STORE-F4`.

## 4. Deterministic vs LIVE — this unit is LIVE

`PROPOSAL` §4 framed invariants (a)–(e) as *deterministic RED-at-HEAD drivers over a text-only fixture*. **That
framing is optimistic and this contract declines to bake it in.** Observing ingestion's effect requires
*running ingestion*, and ingestion mandatorily embeds every chunk (invariant (d), fail-closed) — so a real run
needs the **resident embedder**, exactly as `gates/compute` needs the real sandbox and `gates/L1.3`'s live half
needs real weights. There is no honest, topology-independent static check that observes the effect without
running the pipeline; a screen-only or embed-free shortcut would be the gate teaching ingestion a shape it must
not (`docs/06` §2). What §4 *does* correctly exclude is the **network** — OCR/ASR weight downloads. The text
fixtures need no OCR/Whisper; the embedder is `docs/02` L2.5's *always-resident* model, present on a provisioned
box.

So L2.4 gates are **LIVE** (`//go:build gate && livegate`), certified on the box via
`sh scripts/mutants.sh --apply-live gates/L2.4`. `gates/L2.4/live_only_test.go` (`//go:build gate`, a
`t.Skip` marker, **not** a `g*_*.go` file, no mutant owed) keeps the package compilable under
`just gates` — the same anchor `gates/compute` carries.

## 5. Scope of this pass, and what stays open (honest handoff)

This pass authors the contract and **`g24b` only** — the sanctioned minimum. Invariants (a), (c), (d), (e)
remain **frontier gate-first work**: they are authorable **only while L2.4 is unbuilt** (once the code exists,
gates freeze — `docs/03` §4). `24L24-P1` §6's operator decision (whether the loop may build Python in
`ingestion/` at all) is **still open**, so L2.4 will not be built imminently — leaving a window for a
subsequent reviewer pass to author (a), (c), (d), (e) against this same frozen seam **before** any build. If
that window is missed, those invariants are forgone; recorded here so a dropped gate and a deferred one do not
look alike.

## 6. Frozen surface it reads (all L2.5 / L2.2, already built — `services/knowledge`)

```go
package knowledge

func Open(path string) (*Store, error)                                  // creates schema idempotently; reads empty
func (s *Store) Retrieve(ctx context.Context, q RetrieveQuery) ([]Chunk, error)
func (s *Store) Close() error

type RetrieveQuery struct { Text string; TopK int }                     // TopK REQUIRED, > 0
type Chunk struct { ID, DocID, Text, Provenance, InjectionTag string }  // InjectionTag travels from ingestion (store.go:304)
```

The gate binds `Chunk.InjectionTag`. It does not restate the schema — a signature drift means the gate does not
compile, and that is the signature check (`gates/README.md`).

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-24 | Contract + `g24b` (injection-tag seam) authored, gate-first, LIVE. | `OPEN-FINDINGS` `24L24-P1` (REVIEWER lane); `PROPOSAL-L2.4-GATEABLE.md`. |
| 2026-07-24 | `g24f` (provenance-survives-dedup, LIVE) added **after** L2.4's code exists — an exception to the freeze, recorded per `docs/03` §4. | `OPEN-FINDINGS` `24L24-F1` (**OPEN · REVIEWER lane**), a measured HIGH defect Dave marked live. Not voluntary late-authoring of the forgone (a)/(c)/(d)/(e) (that is the shaped-to-code disease this loop declined at `fe51d87`); the discriminator is that `g24f` is **RED at HEAD** on its recovery half (`twin-b.txt` discarded), which a gate shaped to the current code could not be. Independent of `24L24-F2` (HELD · OPERATOR): filename substring-recovery survives any richer provenance F2 later mandates. Mutant owed at acceptance once the builder greens it. |
| 2026-07-24 | `g24f` mutant `g24f-drop-provenance-accumulation` authored + certified; `--apply-live gates/L2.4` **4/4 RED**. L2.4 mutant pass complete. | ACCEPTANCE (builder greened `g24f` at `3f9f314`). Mutant reverts the accumulation → duplicate discarded whole (24L24-F1 reproduced); reds **only** the recovery half (twin-b unrecoverable), half 1 (dedup preserved) and half 3 (accuracy) stay green — deletes the guarded property, nothing adjacent. `REVIEW-24L24-F1-accept.md`. |
