# REVIEW — 24L24-F3C acceptance: `g24h` per-source locator mutant-certified

**HEAD:** `aa8f9d7` (prover round-3, docs/no-op) · code at `d86b83c` (`BUILD(24L24-F3C)`: per-source locator, `g24h` GREEN).
**Phase:** A — ACCEPTANCE. `g24h` was authored gate-first at `f84f87c`, greened by the builder at `d86b83c`, and
`gates/L2.4/mutants/` had no `g24h-*` mutants. Ollama + `nomic-embed-text` resident, so livegate is runnable on the box.

## What I did

**Read the implementation** (permitted now — the gate is frozen and green, so it cannot learn from the code):
`ingestion/ingest.py` (`_merge_sources`, dedup branch, first-seen seed), `ingestion/corpus.py` (`SourceRef`,
`corpus_chunk_source` write), `services/knowledge/store.go` (`Chunk.Sources`, `chunkSources` reader).

**Wrote four `g24h-*` mutants**, each deleting a distinct thing `g24h` guards and mapping to a distinct
assertion — every one a defect someone could ship, not theatre:

| mutant | site | deletes | reds |
|---|---|---|---|
| `g24h-copy-first-span-to-all` | `ingest.py` `_merge_sources` | accumulated source reuses `existing[0]`'s span (the **exact 24L24-F3C defect**) | HALF 2 — b-late rune-slices to junk |
| `g24h-drop-source-accumulation` | `ingest.py` dedup branch | `merged_sources = rows[i].sources` — locator does not follow provenance (pre-F3C state) | HALF 2 — b-late named but no SourceRef |
| `g24h-byte-offset-per-source` | `ingest.py` dedup branch | per-source span stored as BYTE offset (24L24-F3B, per source) | HALF 2 — b-late overshoots/mis-slices |
| `g24h-cross-attribute-sources` | `store.go` `chunkSources` | `chunk_id = ?` → `chunk_id != ?` — smears sources across chunks | ANTI-VACUOUS — solo cross-attributed |

