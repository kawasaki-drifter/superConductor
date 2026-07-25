# PROVER pass 8 — 2026-07-25, HEAD d86b83c

**Toolchain: Go 1.26.4 + Ollama UP — verdicts RUN, not READ.** Work done in a disposable `/tmp` copy;
the live tree carries only this appended record.

Delta since pass 7 (`5fb2afb` / recorded `a4fb13d`) = 2 product commits, both the loop's response to my own
pass-7 finding **24L24-F3C**:
- `f84f87c` REVIEW(24L24-F3C) — gate `g24h` (per-source locator), gate-first RED at HEAD.
- `d86b83c` BUILD(24L24-F3C) — per-source locator populated, `g24h` GREEN.

One newly-accepted product unit to falsify: the **24L24-F3C fix** (per-source locator). No other new `*.go`/
`gates`/`ingestion` product.

---

## VERDICT: 24L24-F3C is FIXED — confirmed by execution. No new OPEN finding this pass.

### What the fix is (measured, not read)
`services/knowledge/store.go` adds `Chunk.Sources []SourceRef{DocID, Locator}` and a `corpus_chunk_source`
table (one row per contributing source, seq-ordered, all-defaulted for backward-compat). `ingestion/ingest.py`
`_merge_sources` accumulates each dedup contributor's OWN char-offset span keyed by `doc_id`, mirroring
`_merge_provenance`. `Retrieve` loads the per-source rows into `Chunk.Sources` after the main scan.

### C-A — the fix works on the gate's own fixture (RUN)
`go test -tags 'gate livegate' -run TestG24h ./gates/L2.4/` → **GREEN** (0.99s). Fixtures verified to carry a
real char/byte divergence: `b-late.txt` shared paragraph at **char 247 / byte 449** (diverge 202), so a
byte-offset per-source locator could not hide.

### C-B — the gate has TEETH (mutant was OWED at acceptance; I supplied two, both RED)
Reintroduced the F3C defect two independent ways in `ingest.py` and ran `g24h`:
- **Mutant A** — `_merge_sources` drops the extra source's locator (the literal F3C regression):
  `g24h` **RED** — b-late named in provenance but absent from `Chunk.Sources`
  (`Sources=[{a-early.txt [48,238)}]`).
- **Mutant B** — extra source copies the first-seen (DocID) span instead of its own:
  `g24h` **RED** — b-late rune-slices to the multibyte preamble junk
  (`"节偏移明显不同。你好世界，🚀🚀🚀 …"`), not the shared paragraph.

Revert → GREEN. The gate observes the per-source recovery EFFECT, not a field's presence.

### C-C — the fix GENERALISES beyond the gate's N=2 fixture (my own probe, from the property)
Built a 3-document corpus with the identical paragraph at **char 19 / 83 / 76** (docs a/b/c; b and c with
distinct multibyte preambles so char≠byte), ran the REAL `scripts/ingest.sh`, read back via sqlite:
one deduped chunk, `provenance="a.txt | b.txt · Field Manual 3-04, page 7 | c.txt"`, three `corpus_chunk_source`
rows `[19,108)`, `[83,172)`, `[76,165)` — **each slices to the chunk's exact text** in its own document. The
per-source model is not hard-wired to two sources.

### Cleared: representational split noted, NOT a new finding
The `provenance` string carries the folded `base · decl` form (`b.txt · Field Manual 3-04, page 7`) while
`SourceRef.DocID` is the bare basename (`b.txt`) — a consumer maps provenance-entry → SourceRef by prefix,
not identity. Likewise the **scalar** `Chunk.Locator`/`Chunk.DocID` still hold only the first-seen source's
span while `Provenance` names N; a consumer that pairs `.Locator` with the multi-name `.Provenance` (instead
of reading `.Sources`) reproduces the original mis-cite. Both were already called out in the 24L24-F3C body
("the doc_id/provenance split makes it quietly worse"), both are downstream of the **unbuilt L2.5** citation
consumer, and the reviewer's additive Sources surface is the authoritative arm-(a) fix. Recorded so the next
prover/L2.5 builder does not re-discover it blind; **not** manufactured as a new MED — the correct citation
data now exists at rest, which is what the finding demanded.

