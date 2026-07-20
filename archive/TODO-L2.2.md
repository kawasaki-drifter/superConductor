# TODO — L2.2 · The two stores

*Builder memory. Committed. State lives here + git, not in context.*

**Unit:** L2.2 — corpus (read-mostly) + record (append-only), one file: sqlite-vec + FTS5 + R-Tree.
**Gate:** `gates/L2.2/` (`g22_stores_test.go`, `helpers_test.go`). **Contract:** `gates/L2.2/CONTRACT.md`.
**Reviewer directive (REVIEW-L2.1-accept):** building L2.2 → reviewer phase A (write mutants, run pass).

## Decisions (recorded, with reasons)

- **Driver: `modernc.org/sqlite` (pure Go).** No CGo → toolchain stays C-free and Python-free
  (docs/05 §3, self-heal depends on it). Verified offline: FTS5 + R-Tree virtual tables both create.
  `sqlite-vec` (the *vector* index) is NOT in this driver — but vector search / dense+BM25→RRF→rerank
  is **L2.5's retrieval funnel**, not L2.2's store. L2.2 is schema + append-only record + bounded
  query + read-only corpus + one file. See HOLE 1.
- **Append-only is STRUCTURAL, two layers:** (1) no `Update/Delete/Set` Go method exists (G2.2a), and
  (2) SQLite `BEFORE UPDATE`/`BEFORE DELETE` triggers `RAISE(ABORT)` on the record table — even raw SQL
  against the file cannot mutate the record. Absence + enforcement, not just absence.
- **Corpus is read-only at runtime, STRUCTURAL:** Store has NO method that INSERTs corpus rows (G2.2b).
  `Open` runs `CREATE TABLE IF NOT EXISTS` for the corpus schema (idempotent schema init, not content
  write) so a not-yet-provisioned store `Retrieve`s empty instead of erroring on a missing table.
  Ingestion (L2.4, Python) writes corpus *content* directly at provisioning; the serving process never
  does — there is no door.
- **Bounded, gate-authoritative:** `Query` refuses `Limit <= 0` AND `Limit > MaxLimit` (gate G2.2c
  asserts `MaxLimit+1` errors — the gate decides done; "caps" in the contract prose = refuse the
  over-limit, the strict form). `Retrieve` refuses `TopK <= 0`, caps `TopK` at `MaxLimit`.
- **Provenance guard:** corpus `provenance` is `NOT NULL`; `Retrieve` filters `provenance <> ''` in SQL
  and re-asserts in Go — a chunk with empty provenance never leaves `Retrieve` (G2.2e, contract Forbidden).
- **Time-indexed:** btree index on the record's time column; every `Query` is time-windowed + `LIMIT`.
  (R-Tree is a spatial index for sqlite-vec's vectors — L2.5. A 1-D time btree is the correct primitive
  here; see HOLE 1.)

## Plan — priority order

1. **[done-when: `go build ./services/knowledge/`]** `services/knowledge/store.go` — package skeleton:
   `Open`, `Store`, `Query`, `RetrieveQuery`, `Chunk`, `MaxLimit`, schema (record + corpus + FTS5 +
   triggers). Signatures EXACTLY per CONTRACT.
2. **[done-when: G2.2c green]** `Query` bound checks + `Retrieve` bound checks.
3. **[done-when: G2.2d green]** `Append` calls `envelope.Validate()`, refuses invalid, inserts record.
4. **[done-when: G2.2f green]** one-file: single `*.db` (+ sqlite `-wal/-shm/-journal` siblings only).
5. **[done-when: G2.2a/b green]** confirm no forbidden method names (static scan) — by construction.
6. **[done-when: full `go test -tags gate ./gates/L2.2/`]** run whole gate; G2.2e SKIPs (no fixture).
7. Own tests (do NOT decide done) exercising Append→Query round-trip, trigger blocks UPDATE/DELETE,
   Retrieve provenance filter with a hand-seeded corpus (my own test, not the gate's field-real path).
8. Commit at every green. Commit TODO. Write REPORT-L2.2.md with HOLES.

## RESOLVED

- **Cross-unit: L2.1 gate G2.1a (`CoreNeverReadsDomain`) caught the first store draft.** It scans all
  of L0–L3; my first cut did `json.Marshal(e.Domain)` / `Unmarshal(&e.Domain)` to store the envelope
  field-by-field, which the regex flagged as a core package reading inside `Domain`. **The gate was
  right, not wrong** — the store must carry `Domain` verbatim, and the honest way to carry something
  verbatim is to never touch it. Fixed by persisting the WHOLE envelope as one JSON blob + indexed
  generic columns (id/time/kind/class) for windowing. The store now carries `Domain` by never naming
  it — which also makes it round-trip verbatim (L2.1 G2.1f). `a29fad7`.

## HOLES

1. **`sqlite-vec` + the retrieval funnel are L2.5, but the CONTRACT/§7.0 name `sqlite-vec` under L2.2.**
   L2.2's gate (`g22`) exercises *store* properties (append-only, bounded, one-file, provenance,
   validate) — NONE exercise vector search, RRF, or rerank. Embeddings come from ingestion (L2.4),
   which does not exist. So I build the store (record + corpus tables, FTS5 for BM25, btree time index,
   one file) with a pure-Go driver that has no vec extension. `Retrieve` does a bounded FTS5/text read,
   not the dense+BM25→RRF→rerank funnel. **Reason recorded:** vec index + funnel belong to L2.5 where a
   gate can exercise them against real embeddings; adding a CGo vec extension now would be surface with
   no gate behind it. Flagging in case the reviewer intends the vec index to land structurally at L2.2.

2. **G2.2e (`TestG22e_NoChunkWithoutProvenance`) is UNRUNNABLE this round — it SKIPs.** `seeded(t)` runs
   the real ingestion program (`uv run python -m ingestion`) against a fixture at
   `gates/L2.2/fixtures/corpus`. Neither exists (ingestion = L2.4, unbuilt; fixture = "reviewer to
   supply", helpers_test.go:65). So the gate correctly `t.Skipf`s. The store still ENFORCES the
   property (SQL `provenance <> ''` filter + Go re-assert), and I prove it with my own hand-seeded test
   — but that is not the field-real gate. **This gate cannot go green until L2.4 + the fixture exist.**
   Its recorded-red-mutant + field-real green is deferred to when ingestion lands. Not an L2.2 blocker
   for the store code; it IS a blocker for L2.2 being *done* (a gate that only skips is not green).

3. **New external dependency (`modernc.org/sqlite` + transitive).** First third-party Go dep in the
   tree; adds `go.sum`. All BSD-3-Clause (no AGPL — docs/05 §5). Added to git explicitly (never
   `git add -A` — it has swept reviewer gates twice).
