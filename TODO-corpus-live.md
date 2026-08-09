# TODO — `gates/corpus-live` (`24SPILL-P33`)

Builder round **b75**. Gated by REVIEWER r72 (`REVIEW-r72-accept-corpus-inventory-gate-24SPILL-P33-corpus-live.md`).
Property: `gates/corpus-live/CONTRACT.md` §2. Constraints: §3. REPORT obligations: §6.

**HEAD state measured (`go test -tags gate ./gates/corpus-live/`):** `G-LIV-a`/`-b`/`-c` RED, `G-LIV-d` GREEN.
Baseline printed by `G-LIV-d` at HEAD: **207.556 µs per citing-path answer**.

---

## §1 The gap, in one line

`takeCorpusInventoryCustody` has two call sites and both are boots. `Store.Retrieve` has none. **The
interval between the seams is the mission.**

## §2 The measurement that chose the design (builder, this round, throwaway bench, deleted)

On a 200-chunk store, pure-Go driver, this host:

| | per op |
|---|---|
| `Retrieve` (citing path), unmodified | 59.4 µs |
| `readInventory` (one `sqlite_schema` scan) | 22.6 µs |
| `takeCorpusInventoryCustody` (authority warm, clean store) | 22.6 µs |
| `PRAGMA data_version` | 1.7 µs |
| `PRAGMA schema_version` | 1.6 µs |
| `db.Conn` + `Close` | 0.087 µs |

**So the full comparison per answer is affordable (+~22 µs, ~+38 % of a 59 µs read, ~+11 % of the gate's
207 µs answer), and the cheap cookie gate saves ~21 µs of it.** §6.2 blesses "a full comparison per query"
as a legitimate answer if it is said loudly. It is said loudly.

## §3 The decision, and why NOT the cookie (§3.7's hint)

⭐ **THE CHEAP GATE THIS CONTRACT NAMES IS A VALUE IN THE FILE THE ATTACKER IS WRITING.** `PRAGMA
schema_version` is settable under `writable_schema`, so a fix keyed on it and trusting it is a fix whose
trigger the attacker controls. §6.6 owes that shape **as a mutant**. A fix that IS the mutant makes the
mutant vacuous.

`PRAGMA data_version` is NOT attacker-writable (per-connection, in memory, bumped when another connection
commits) — but it is documented as **incomparable across connections**, and `Store.Retrieve` reads through
a `database/sql` pool. Keying a skip on a value that is unpredictable across connections is a skip whose
soundness depends on a coincidence. Rejected, with the measurement, not with a preference.

**SHIPPED: the full comparison, unconditionally, at every `Retrieve`, through the custody that already
exists.** One question, three seams. A second implementation of the same question is a second thing to
keep in step — the argument `corpus_inventory.go` already makes about its own authority.

## §4 Work items

- [x] **W1** — read the contract, the arms, the finding, `corpus_inventory.go`, `store.go` `Retrieve`.
- [x] **W2** — measure HEAD (arms RED as documented) and the cost shapes above.
- [x] **W3** — census the mutant anchors that this fix could rot (`H-r46-1`: every fix is a candidate rot
      event). Result in §5 below. **BLOCKS W4** — it chose where the code goes.
- [x] **W4** — `services/knowledge/corpus_live.go`: the read seam's own file, the seam constant, and
      `takeCorpusInventoryCustodyAtRead`.
- [x] **W5** — the call in `Retrieve`. **PURE INSERTION**, no existing line moved (see §5).
- [x] **W6** — run `gates/corpus-live`. All four arms.
- [x] **W7** — re-run every gate that touches `Store.Retrieve` or the knowledge package:
      `L2.2`, `L2.4`, `L2.5`, `corpus-index`, `corpus-schema`, `corpus-inventory`, `knowledge-spill`,
      `scan-destination`, `seal-corpus`, `seal-repair`, `provision-reopen`, `bounded-read`.
- [x] **W8** — measure the rot: `sh scripts/mutants.sh --apply-all` over every unit W7 names.
- [x] **W9** — `REPORT-24SPILL-P33-builder.md`, answering §6.1–§6.6 with measurements.