---

## §3 TRIPWIRES — checked this pass, by execution

| tripwire | mechanism | result |
|---|---|---|
| no-unauthenticated-file-read | STORE `gstorei` traversal fail-closed | **GREEN** (`just tripwire`) |
| record-append-only (surface) | L2.2 `g22a` | **GREEN** |
| record-append-only (EFFECT/DML) | L2.2 `g22g` raw-DML refusal | **GREEN**, tooth re-proven: dropping both record triggers → `g22g` RED (`raw UPDATE succeeded`) → revert GREEN |
| provenance-never-launders (computed) | L1.2 `g12g` | **GREEN** |
| sandbox-denies-network (LIVE) | L1.2 `g12a` enforcement | **GREEN on box** (`-tags 'gate livegate' -p 1`) |
| provenance-never-launders (tier, LIVE) | L1.3 `g13e` MLX-labelled swap refused | **GREEN on box** after one cold-load `/v1/status` flake (the pass-7 pattern; green on `-p 1` retry) |
| seal-fails-closed | L2.3 SE unit | **UNBUILT — unreachable-by-prover, NEVER proven (8 passes)** |

**24REC-P1 DDL/at-rest hole — re-measured NON-VACUOUSLY, UNCHANGED/OPEN.** Raw second connection to the store
file, one real record row present: `UPDATE`/`DELETE` **refused** by the triggers (error 1811); then
`DROP TRIGGER record_no_delete` **succeeds** (no DDL guard) → `DELETE` empties the row (1→0);
`DROP TABLE record` **succeeds**; production `Open` recreates an empty record → **wiped == cold, silently
indistinguishable**. `store.go`'s record triggers are byte-unchanged by F3C (its edits are additive corpus
columns + the `corpus_chunk_source` table). Confirms arm (b): at-rest integrity is the **L2.3 seal's** job,
and L2.3 is unbuilt. Fork still owed to Dave.

---

## §4b intent self-check (re-read docs/00 from the FILE, not memory)

`docs/00` §2 ANSWER: *"grounded in the onboard corpus, **cited to the source**."* 24L24-F3C's per-source
locator makes this true for **every** source a deduped chunk names, not just the first — a correction
**toward** intent (the healthy change-log signature, like the honest memory bound and the split-brain fix),
the direct continuation of the already-accepted 24L24-F1 many-to-many decision. The unit's justification
reaches a `docs/00` invariant directly; no scaffolding-only chain. **No prover self-drift**: my compressed
summary of the intent matches the frozen file. **No OPERATOR intent question this pass.**

---

## Probe classes run this pass (the guard on my own blind spot)
1. **Gate-teeth by product mutation** — two independent F3C-reintroducing mutants (drop-locator, copy-first-span).
2. **Property-generalisation beyond the fixture** — N=3 divergent-offset corpus through the real pipeline.
3. **Representational-seam** — provenance-string ↔ Sources.DocID key mismatch; scalar-Locator vs multi-source Provenance.
4. **Unit consistency** — char/rune vs byte offsets exercised via multibyte preambles (F3B family, per-source table).
5. **Tripwire sweep + teeth** — deterministic subset with a live trigger-drop mutation; both LIVE tripwires on the box.
6. **At-rest destruction probe** — raw-connection DDL against the record (24REC-P1 re-measure).
7. **§4b intent** — frozen-doc re-read + self-drift check.

## NOT run / unreachable
- **seal-fails-closed (L2.3)** — no SE unit exists; unreachable-by-prover, never proven in 8 passes. A
  load-bearing product property (`docs/00` §3 crypto-shred) that no automated pass can see — remains in front
  of Dave (24DONE-P1 honest edge).

## Standing rows, awaiting Dave (unchanged this pass)
- **24L24-F3C** — now FIXED + gated (this pass); Status flip is Dave's.
- **24REC-P1** — DML gated, DDL/at-rest half OPEN (L2.3 sequencing).
- **24L24-F3B** — gate half fixed (g24g rune-slice); L2.5 consumer must treat the offset as character-based.
- **23STORE-F3** (BUILDER), **24DONE-P1** (OPERATOR standing) — stand.