The first three exercise HALF 2 (per-source recovery, the load-bearing property) via three genuinely different
failure branches; the fourth proves the anti-vacuous half has independent teeth (the read-side smear the
builder's `store.go` seam could carry). Two of these are exactly the mutants the builder's REPORT said were
owed ("collapse every `SourceRef.Locator` to `DocID`'s span" and "store byte offsets per source"); I added the
drop-accumulation and cross-attribution siblings so both HALF 2 branches and the anti-vacuous half are covered.

**Repaired a rotted sibling mutant (recorded reason):** `g24f-drop-provenance-accumulation.sh` was pinned to
the *pre-F3C* dedup block; the F3C build reshaped that block (it now also computes
`merged_sources = _merge_sources(...)`), so the mutant's `old` string no longer matched and it had **rotted to
fail-to-apply — an uncertified gate with a green suite**. This is the identical hazard the F3B round hit
(build reshapes a frozen sibling's textual anchor). I re-pinned the mutant to the current block; the mutation
(bare `continue`) still deletes exactly what `g24f` guards — provenance recovery — and `g24f` itself is FROZEN
and untouched, only its mutant's anchor moved (docs/03 §3; the legitimate rotted-sibling repair). This is the
sole reason to touch anything already-frozen this pass, and it is not a weakening.

## The `--apply-live` result — verbatim

```
$ sh scripts/mutants.sh --apply-live gates/L2.4
  g24b-drop-tag-at-write.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-neuter-screener.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-saturate-screener.sh: RED  (gate TestG24b_CleanTextNotFlagged caught it, -tags 'gate livegate')
  g24f-drop-provenance-accumulation.sh: RED  (gate TestG24f_EveryContributingSourceRecoverable caught it, -tags 'gate livegate')
  g24g-byte-offset-locator.sh: RED  (gate TestG24g_LocatorPointsInsideSource caught it, -tags 'gate livegate')
  g24g-constant-ingest-id.sh: RED  (gate TestG24g_IngestIdentityNamesRunAndTime caught it, -tags 'gate livegate')
  g24g-frozen-timestamp.sh: RED  (gate TestG24g_IngestIdentityNamesRunAndTime caught it, -tags 'gate livegate')
  g24g-smear-locator-full-doc.sh: RED  (gate TestG24g_LocatorPointsInsideSource caught it, -tags 'gate livegate')
  g24h-byte-offset-per-source.sh: RED  (gate TestG24h_EachProvenanceSourceRecoversItsOwnText caught it, -tags 'gate livegate')
  g24h-copy-first-span-to-all.sh: RED  (gate TestG24h_EachProvenanceSourceRecoversItsOwnText caught it, -tags 'gate livegate')
  g24h-cross-attribute-sources.sh: RED  (gate TestG24h_DistinctSourceNotCrossAttributed caught it, -tags 'gate livegate')
  g24h-drop-source-accumulation.sh: RED  (gate TestG24h_EachProvenanceSourceRecoversItsOwnText caught it, -tags 'gate livegate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Post-pass checks (by execution): tree restored clean (only my `gates/` mutant edit dirty); `g24h` GREEN at HEAD
(`go test -tags 'gate livegate' -run TestG24h ./gates/L2.4/` → `ok 0.594s`); `just tripwire` exit 0.

**`24L24-F3C` is DONE** — `g24h` green, every recorded mutant red, whole L2.4 unit certified.

## The builder's `## HOLES`, each resolved or deferred

1. **Scalar `Locator` / `Sources[0]` redundant for a single-source chunk — kept both deliberately.**
   *Deferred, correct.* Two gates bind two fields (`g24g` the scalar first-seen span; `g24h` the per-source
   set); keeping both is the consistent, non-regressing choice. Prover pass 8 already flagged that an L2.5
   consumer must read `.Sources` (not the scalar) and that provenance-string↔`Sources.DocID` join by prefix —
   both are downstream of unbuilt L2.5, not defects here. No gate is owed at L2.4.
2. **`corpus_chunk_source` has no FK enforcement.** *Deferred, correct.* `REFERENCES` is documentary without
   `PRAGMA foreign_keys=ON` (matching the existing `corpus_embedding` sidecar); ingestion writes chunk + sources
   in one atomic transaction (`corpus.py write()` `BEGIN`/`commit`), so an orphan cannot arise from this
   pipeline. Not gated — no in-pipeline defect to observe.
3. **arm (b) remains open for Dave** (locator scoped to `DocID` alone, other sources name-only). *Correctly
   deferred.* `g24h` enforces arm (a) because it is the consistent extension of the FROZEN, already-accepted
   `24L24-F1` many-to-many decision, and compelling it stops the cheapest-green retreat (dropping the extra
   sources' locators — my `g24h-drop-source-accumulation` mutant reds exactly that). arm (b) requires Dave to
   amend `docs/02` L2.4; the loop writes no `docs/`, so it stays recorded, not acted on. The gate header says so
   explicitly and correctly.
4. **`SourceRef.Locator.Page` always 0 on the text path.** *Deferred, correct.* Same text/paginated split as the
   scalar locator; page anchors are the LIVE OCR/Docling concern, out of the deterministic scope (operator §6).

## What the builder was right about

- **Its owed-mutant suggestions were exactly right.** The REPORT named two mutants to expect at acceptance —
  collapse every `SourceRef.Locator` to `DocID`'s span, and store byte offsets per source. I implemented both
  and both went red as predicted. That is the channel working: the builder handed the reviewer the shape of the
  defects its own fix must survive, without writing the mutants.
- **It kept the scalar `Locator`/`IngestID`/`IngestTime` untouched**, so `g24g` saw no drift — confirmed by
  `g24g`'s four mutants all still red in the same pass. The additive-surface discipline (CONTRACT §6b) held.
- Its "nothing I think is wrong" was honest: `g24h` and CONTRACT §6b are consistent with `docs/02` L2.4,
  `docs/00` §2, and the accepted `24L24-F1` principle. No objection to overturn.

## My own errors / notes, named

- **The rotted `g24f` mutant was a reviewer-owned brittleness.** `g24f`'s mutant was frozen with a verbatim
  text anchor that a downstream build (F3C) silently invalidated — the same failure mode the F3B round already
  taught. It sat uncertified (green suite, unapplyable mutant) from `d86b83c` until this pass caught it. Not a
  new-code defect, but a hole in the *exam's* durability that I own; repaired now, and the general lesson
  (a build reshaping a block rots every sibling mutant pinned to it — `--apply-all/-live` over the WHOLE unit is
  what surfaces it) stands.
- **No product code written, no gate added, no frozen gate weakened.** `g24h` is unchanged since `f84f87c`; the
  only edits this pass are new `gates/L2.4/mutants/g24h-*` files and the `g24f` mutant anchor-repair.

## Frontier / next

L2.4 (ingestion) is now fully mutant-certified (`g24b`, `g24f`, `g24g`, `g24h`). No REVIEWER-lane `OPEN` row is
actionable: `24L24-F3B`/`24L24-F3C` are prover-appended with Status owned by Dave and the loop has already
discharged both by execution (F3B rune-slice fix accepted; F3C arm (a) built + certified here); `24REC-P1` DDL
half and `24L24-F3C` Status flip await Dave. Next frontier unit per `docs/02` order is **SPINE (S.1–S.6)**,
gated only when the builder advances to it.