## §5 The anchor census (W3) — why the code went where it went

`corpus_inventory.go` carries **four accepted mutants** whose `perl index()` anchors are verbatim blocks of
`takeCorpusInventoryCustody`'s body, plus post-condition greps including
`grep -cF 'func (s *Store) takeCorpusInventoryCustody(' == 1`. **So `corpus_inventory.go` is not edited at
all this round** — not one byte. The read seam lives in a new file.

`store.go` carries anchors for `gksp-a` (the exact two-tab `srcs, err := s.chunkSources(ctx, out[i].ID)`
block), `gksp-b` (`var start, end, page intCell`), `g-l22e-fts` (`grep -c "AND c.provenance <> ''" == 1`),
`g-l22e-slice` (`grep -c "WHERE provenance <> '' ORDER BY id LIMIT ?" == 1`) and `g22c-topk-unbounded`
(`\tif q.TopK <= 0 {`). **The fix is therefore a pure insertion between the TopK bound and the query, and
moves no existing line, no SQL text and no scan destination.**

⚠️ **ONE ROT IS STRUCTURAL AND UNAVOIDABLE — SEE `## HOLES` H-b75-1.**

## §6 The result (all items done; full argument in `REPORT-24SPILL-P33-builder.md`)

`gates/corpus-live` **4/4 GREEN**. 219 insertions, 0 deletions.
`corpus_inventory.go` / `seal_corpus.go` / `sealed_open.go` byte-identical to `77157295`.

- **Cost, five interleaved pairs of `G-LIV-d`:** base median 186.0 µs → fix median 255.4 µs (+69.4 µs).
  Steady state on an honest sealed mission, 300 answers: citing 51.1 → 73.4 µs, library 38.4 → 62.2 µs.
- **Concurrency, 8 readers × 10 plants:** forged answers served **12 014 / 27 998 (42.9 %)** before →
  **8 / 16 984 (0.047 %)** after, and every planted object gone.
- **Rot:** `--verify-applies` clean over EVERY unit in the tree. `--apply-all` red everywhere except
  `g-inv-d-the-custody-runs-at-the-boot-seam-only`, now GREEN — `H-b75-1`, predicted and unavoidable.
- 🚨 **§6.6's cookie mutant is 4/4 GREEN under these frozen arms — MEASURED, not feared** (`H-b75-2`).
- **`ANALYZE` question settled:** `/usr/bin/sqlite3` 3.51.0 → `sqlite_stat1`; `modernc.org/sqlite` →
  `sqlite_stat1` + `sqlite_stat4` (`ENABLE_STAT4`). `b73` measured the Go driver; r72 measured the CLI.

## HOLES

- **`H-b75-1` — THE FIX ROTS `gates/corpus-inventory`'s `g-inv-d-the-custody-runs-at-the-boot-seam-only`
  MUTANT, BY EFFECT, AND IT CANNOT NOT.** That mutant deletes the PROMOTION call site and relies on
  `G-INV-d` reading the citing path afterwards. With a read seam, that read now takes custody itself, so
  the arm passes and the mutant is GREEN. **This is `gates/corpus-live/CONTRACT.md` §6.5's question
  answered: the fix does not move the seam checks (§3.8) — both are untouched — but it does make the
  PROMOTION one redundant for `G-INV-d`'s particular assertion.** Measured, not reasoned: see REPORT §5.
  **The re-authoring is the reviewer's; a builder does not write gates or mutants.**
- **`H-b75-2` — the cookie hazard §3.7 names is now measurable, and the answer is a REFUSAL.** Reported
  with the measurement in REPORT §4.
- **`H-b75-3` — TOCTOU: the check and the query are two statements.** An object that arrives between them
  is served. The window is microseconds against an attacker who has to run a process; it is not closed and
  it is not claimed closed. REPORT §6.4.
- **`H-b75-4` — a store carrying `corpus_embedding` (what `ingestion/corpus.py` really ships) pays the
  verify pass on EVERY read**, because a non-removable foreign object is found every time. Measured in
  REPORT §2.
