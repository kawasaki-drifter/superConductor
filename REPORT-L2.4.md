# REPORT — L2.4 (ingestion): deterministic text-only pipeline built to the frozen `scripts/ingest.sh` seam

**Unit:** L2.4 ingestion · `OPEN-FINDINGS` `24L24-P1` (BUILDER lane, operator §6 = YES/scoped).
**HEAD `4a06442`.** Gate `gates/L2.4/g24b` (LIVE) **GREEN**.

## What I built

A pure-stdlib Python ingestion pipeline under `ingestion/` (`A05` zone) and the Go-free wrapper
`scripts/ingest.sh` — the reviewer-frozen seam (`gates/L2.4/CONTRACT.md` §2):

```
scripts/ingest.sh <corpus_dir> <store_path>
  → python3 -m ingestion.ingest
    read docs → mandatory provenance → paragraph chunk → content-hash dedup
    → PER-DOCUMENT injection screen → embed (resident nomic) → atomic write
```

| File | Role |
|---|---|
| `scripts/ingest.sh` | Thin, **Go-free** wrapper. `set -euo pipefail`; `exec python3 -m ingestion.ingest`; the interpreter's exit code **is** the seam's, so the pipeline's fail-closed decision propagates unchanged. Runs `python3` directly — **no `uv sync`** — because the deterministic path is stdlib-only, keeping the gate network-free. |
| `ingestion/screen.py` | Signature-based injection screener, **per document** ("tags travel *with the document*", `docs/02` S.1). Six conservative signatures; returns `""` (honest "no injection") or `prompt-injection:<sorted-sigs>`. |
| `ingestion/embed.py` | Embed via the **resident** nomic model over LOCAL Ollama (`urllib`, stdlib). `EmbedError` → fail-closed. This is the LIVE dependency that makes the gate LIVE (`CONTRACT` §4). |
| `ingestion/corpus.py` | SQLite writer. Replicates the `corpus_chunk` + `corpus_fts` DDL **verbatim** from `store.go` (so Go's `migrate()` is a no-op over it), populates the **external-content** `corpus_fts` explicitly by `lastrowid`, and writes the whole set in **one transaction** — committed only on full success (invariant (e)). |
| `ingestion/ingest.py` | Orchestrator + CLI. Mandatory provenance (source file + any declared `provenance:`); refuses non-text files (the Docling/OCR/Whisper LIVE lanes) fail-closed rather than silently skipping. |

Design choices, each traced: **per-document** screening (a poisoned document is untrusted whole — every chunk
inherits the tag); **dedup** by content-hash of chunk text; **provenance** always derivable from the source
file; **embeddings** persisted to an ingestion-owned `corpus_embedding(chunk_id, dim, embedding)` sidecar
(see HOLE H2). Pure stdlib → no pip, no wheelhouse, no network download; only the local resident embedder.

## The gate's state

`go test -tags 'gate livegate' -count=1 ./gates/L2.4/` → **`ok`**, both subtests genuinely run (real ingest +
embed, ~0.2 s each; not cached, not skipped):

```
--- PASS: TestG24b_InjectionTagTravels (0.21s)   injection-brief flagged; tag survives to knowledge.Retrieve
--- PASS: TestG24b_CleanTextNotFlagged (0.19s)   clean-brief retrievable, every chunk InjectionTag == ""
```

`just gates` path (`-tags gate`, no `livegate`): `TestL24IsLiveOnly` SKIPs cleanly via the reviewer's anchor —
the package stays compilable, no mutant owed for the anchor.

## Exact commands I ran

```
scripts/ingest.sh gates/L2.4/fixtures/corpus <tmp>/corpus.db          # exit 0, 6 chunks (2 clean, 4 injection)
go test -tags 'gate livegate' -count=1 ./gates/L2.4/                  # ok
go test -tags 'gate livegate' -count=1 -v -run TestG24b ./gates/L2.4/ # both subtests PASS, real timings
go test -tags gate -count=1 -v -run TestL24IsLiveOnly ./gates/L2.4/   # SKIP anchor
```

**I proved the gate BITES before trusting green** (my standing rule):
- screener returns `""` for everything → `TestG24b_InjectionTagTravels` **RED** (the injection fixture came back unflagged).
- screener returns a tag for everything → `TestG24b_CleanTextNotFlagged` **RED** (a clean doc flagged).
- restored → green. Both halves are load-bearing; neither passes vacuously.

## For the reviewer's mutant pass

The gate is LIVE, so certify with `sh scripts/mutants.sh --apply-live gates/L2.4` on the box. Two mutants
mirror the hand-proof above and are the honest recorded reds for `g24b`'s two halves:
- **neuter the screener** (`ingestion/screen.py`: `hits = []`) → reds `TestG24b_InjectionTagTravels`. The
  23STORE-lesson shape: a screener that flags nothing makes containment cosmetic.
- **saturate the screener** (return a non-empty tag when `not hits`) → reds `TestG24b_CleanTextNotFlagged`.
  Kills the "flag everything" pass-for-the-wrong-reason.
  A third, closer to the seam: **drop the `corpus_fts` insert** in `corpus.py` → BM25 finds nothing → reds the
  positive half via `len(chunks) == 0` (proves the external-content FTS population is load-bearing, not the
  screener alone).

## `## HOLES`

- **H1 — building L2.4 FORECLOSES the gate-first window for invariants (a) provenance, (c) dedup, (d)
  embeddings, (e) fail-closed.** `CONTRACT` §5 states those are authorable **only while L2.4 is unbuilt**;
  once code exists, gates freeze (`docs/03` §4). Operator §6 said BUILD; the last reviewer pass
  (`REVIEW-23STORE-F3-accept.md`) named L2.4 "unwritten" and did **not** author (a),(c),(d),(e) in that
  window. **I built the full pipeline so all four are TRUE as behaviour** — provenance is mandatory and
  refuses the underivable; dedup collapses identical content; every chunk is embedded or the run fails closed;
  the write is atomic — **but only (b)/`g24b` is gate-certified.** This is the single highest-value thing to
  weigh: the four invariants are now real but un-gated, and re-authoring them post-build would be teaching a
  gate the implementation's shape. Recorded so a *forgone* gate is not mistaken for a *deferred* one.
- **H2 — embedding storage shape is provisional.** `corpus_chunk` has no embedding column; the vector store is
  `sqlite-vec` (`docs/01` §7), owned by **L2.5 (unbuilt)**. I persist embeddings to an ingestion-owned
  `corpus_embedding` sidecar rather than invent L2.5's ANN-index shape. When L2.5's gate freezes that shape,
  this sidecar likely needs reconciliation. The embedding *happening* (fail-closed) is the load-bearing part;
  the *table* is the provisional part.
- **H3 — `/v1/status says exercised` does not cleanly apply to a provisioning-time unit.** L2.4 runs at
  provisioning, not in the serving process, so there is no serving-path capability to report `exercised`. The
  gate itself is the exercise: it runs the *real* pipeline over a fixture and reads the effect through the
  store's own `Retrieve`. The serving-side half of S.1 (re-check at retrieval assembly) is where a status
  signal would live, and that is downstream (retrieval assembly / S.1 consumer), not this unit.
- **H4 — provenance granularity.** Fixtures share no single `provenance:` convention (clean-brief has none), so
  I derive from the source filename (+ any declared line). Richer provenance (Docling document structure, page
  spans) is the LIVE lane. Present-not-empty is guaranteed; *rich* is not this path's scope.
- **H5 — `uv` / wheelhouse not wired.** `docs/05` §3 says "Python 3.11 via uv, vendored wheelhouse." The
  deterministic path needs **zero** third-party packages, so I run `python3` directly and add no `pyproject.toml`
  (declaring docling/whisper deps I have neither vendored nor exercised would be a stub, not scaffolding). The
  uv + wheelhouse story belongs to the LIVE Docling/OCR/Whisper lanes that actually need it. `${SCD_PYTHON}`
  overrides the interpreter for a differently-provisioned box.

## Nothing in `GATES.md`/`CONTRACT.md` I think is wrong

The frozen seam and `g24b` are sound and the LIVE designation is correct — observing ingestion's effect
genuinely requires running ingestion, which mandatorily embeds. One note, not an objection: `CONTRACT` §5's
"window for (a),(c),(d),(e)" closed unused (H1). The seam gate `g24b` is exactly the class the CONTRACT
identified as nobody's — and it now has a real producer on both ends.
