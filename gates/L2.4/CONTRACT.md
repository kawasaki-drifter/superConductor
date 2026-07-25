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
| g | **Locator + ingest identity.** Every retained chunk carries a **locator** whose character-offset span points *inside* its source (brackets the chunk's real text region, not merely names the document) and an **ingest identity** (provisioning-run id + admission timestamp); a chunk that cannot supply either is refused, not stored unlabelled. Distinct runs carry distinct ids. | `docs/02` L2.4 (amended 2026-07-24: source·locator·ingest-identity); `docs/00` §2; `24L24-F2`/`24L24-F3` | **`g24g` — REVIEWER-lane, RED at HEAD** |
| h | **The locator is PER-SOURCE — every source in a chunk's provenance carries its OWN offset.** For a deduped chunk that names N source documents (invariant (f)), the locator that recovers its text differs per source (the same content sits at a different offset in each document). Slicing **each** named source at **its** stored span recovers the chunk's exact text; a single span shared across N sources mis-cites every source but the first. | `docs/02` L2.4 (locator "cite INSIDE a source"); `docs/00` §2 ("cited to the source", true for **every** cited source); invariant (f) many-to-many; `24L24-F1`/`24L24-F3C` | **`g24h` — REVIEWER-lane, RED at HEAD** |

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

`g24b`/`g24f` bind `Chunk.InjectionTag` / `Chunk.Provenance`. They do not restate the schema — a signature
drift means the gate does not compile, and that is the signature check (`gates/README.md`).

### 6a. The extended surface `g24g` freezes — reviewer-owned, RED at HEAD until built (`24L24-F3`)

`docs/02` L2.4's amendment (2026-07-24) makes locator and ingest identity **mandatory** provenance fields.
Because the reviewer owns the seam (`docs/03` §4 — "you own the contract, not just the assertion"), the shape
the builder must expose through `Retrieve` is frozen **here**, before the code exists, so the implementation
cannot shape it:

```go
type Chunk struct {
    ID, DocID, Text, Provenance, InjectionTag string
    Locator    Locator  // where in the source this chunk's text lives (docs/02 L2.4 field 2)
    IngestID   string   // provisioning-run id that admitted this chunk (field 3)
    IngestTime string   // RFC3339 UTC timestamp of admission              (field 3)
}

type Locator struct {
    Start, End int  // character-offset span [Start,End) into the source, for TEXT (Text: Start==0 legal iff the chunk begins the doc)
    Page       int  // 1-based page / page-span anchor for PAGINATED formats (LIVE; 0 for text) — docs/02 L2.4
}
```

`g24g` (`//go:build gate && livegate`) binds `Chunk.Locator.{Start,End}`, `Chunk.IngestID`, `Chunk.IngestTime`.
The field *names and types* are the frozen contract; the *values* are the builder's to populate correctly, and
`g24g` observes the effect (the span brackets the marker's real source offset; two runs carry distinct ids; the
stamp lies in the run window) — not mere presence. Until the builder adds these fields the `livegate` package
does not compile, which is RED by signature drift (`gates/README.md`) and the correct HEAD state. `Page` is
named because `docs/02` names page/page-span for paginated formats; it is a LIVE concern (OCR/Docling) and
`g24g` exercises only the text `Start/End` span.

**Transient coupling, recorded honestly:** because Go compiles the `l24` package as a unit, this signature drift
also reds `g24b`/`g24f` under `-tags 'gate livegate'` until the builder adds the three fields — it does **not**
affect `just gates` (`-tags gate` excludes every `livegate` file). This resolves the instant the fields exist;
it is the standard signature-drift-is-red mechanism, not a weakening of the injection/dedup gates.

**`Locator.Start/End` are CHARACTER offsets — the load-bearing unit, made observable (`24L24-F3B`).** `docs/02`
L2.4 names a *character*-offset span for text, so `Start/End` are indices into the **decoded** source (Python
`str` indices / Go runes), **not** byte offsets. On any UTF-8 document with non-ASCII before a chunk the two
diverge; a consumer (L2.5 citation) MUST slice the decoded source, or `docs/00` §2's "cited to the source" is
silently false for every such document. The original `g24g` read the source as bytes and byte-sliced — green
only because its fixture was near-ASCII (char == byte by construction). `g24g` and its `located.txt` fixture are
re-authored so this unit is asserted, not assumed (see the 2026-07-25 acceptance change-log row). The
downstream half — a future byte-oriented consumer — is a **latent seam** the L2.5 builder must honour or flip
whole-seam-together; recorded in `OPEN-FINDINGS` `24L24-F3B`.

### 6b. The per-source locator surface `g24h` freezes — reviewer-owned, RED at HEAD until built (`24L24-F3C`)

`24L24-F1` made chunk↔provenance **many-to-many** (dedup accumulates every contributing source). `24L24-F3C`
(prover pass 7, `5fb2afb`) measured that the **locator did not follow**: it stayed a single scalar span
belonging only to `DocID` (the first-seen source), so a deduped chunk naming N sources cites the wrong text in
every source but the first. The frozen fix pairs each source with its **own** offset — the natural completion of
the many-to-many principle already accepted at `24L24-F1`:

```go
type Chunk struct {
    ID, DocID, Text, Provenance, InjectionTag string
    Locator    Locator      // the DocID (first-seen) source's span — unchanged; g24g binds it
    IngestID   string
    IngestTime string
    Sources    []SourceRef  // NEW: one entry per contributing source, each with THAT source's own locator
}

type SourceRef struct {
    DocID   string   // the contributing source's identifier — the SAME value that appears in Provenance
    Locator Locator  // where THIS chunk's text lives IN THIS source: a per-source CHARACTER-offset span (§6a units)
}
```

`g24h` (`//go:build gate && livegate`) binds `Chunk.Sources`, `SourceRef.DocID`, `SourceRef.Locator`. The
field *names and types* are the frozen contract; the *values* are the builder's to populate correctly, and
`g24h` observes the EFFECT (each named source's span rune-slices to the chunk's own text over a fixture where
the same paragraph sits at diverging offsets in two documents). Until the builder adds `Sources`/`SourceRef` the
`livegate` package does not compile, which is RED by signature drift (`gates/README.md`) and the correct HEAD
state — the same transient-coupling mechanism §6a records (it reds `g24b`/`g24f`/`g24g` under
`-tags 'gate livegate'` until the fields land; `just gates` (`-tags gate`) is unaffected). `SourceRef.Locator`
carries the same **character-offset** unit as §6a (rune-sliced, not byte), so the `24L24-F3B` unit discipline
holds per source; `g24h`'s fixture makes byte/char diverge in the late document so a byte-offset regression reds.

**Operator escape hatch, recorded so it is not foreclosed by silence (`24L24-F3C` arm (b)).** `g24h` enforces
arm (a) — every provenance source carries a recovering locator — because that is the consistent extension of the
frozen, **already-accepted** `24L24-F1` many-to-many decision, and a gate that compels it is exactly what stops
the builder resolving `24L24-F3C` by the cheapest green (dropping the extra sources' locators). Arm (b) — declare
the locator authoritatively scoped to `DocID` alone and the other provenance entries **name-only**, forbidding a
consumer from citing *into* them — is a **retreat** from many-to-many that requires **Dave to amend `docs/02`
L2.4** (the loop writes no `docs/`). If Dave chooses arm (b), `docs/02` gains that scoping and `g24h` is
re-authored against it with a recorded reason here (`docs/03` §4); until then arm (a) governs and `g24h` drives
it. This is the `24REC-P1` "the loop must not pick an operator fork by cheapest-green" discipline, applied by
gating the arm the accepted principle already implies rather than the arm that walks it back.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-24 | Contract + `g24b` (injection-tag seam) authored, gate-first, LIVE. | `OPEN-FINDINGS` `24L24-P1` (REVIEWER lane); `PROPOSAL-L2.4-GATEABLE.md`. |
| 2026-07-24 | `g24f` (provenance-survives-dedup, LIVE) added **after** L2.4's code exists — an exception to the freeze, recorded per `docs/03` §4. | `OPEN-FINDINGS` `24L24-F1` (**OPEN · REVIEWER lane**), a measured HIGH defect Dave marked live. Not voluntary late-authoring of the forgone (a)/(c)/(d)/(e) (that is the shaped-to-code disease this loop declined at `fe51d87`); the discriminator is that `g24f` is **RED at HEAD** on its recovery half (`twin-b.txt` discarded), which a gate shaped to the current code could not be. Independent of `24L24-F2` (HELD · OPERATOR): filename substring-recovery survives any richer provenance F2 later mandates. Mutant owed at acceptance once the builder greens it. |
| 2026-07-24 | `g24f` mutant `g24f-drop-provenance-accumulation` authored + certified; `--apply-live gates/L2.4` **4/4 RED**. L2.4 mutant pass complete. | ACCEPTANCE (builder greened `g24f` at `3f9f314`). Mutant reverts the accumulation → duplicate discarded whole (24L24-F1 reproduced); reds **only** the recovery half (twin-b unrecoverable), half 1 (dedup preserved) and half 3 (accuracy) stay green — deletes the guarded property, nothing adjacent. `REVIEW-24L24-F1-accept.md`. |
| 2026-07-25 | `g24g` (locator + ingest identity, LIVE) authored gate-first, invariant (g) + frozen surface §6a added. | `OPEN-FINDINGS` `24L24-F3` (**OPEN · REVIEWER lane**), unblocked when `docs/02` L2.4's three-field amendment **really** landed (`472be32`; prover caught the earlier phantom write, `24L24-F4`). Same legitimate-driver shape as `g24f`: **RED at HEAD** — the current pipeline stores neither field and `knowledge.Chunk` lacks them, so the `livegate` package does not even compile. Not shaped-to-code by construction; a gate that fails to compile against HEAD learned nothing from HEAD. Builder populates the two fields; mutant owed at acceptance once greened. |
| 2026-07-25 | ACCEPTANCE + **frozen-gate re-authoring** (`docs/03` §4 recorded reason): `g24g`'s locator half re-authored to slice the source **by rune** and assert the span **equals the chunk's own text**; `fixtures/provenance/located.txt` replaced with a **multibyte** corpus so char/byte offsets diverge by ~517 positions; `g24g` mutants added — `g24g-byte-offset-locator`, `g24g-smear-locator-full-doc`, `g24g-constant-ingest-id`, `g24g-frozen-timestamp`. `--apply-live gates/L2.4` **8/8 RED**. | `OPEN-FINDINGS` `24L24-F3B` (**OPEN · REVIEWER lane**, prover pass 6, `15b2961`). The original gate byte-sliced a character-offset locator — identical on ASCII, a wrong-text mis-cite on any UTF-8 doc; green only because the ASCII fixture collapsed the two units (the "gate mints its own agreeing inputs" shape, `docs/06` §0). **Storage was correct** (`ingest.py` stores str indices, spec-correct); the GATE and its fixture were wrong, so they are what changed — no product code. The re-authoring is legitimate at acceptance because the acceptance exposed a hole the ASCII fixture hid, and the fix TIGHTENS observation (rune-slice + exact-text equality) rather than widening to pass. `REVIEW-24L24-F3B.md`. |
| 2026-07-25 | Frozen-gate **mutant repair**: `g24b-drop-tag-at-write` re-pointed from the old 5-tuple `INSERT` to the 24L24-F3 build's 10-tuple shape (`r.injection_tag),` → `r.injection_tag,`). Effect unchanged (writes `""` into `injection_tag`); re-certified RED. | The 24L24-F3 build (adding 5 `corpus_chunk` columns) silently rotted a **previously-certified** frozen mutant into fail-to-apply — the `23STORE-F5` "a reshape leaves a green suite over an uncertified gate" hazard. Surfaced by running `--apply-live` over the WHOLE unit at acceptance, not just the new gate. Tooling repair, not a gate change. |
| 2026-07-25 | `g24h` (**per-source locator**, LIVE) authored gate-first, invariant (h) + frozen surface §6b added; fixture `fixtures/multisource/` (a-early.txt · b-late.txt · solo.txt). RED at HEAD by signature drift (`knowledge.Chunk` has no `Sources`/`SourceRef`). No mutant yet (fix unbuilt — owed at acceptance, the `g24f`/`g24g` lifecycle). | `OPEN-FINDINGS` `24L24-F3C` (**OPEN · REVIEWER lane**, prover pass 7, `5fb2afb`). Same legitimate-driver shape as `g24f`/`g24g`: authored from `docs/02` L2.4 + the accepted `24L24-F1` many-to-many principle WITHOUT reading `ingestion/*.py`, and RED at HEAD — the locator followed provenance to N sources but stayed one scalar span. **Fixture validated by effect on the box** before authoring: real `scripts/ingest.sh` over `multisource/` dedups the shared paragraph to ONE chunk, `provenance="a-early.txt \| b-late.txt"` (both sources, F1 accumulation), single `loc=[48,238)` = a-early's span; slicing b-late at `[48,238)` recovers preamble junk (real SP at char 247) — the mis-cite reproduced. Enforces arm (a); arm (b) recorded as an operator escape hatch in §6b (not foreclosed). |
